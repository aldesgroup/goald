package goald

import (
	"database/sql"
	"strings"

	core "github.com/aldesgroup/corego"
	"github.com/aldesgroup/goald/v2/features/logging"
	"github.com/aldesgroup/goald/v2/features/utils"
)

// ------------------------------------------------------------------------------------------------
// DAO interface definition
// ------------------------------------------------------------------------------------------------

type IBusinessObjectDAO interface {
	// a DAO is a complete context that should allow to perform queries for a specific business object ModelName
	logging.ILogger                   // being able to log from the DAO
	setLogger(logger logging.ILogger) // setting the logger to use for this DAO
	getModelName() utils.ModelName    // the name of the business object this DAO is for
	setModelName(utils.ModelName)     // setting the business object ModelName name this DAO is for
	setMainDB(db *DB)                 // setting the current database connection associated with this DAO
	getTx() *sql.Tx                   // accessing the current transaction associated with this DAO
	setTx(tx *sql.Tx)                 // setting the current transaction associated with this DAO
	NewDAO() IBusinessObjectDAO       // returns a new DAO of the same type

	// proxy functions to the DB object associated with this DAO
	Query(m mask, query string, args ...any) (*sql.Rows, Error) // proxying the DB.Query function
	Exec(m mask, query string, args ...any) (sql.Result, Error) // proxying the DB.Exec function
	QueryRow(m mask, query string, args ...any) *sql.Row        // proxying the DB.QueryRow function

	// proxy functions to the DB adapter associated with this DAO's business object model
	HandleDbError(err error) Error

	// these are the generic queries any DAO should be able to perform for its associated business object ModelName
	ExecCreateQuery(bObjs ...IBusinessObject) (map[int]BObjID, Error)                                     // executes the insert query for the given BOs, returning a map of the BO's rowID to the DB's ID
	ExecCreateLinksQueries(bObjs ...IBusinessObject) Error                                                // executes the insert links queries for the given business objects
	ExecReadQuery(bObjIDs []any, cache *BObjCache) Error                                                  // executes the read query for the given business objects
	ExecReadRelationshipQuery(bObjIDs []any, relName string, cache *BObjCache) ([]IBusinessObject, Error) // executes the read relationship query for the given business objects and a given relationship name
	ExecUpdateQuery(bObjs ...IBusinessObject) Error                                                       // executes the insert query for the given BOs, returning a map of the BO's rowID to the DB's ID
	// ExecUpsertQuery(conflictColumns string, bObjs ...IBusinessObject) (map[int]UpsertedRow, Error)               // executes the insert-or-update query for the given BOs, detecting the existing ones with the given UNIQUE columns, returning a map of the BO's rowID to what the DB holds for its row
	ExecDeleteLinksQueries(bObjs ...IBusinessObject) Error                                                       // executes the delete links queries for the given business objects
	ExecSearchQuery(queryName queryName, values ISearchParamValues, cache *BObjCache) ([]IBusinessObject, Error) // executes the select query for the given query name and values, returning the resulting business objects
}

// ------------------------------------------------------------------------------------------------
// Base DAO implementation
// ------------------------------------------------------------------------------------------------

type BusinessObjectDAO struct {
	logging.ILogger
	modelName utils.ModelName
	mainDb    *DB
	tx        *sql.Tx
}

// NewDAO implements [IBusinessObjectDAO].
func (baseDAO *BusinessObjectDAO) NewDAO() IBusinessObjectDAO {
	panic("unimplemented")
}

func (baseDAO *BusinessObjectDAO) setLogger(logger logging.ILogger) {
	baseDAO.ILogger = logger
}

func (baseDAO *BusinessObjectDAO) getModelName() utils.ModelName {
	return baseDAO.modelName
}

func (baseDAO *BusinessObjectDAO) setModelName(modelName utils.ModelName) {
	baseDAO.modelName = modelName
}

func (baseDAO *BusinessObjectDAO) getTx() *sql.Tx {
	return baseDAO.tx
}

func (baseDAO *BusinessObjectDAO) setTx(tx *sql.Tx) {
	baseDAO.tx = tx
}

func (baseDAO *BusinessObjectDAO) setMainDB(db *DB) {
	baseDAO.mainDb = db
}

// ------------------------------------------------------------------------------------------------
// Proxy functions
// ------------------------------------------------------------------------------------------------

func (baseDAO *BusinessObjectDAO) Query(m mask, query string, args ...any) (*sql.Rows, Error) {
	return baseDAO.mainDb.query(baseDAO, baseDAO.tx, m, query, args...)
}

func (baseDAO *BusinessObjectDAO) Exec(m mask, query string, args ...any) (sql.Result, Error) {
	return baseDAO.mainDb.exec(baseDAO, baseDAO.tx, m, query, args...)
}

func (baseDAO *BusinessObjectDAO) QueryRow(m mask, query string, args ...any) *sql.Row {
	return baseDAO.mainDb.queryRow(baseDAO, baseDAO.tx, m, query, args...)
}

// ------------------------------------------------------------------------------------------------
// Default (empty) implementation
// ------------------------------------------------------------------------------------------------

// type check
var _ IBusinessObjectDAO = (*BusinessObjectDAO)(nil)

// ExecCreateQuery implements [IBusinessObjectDAO].
func (baseDAO *BusinessObjectDAO) ExecCreateQuery(bObjs ...IBusinessObject) (map[int]BObjID, Error) {
	panic("unimplemented")
}

// ExecCreateLinksQueries implements [IBusinessObjectDAO].
func (baseDAO *BusinessObjectDAO) ExecCreateLinksQueries(bObjs ...IBusinessObject) Error {
	panic("unimplemented")
}

// ExecReadQuery implements [IBusinessObjectDAO].
func (baseDAO *BusinessObjectDAO) ExecReadQuery(bObjIDs []any, cache *BObjCache) Error {
	panic("unimplemented")
}

// ExecReadRelationshipQuery implements [IBusinessObjectDAO].
func (baseDAO *BusinessObjectDAO) ExecReadRelationshipQuery(bObjIDs []any, relName string, cache *BObjCache) ([]IBusinessObject, Error) {
	panic("unimplemented")
}

// ExecUpdateQuery implements [IBusinessObjectDAO].
func (baseDAO *BusinessObjectDAO) ExecUpdateQuery(bObjs ...IBusinessObject) Error {
	panic("unimplemented")
}

// // ExecUpsertQuery implements [IBusinessObjectDAO].
// func (baseDAO *BusinessObjectDAO) ExecUpsertQuery(conflictColumns string, bObjs ...IBusinessObject) (map[int]UpsertedRow, Error) {
// 	panic("unimplemented")
// }

// ExecDeleteLinksQueries implements [IBusinessObjectDAO].
func (baseDAO *BusinessObjectDAO) ExecDeleteLinksQueries(bObjs ...IBusinessObject) Error {
	panic("unimplemented")
}

// ExecSearchQuery implements [IBusinessObjectDAO].
func (baseDAO *BusinessObjectDAO) ExecSearchQuery(queryName queryName, values ISearchParamValues, cache *BObjCache) ([]IBusinessObject, Error) {
	panic("unimplemented")
}

// ------------------------------------------------------------------------------------------------
// DB error handling
// ------------------------------------------------------------------------------------------------

func (baseDAO *BusinessObjectDAO) HandleDbError(err error) Error {
	// using the DB adapter to parse the error, so that we can handle it in a DB-agnostic way
	dbError, content := baseDAO.mainDb.get.ParseDbError(err)

	switch dbError {

	case DbErrorUNIDENTIFIED:
		return TechErrorC(err, "Unidentified DB error: %s", content)

	case DbErrorDUPLICATExENTRY:
		if strings.HasPrefix(content, prefixUK) {
			if parts := strings.Split(content[len(prefixUK):], "__"); len(parts) == 2 {
				modelName := core.SnakeToPascal(parts[0])
				relationshipName := core.SnakeToCamel(parts[1])
				return FuncError("There's already a '%s' instance with the same '%s' value!", modelName, relationshipName)
			}
		}
		return FuncError("Duplicate entry detected! --==|| Cause: %w: %w", dbError, err)

	case DbErrorMISSINGxVALUE:
		if parts := strings.Split(content, "."); len(parts) == 2 {
			modelName := core.SnakeToPascal(parts[0])
			columnName := parts[1]
			if strings.HasSuffix(parts[1], suffixID) {
				columnName = core.SnakeToCamel(core.Before(columnName, suffixID))
			} else {
				columnName = core.SnakeToCamel(columnName)
			}
			return FuncError("A '%s' instance cannot have its '%s' missing!", modelName, columnName)
		}
		return FuncError("Missing value detected! --==|| Cause: %w: %w", dbError, err)

	case DbErrorINVALIDxENTRY:
		if strings.HasPrefix(content, prefixFK) {
			if parts := strings.Split(content[len(prefixFK):], "__"); len(parts) == 3 {
				modelName := core.SnakeToPascal(parts[0])
				relationshipName := core.SnakeToCamel(parts[1])
				return FuncError("This '%s' relationship associated with this '%s' instance does not seem to exist in the database!",
					relationshipName, modelName)
			}
		}
		return FuncError("Invalid entry detected! --==|| Cause: %w: %w", dbError, err)

	default:
		return TechErrorC(err, "Unhandled DB error type (%s): %s", dbError, content)
	}
}

// ------------------------------------------------------------------------------------------------
// Utils - handling IDs and model names for potentially nil BOs
// ------------------------------------------------------------------------------------------------

// GetIDOrNilPlm returns nil if bo is nil, otherwise bo.GetID() - use this for relationship fields that
// are already typed as an interface (polymorphic relationships, e.g. domain.IContact): a nil value
// there stays a plain nil interface once passed as an IBusinessObject, so a simple nil check is safe
func GetIDOrNilPlm(bo IBusinessObject) any {
	if bo == nil {
		return nil
	}

	return bo.GetID()
}

// GetModelOrNil returns nil if bo is nil, otherwise bo.GetModelName() - see [GetIDOrNil]
func GetModelOrNil(bo IBusinessObject) any {
	if bo == nil {
		return nil
	}

	return bo.GetModelName()
}

// businessObjectPtr constrains a type parameter to be a concrete pointer type (e.g. *domain.Company)
// that implements IBusinessObject; this lets [GetIDOrNilP] below compare bo to nil while bo still has
// its own, concrete pointer type - which is what makes the nil check reliable
type businessObjectPtr[T any] interface {
	*T
	IBusinessObject
}

// GetIDOrNilP is the pointer-typed equivalent of [GetIDOrNil], for relationship fields declared with
// a concrete pointer type (monomorphic relationships, e.g. *domain.Company); it must be used instead
// of GetIDOrNil there, since converting a nil *domain.Company to the IBusinessObject interface first
// would produce a non-nil interface value wrapping a nil pointer, making a plain "bo == nil" check fail
func GetIDOrNil[T any, PT businessObjectPtr[T]](bo PT) any {
	if bo == nil {
		return nil
	}

	if bo.GetID() == 0 {
		core.PanicMsg("It looks like we're trying to use the ID of a '%s' even though this ID is 0,"+
			" probably because we're dealing with a non-inserted business object", bo.GetModelName())
	}

	return bo.GetID()
}
