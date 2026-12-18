// ------------------------------------------------------------------------------------------------
// BloContext is a context that should provide the necessary info for Business LOgic processing
// ------------------------------------------------------------------------------------------------

package goald

import (
	"database/sql"
	"sync"

	"github.com/aldesgroup/goald/v2/features/utils"
)

type BloContext interface {
	restContext                                                // a particular REST context dedicated to Business LOgic processing
	BeginTransaction(model IBusinessObjectModel) (bool, Error) // starts a new transaction if none is already started; returns true if a new transaction was started, false if there was already one
	EndTransaction(err Error) Error                            // ends the current transaction if it was started by this BloContext, and commits or rollbacks depending on the given error
	daoFor(modelName utils.ModelName) IBusinessObjectDAO       // returns a new DAO from a given business object
	bObjCache() *BObjCache                                     // returns a cache of business objects associated with this context
	wipeBObjCache()                                            // resets the business object cache associated with this context
	GetCurrentPrincipal() IPrincipal                           // returns the authenticated caller for this context, or nil if there is none (public endpoint, or auth not configured)
}

// ------------------------------------------------------------------------------------------------
// Base BLO context
// ------------------------------------------------------------------------------------------------

type baseBloContextImpl struct {
	*server                       // a Business LOgic context is a little bit of the server, providing access to server-level resources
	currentTx          *sql.Tx    // the transaction currently bearing all the changes that we want to bring to the DB
	currentTxClientsNb int        // the current number of "clients" currently relyong on the current transaction
	currentTxFailed    bool       // true if one of the clients of the current transaction has failed, so that it must be rolled back
	mx                 sync.Mutex // safely handling the changes on the current transaction
	boCache            *BObjCache // the cache of business objects associated with this context
}

// BeginTransaction implements [BloContext].
func (baseBloCtx *baseBloContextImpl) BeginTransaction(model IBusinessObjectModel) (bool, Error) {
	if baseBloCtx.server == nil {
		return false, TechError("Server reference is nil in the BLO context")
	}

	// not messing around with concurrent routines
	baseBloCtx.mx.Lock()
	defer baseBloCtx.mx.Unlock()

	// in any case, there's one more client
	baseBloCtx.currentTxClientsNb++

	// we create a new transaction only if there is none yet
	if baseBloCtx.currentTx == nil {
		var err error

		// let's start a transaction at the DB level
		baseBloCtx.currentTx, err = baseBloCtx.getMainDB().do.Begin()

		// handling a potential error
		if err != nil {
			return false, TechErrorC(err, "Could not begin BI transaction")
		}

		return true, nil
	}

	// no new transaction, and no error
	return false, nil
}

// EndTransaction implements [BloContext].
// Each call to BeginTransaction must be matched by a call to EndTransaction; the transaction is only really
// terminated when its last client leaves: it is then committed, unless one client has failed, in which case it's rolled back.
func (baseBloCtx *baseBloContextImpl) EndTransaction(previousErr Error) Error {
	// not messing around with concurrent routines
	baseBloCtx.mx.Lock()
	defer baseBloCtx.mx.Unlock()

	// are we trying to end a transaction that does not exist ?
	if baseBloCtx.currentTx == nil {
		return TechError("Could not end a BI transaction, since there is none in the context")
	}

	// if at least one of the operations that occurred during this transaction has failed, we'll have to rollback
	if previousErr != nil {
		baseBloCtx.currentTxFailed = true
	}

	// in any case, there's one less client
	baseBloCtx.currentTxClientsNb--

	// other clients are still relying on the transaction, so it's up to the last one to terminate it
	if baseBloCtx.currentTxClientsNb > 0 {
		if previousErr != nil {
			return TechErrorC(previousErr, "One operation during the current transaction has failed, it will be rolled back")
		}
		return nil
	}

	// we're the last client: whatever happens, we remove the transaction at the end
	tx, failed := baseBloCtx.currentTx, baseBloCtx.currentTxFailed
	baseBloCtx.currentTx, baseBloCtx.currentTxFailed, baseBloCtx.currentTxClientsNb = nil, false, 0

	if failed {
		if errRb := tx.Rollback(); errRb != nil {
			return TechErrorC(errRb, "Have to roll back current transaction, because one operation during it has failed (%s),"+
				" but rolling back the transaction has also failed", previousErr)
		}

		if previousErr != nil {
			return TechErrorC(previousErr, "Have to roll back current transaction, because one operation during it has failed")
		}
		return TechError("Rolled back the current transaction, because one operation during it has failed")
	}

	if txErr := tx.Commit(); txErr != nil {
		// rolling the transaction back since we could not commit it
		if errRb := tx.Rollback(); errRb != nil {
			return TechErrorC(errRb, "Have to roll back current transaction, since committing it has failed, but rolling back the transaction has also failed")
		}

		return TechErrorC(txErr, "Have to roll back current transaction, since committing it has failed")
	}

	return nil
}

// bObjCache implements [BloContext].
func (baseBloCtx *baseBloContextImpl) bObjCache() *BObjCache {
	if baseBloCtx.boCache == nil {
		baseBloCtx.boCache = NewBObjCache()
	}
	return baseBloCtx.boCache
}

// wipeBObjCache implements [BloContext].
func (baseBloCtx *baseBloContextImpl) wipeBObjCache() {
	baseBloCtx.boCache = nil
}

// daoFor implements [BloContext].
func (baseBloCtx *baseBloContextImpl) daoFor(modelName utils.ModelName) IBusinessObjectDAO {
	newDAO := newDaoFor(modelName)
	newDAO.setLogger(baseBloCtx)
	newDAO.setModelName(modelName)
	newDAO.setMainDB(baseBloCtx.getMainDB())
	newDAO.setTx(baseBloCtx.currentTx)
	return newDAO
}

// ------------------------------------------------------------------------------------------------
// BLO context associated with a HTTP request
// ------------------------------------------------------------------------------------------------

// default implementation for business logic context
type httpBloContextImpl struct {
	restContext         // inheriting the REST context
	*baseBloContextImpl // making this a base business logic context at least
}

// type check
var _ BloContext = (*httpBloContextImpl)(nil)

// constructors
func newHttpBloContextFromWebCtx(thisWebCtx *webContextImpl) *httpBloContextImpl {
	return &httpBloContextImpl{
		restContext:        thisWebCtx,
		baseBloContextImpl: &baseBloContextImpl{server: thisWebCtx.server},
	}
}

// ------------------------------------------------------------------------------------------------
// Utils - business object cache, used for consistency and efficiency in reading objects
// ------------------------------------------------------------------------------------------------

// BObjCache is a cache for business objects, keyed by their model name and ID.
type BObjCache struct {
	content map[utils.ModelName]map[BObjID]IBusinessObject
}

func NewBObjCache() *BObjCache {
	return &BObjCache{
		content: make(map[utils.ModelName]map[BObjID]IBusinessObject),
	}
}

// Get retrieves a business object from the cache by its model name and ID. Returns nil if not found.
func (thisCache *BObjCache) Get(modelName utils.ModelName, id BObjID) IBusinessObject {
	if _, modelExists := thisCache.content[modelName]; !modelExists {
		return nil
	}

	if _, objectExists := thisCache.content[modelName][id]; !objectExists {
		return nil
	}

	return thisCache.content[modelName][id]
}

// CachedOrNewBusinessObject retrieves a business object from the cache if it exists, or creates a new one and adds it to the cache if it doesn't.
func (thisCache *BObjCache) CachedOrNewBusinessObject(modelName utils.ModelName, id BObjID) IBusinessObject {
	if cachedBObj := thisCache.Get(modelName, id); cachedBObj != nil {
		return cachedBObj
	}

	return thisCache.Set(NewBusinessObject(modelName, id))
}

// CachedOrNewBusinessObjectRaw retrieves a business object from the cache if it exists, or creates a new one
// and adds it to the cache if it doesn't, using raw string and int64 types for the model name and ID.
func (thisCache *BObjCache) CachedOrNewBusinessObjectRaw(modelName string, id int64) IBusinessObject {
	return thisCache.CachedOrNewBusinessObject(utils.ModelName(modelName), BObjID(id))
}

// GetObj retrieves a business object from the cache using the business object itself to determine the model name and ID. Returns nil if not found.
func (thisCache *BObjCache) GetObj(bObj IBusinessObject) IBusinessObject {
	if bObj == nil {
		return nil
	}

	return thisCache.Get(bObj.GetModelName(), bObj.GetID())
}

// GetObjsFor retrieves all business objects of a specific model from the cache. Returns a map of IDs to business objects.
func (thisCache *BObjCache) GetObjsFor(modelName utils.ModelName) map[BObjID]IBusinessObject {
	return thisCache.content[modelName]
}

// Set adds a business object to the cache. If an object with the same model name and ID already exists, it returns the zero value of the type.
func (thisCache *BObjCache) Set[BOTYPE IBusinessObject](bObj BOTYPE) BOTYPE {
	if thisCache.content[bObj.GetModelName()] == nil {
		thisCache.content[bObj.GetModelName()] = map[BObjID]IBusinessObject{}
	}

	if _, alreadyThere := thisCache.content[bObj.GetModelName()][bObj.GetID()]; alreadyThere {
		var zero BOTYPE
		return zero
	}

	thisCache.content[bObj.GetModelName()][bObj.GetID()] = bObj

	return bObj
}
