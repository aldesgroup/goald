package goald

import (
	"strconv"
	"strings"
)

// ------------------------------------------------------------------------------------------------
// Settings
// ------------------------------------------------------------------------------------------------

// for now, we consider a unique batch size for inserts,
const batchSize = 1000

// ------------------------------------------------------------------------------------------------
// Batch insert - shared logic reused by every generated DAO's ExecCreateQuery
// ------------------------------------------------------------------------------------------------

// ExecCreateContext gathers everything that's specific to one business object model's insert query
type ExecCreateContext struct {
	Table       string                                           // the table to insert into (including its schema), e.g. "mydb.staff_member"
	Columns     string                                           // the comma-separated column list, as it should appear in the INSERT statement
	NbCols      int                                              // the number of columns being inserted per row
	MaskPattern []bool                                           // the per-row secret-column mask pattern, e.g. {false, false, true}
	BObjs       []IBusinessObject                                // the business objects to insert
	FillRow     func(bObj IBusinessObject, args []any, base int) // fills in the args slice for one row, starting at index 'base'
	SelfCreate  bool                                             // indicates if the model allows self-creation of instances
}

// ExecBatchCreate performs a batched, multi-row insert of the business objects described by the given context; returns a map
// of each object's pre-ID to its newly assigned DB ID to help consolidate the real DB IDs back onto the inserted business objects.
func (baseDAO *BusinessObjectDAO) ExecBatchCreate(ctx *ExecCreateContext) (map[int]BObjID, Error) {
	// this will hold the mapping between each business object's pre-ID and its newly assigned DB ID,
	// allowing for the consolidation done later on in dbInsert
	rowToIDMap := make(map[int]BObjID, len(ctx.BObjs))

	// reusable buffers, sized for the largest possible batch, and reset (not reallocated) at each iteration -
	// this avoids re-allocating them on every batch
	args := make([]any, batchSize*ctx.NbCols)

	// the masked-column pattern never changes row to row, so it's precomputed once for a full batch and
	// simply sliced down for a shorter (last) batch, instead of being rebuilt
	mask := make([]bool, batchSize*ctx.NbCols)
	for i := 0; i < batchSize; i++ {
		copy(mask[i*ctx.NbCols:], ctx.MaskPattern)
	}

	// avoiding a simple string and += operation, which would have the GC work a lot harder
	var queryBuilder strings.Builder

	// reused scan targets: only their address is needed by Scan, no need for a fresh variable on every row
	var preID int
	var newID BObjID

	// some DB pecularities
	var placeholder = baseDAO.mainDb.get.QueryPlaceholder()
	var placeholderIndexed = baseDAO.mainDb.is.QueryPlaceholderIndexed()

	for start := 0; start < len(ctx.BObjs); start += batchSize {
		end := start + batchSize
		if end > len(ctx.BObjs) {
			end = len(ctx.BObjs)
		}
		batch := ctx.BObjs[start:end]

		// slicing (not reallocating) the reusable buffers down to this batch's exact size
		batchArgs := args[:len(batch)*ctx.NbCols]
		batchMask := mask[:len(batch)*ctx.NbCols]
		queryBuilder.Reset()

		// actual insert query
		queryBuilder.WriteString("INSERT INTO ")
		queryBuilder.WriteString(ctx.Table)
		queryBuilder.WriteString(" (")
		queryBuilder.WriteString(ctx.Columns)
		queryBuilder.WriteString(") VALUES ")

		// adding the placeholders for each row, and filling the args slice with the actual values to insert
		for i, bObj := range batch {
			if i > 0 {
				queryBuilder.WriteString(", ")
			}

			// building this row's placeholder group, e.g. "($1, $2, ...)", without fmt.Sprintf's
			// reflection-based formatting overhead
			n := i * ctx.NbCols
			queryBuilder.WriteByte('(')
			for c := 1; c <= ctx.NbCols; c++ {
				if c > 1 {
					queryBuilder.WriteString(", ")
				}
				queryBuilder.WriteString(placeholder)
				if placeholderIndexed {
					queryBuilder.WriteString(strconv.Itoa(n + c))
				}
			}
			queryBuilder.WriteByte(')')

			// writing straight to the known index, rather than appending, since the exact size is known upfront
			ctx.FillRow(bObj, batchArgs, n)
		}

		// TODO WARNING ONLY FOR POSTGRESQL: we need to retrieve the new IDs, along with the pre-IDs they relate to, so we can consolidate them back onto the business objects
		queryBuilder.WriteString(" RETURNING _pre_id, id")

		// executing the insert query and retrieving the new IDs, along with the pre-IDs they relate to;
		// wrapped in a func so 'defer rows.Close()' runs at the end of *this batch*, not at the end of
		// ExecBatchCreate - otherwise every batch's rows would stay open until the whole function returns
		if errBatch := func() (err Error) {
			rows, errQuery := baseDAO.Query(batchMask, queryBuilder.String(), batchArgs...)
			if errQuery != nil {
				return baseDAO.HandleDbError(errQuery)
			}

			defer func() {
				if errClose := rows.Close(); errClose != nil && err == nil {
					err = TechErrorC(errClose, "Could not close the rows")
				}
			}()

			for rows.Next() {
				if errScan := rows.Scan(&preID, &newID); errScan != nil {
					return TechErrorC(errScan, "Could not scan the row")
				}

				rowToIDMap[preID] = newID
			}

			if errRows := rows.Err(); errRows != nil && err == nil {
				err = TechErrorC(errRows, "Error iterating over the rows")
			}

			return
		}(); errBatch != nil {
			return nil, errBatch
		}
	}

	if ctx.SelfCreate {
		if err := baseDAO.execSelfCreatedBy(ctx, rowToIDMap); err != nil {
			return nil, err
		}
	}

	return rowToIDMap, nil
}

// execSelfCreatedBy records the just-inserted principals that have no creator as their own creator
func (baseDAO *BusinessObjectDAO) execSelfCreatedBy(ctx *ExecCreateContext, rowToIDMap map[int]BObjID) Error {
	// gathering the IDs of the concerned rows, by principal kind
	idsByKind := map[PrincipalKind][]BObjID{}
	for _, bObj := range ctx.BObjs {
		if principal, isPrincipal := bObj.(IPrincipal); isPrincipal && principal.GetCreatedByID() == 0 {
			newID := rowToIDMap[bObj.GetPreID()]
			idsByKind[principal.GetKind()] = append(idsByKind[principal.GetKind()], newID)
			bObj.setCreatedBy(newID, principal.GetKind())
		}
	}

	var placeholder = baseDAO.mainDb.get.QueryPlaceholder()
	var placeholderIndexed = baseDAO.mainDb.is.QueryPlaceholderIndexed()
	var queryBuilder strings.Builder

	model := modelFor(baseDAO.modelName)
	createdByFieldColumn := model.getField(boFieldCreatedByID).getColumnName()
	creatorKindFieldColumn := model.getField(boFieldCreatorKind).getColumnName()

	for kind, ids := range idsByKind {
		for start := 0; start < len(ids); start += batchSize {
			batchIDs := ids[start:min(start+batchSize, len(ids))]
			batchArgs := make([]any, 0, len(batchIDs)+1)
			batchArgs = append(batchArgs, int(kind))

			queryBuilder.Reset()
			queryBuilder.WriteString("UPDATE ")
			queryBuilder.WriteString(ctx.Table)
			queryBuilder.WriteString(" SET ")
			queryBuilder.WriteString(createdByFieldColumn)
			queryBuilder.WriteString(" = id, ")
			queryBuilder.WriteString(creatorKindFieldColumn)
			queryBuilder.WriteString(" = ")
			queryBuilder.WriteString(placeholder)
			if placeholderIndexed {
				queryBuilder.WriteString("1")
			}
			queryBuilder.WriteString(" WHERE id IN (")
			for i, id := range batchIDs {
				if i > 0 {
					queryBuilder.WriteString(", ")
				}
				queryBuilder.WriteString(placeholder)
				if placeholderIndexed {
					queryBuilder.WriteString(strconv.Itoa(i + 2))
				}
				batchArgs = append(batchArgs, int64(id))
			}
			queryBuilder.WriteString(") AND ")
			queryBuilder.WriteString(createdByFieldColumn)
			queryBuilder.WriteString(" = 0")

			if _, err := baseDAO.Exec(nil, queryBuilder.String(), batchArgs...); err != nil {
				return TechErrorC(err, "Could not set the creator of the new principals in '%s'", ctx.Table)
			}
		}
	}

	return nil
}

// ------------------------------------------------------------------------------------------------
// Batch link insert - shared logic reused by every generated DAO's ExecCreateLinksQueries
// ------------------------------------------------------------------------------------------------

// ExecCreateLinkContext gathers everything that's specific to one relationship's link table
type ExecCreateLinkContext struct {
	Table    string                                               // the link table to insert into (including its schema), e.g. "mydb.link__purchase_order__watched_by"
	Columns  string                                               // the comma-separated column list, as it should appear in the INSERT statement
	NbCols   int                                                  // the number of columns per row (2, plus 1 more per polymorphic side)
	BObjs    []IBusinessObject                                    // the (source) business objects being inserted
	FillRows func(bObj IBusinessObject, addRow func(args ...any)) // called once per source object; should call addRow(...) once per target, with NbCols values
}

// ExecBatchCreateLink performs a batched, multi-row insert of all the link rows described by the given context
func (baseDAO *BusinessObjectDAO) ExecBatchCreateLink(ctx *ExecCreateLinkContext) Error {

	// gathering all the rows to insert first, since we can't know their number upfront - each source
	// object may have any number of targets (including none) for this relationship
	var rows [][]any
	for _, bObj := range ctx.BObjs {
		ctx.FillRows(bObj, func(args ...any) {
			rows = append(rows, args)
		})
	}

	// nothing to do if there are no links to persist
	if len(rows) == 0 {
		return nil
	}

	// reusable buffer, sized for the largest possible batch, and reset (not reallocated) at each iteration
	args := make([]any, batchSize*ctx.NbCols)

	// avoiding a simple string and += operation, which would have the GC work a lot harder
	var queryBuilder strings.Builder

	for start := 0; start < len(rows); start += batchSize {
		end := min(start+batchSize, len(rows))
		batch := rows[start:end]

		// slicing (not reallocating) the reusable buffer down to this batch's exact size
		batchArgs := args[:len(batch)*ctx.NbCols]
		queryBuilder.Reset()

		// actual insert query
		queryBuilder.WriteString("INSERT INTO ")
		queryBuilder.WriteString(ctx.Table)
		queryBuilder.WriteString(" (")
		queryBuilder.WriteString(ctx.Columns)
		queryBuilder.WriteString(") VALUES ")

		// adding the placeholders for each row, and copying the already-extracted values into the args slice
		for i, row := range batch {
			if i > 0 {
				queryBuilder.WriteString(", ")
			}

			n := i * ctx.NbCols
			queryBuilder.WriteByte('(')
			for c := 1; c <= ctx.NbCols; c++ {
				if c > 1 {
					queryBuilder.WriteString(", ")
				}
				queryBuilder.WriteByte('$')
				queryBuilder.WriteString(strconv.Itoa(n + c))
			}
			queryBuilder.WriteByte(')')

			copy(batchArgs[n:n+ctx.NbCols], row)
		}

		// link tables don't have secret columns, so there's no need for a mask here
		if _, err := baseDAO.Exec(nil, queryBuilder.String(), batchArgs...); err != nil {
			return TechErrorC(err, "Error while inserting link rows into '%s'", ctx.Table)
		}
	}

	return nil
}
