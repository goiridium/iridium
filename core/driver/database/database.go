package database

import (
	"fmt"
	"gorm.io/gorm"
	"iridium/core/context"
	"iridium/core/enum"
	"iridium/core/table"
	"reflect"
	"strconv"
	"strings"
)

var DB *gorm.DB

func SetDB(db *gorm.DB) *gorm.DB {
	DB = db
	return db
}

type ListQueryResultRow struct {
	ID   uint
	Data []string
}

func (lqr *ListQueryResultRow) GetID() string {
	return strconv.FormatUint(uint64(lqr.ID), 10)
}

// ListQueryResult represents the entire result set, including columns and rows.
type ListQueryResult struct {
	Columns []string
	Rows    []ListQueryResultRow
	Count   int64
	Page    int64
	Limit   int
}

func NewListQueryResult() ListQueryResult {
	return ListQueryResult{
		Columns: []string{},
		Rows:    []ListQueryResultRow{},
		Count:   0,
		Page:    1,
		Limit:   10,
	}
}

func getRawColumns(columns []string) ([]string, bool) {
	var rawColumns []string
	// Always ensure 'ID' is part of the selected columns, even if not explicitly defined in GetColumns
	idColumnExists := false
	for _, column := range columns {
		if column == "ID" {
			idColumnExists = true
		}
		rawColumns = append(rawColumns, column)
	}

	if !idColumnExists {
		// Prepend ID to rawColumns if it's not already there, ensuring it's queried
		rawColumns = append([]string{"ID"}, rawColumns...)
	}
	return rawColumns, idColumnExists
}

func ListQuery[T any](resolvableTable table.ResolvableTable[T], ctx *context.ColumnContext) ListQueryResult {
	resolvedTable := resolvableTable.Resolve(ctx)
	stateCallbacks := resolvableTable.GetStateCallbacks()
	columns := resolvedTable.GetColumnList()
	rawColumns, idColumnExists := getRawColumns(columns)

	// Query the database
	perPage := ctx.TableRequest.PerPage
	results, totalCount := QueryBuilder[T](resolvedTable, rawColumns, ctx)

	// Prepare the final result structure
	queryResult := NewListQueryResult()
	queryResult.Count = totalCount
	queryResult.Page = int64(ctx.TableRequest.Page)
	queryResult.Limit = perPage
	queryResult.Limit = ctx.TableRequest.PerPage
	//queryResult.Page = t.GetPaginationOptions().Page
	queryResult.Columns = rawColumns // The columns that were actually queried, including ID

	// Use reflection to iterate through the results
	resultsValue := reflect.ValueOf(results).Elem()
	for i := 0; i < resultsValue.Len(); i++ {
		record := resultsValue.Index(i)
		var rowData []string
		var rowID uint

		// Get the ID
		idField := record.FieldByName("ID")
		if idField.IsValid() && idField.CanInterface() {
			if id, ok := idField.Interface().(uint); ok {
				rowID = id
			} else {
				// Handle cases where ID might be int, int64 etc. if your model uses different types
				if id64, ok := idField.Interface().(int64); ok {
					rowID = uint(id64)
				} else if idInt, ok := idField.Interface().(int); ok {
					rowID = uint(idInt)
				}
				// You might need more robust type assertion here depending on your ID types
			}
		}

		// Get data for other columns in the order they were queried
		for _, colName := range rawColumns {
			if colName == "ID" && !idColumnExists {
				continue
			}
			fieldValue := record.FieldByName(colName)
			var strValue string
			if fieldValue.IsValid() && fieldValue.CanInterface() {
				strValue = fmt.Sprintf("%v", stateCallbacks[colName](ctx, fieldValue.Interface()))
			} else {
				strValue = ""
			}
			rowData = append(rowData, strValue)
		}
		queryResult.Rows = append(queryResult.Rows, ListQueryResultRow{ID: rowID, Data: rowData})
	}
	return queryResult
}

func FieldQuery[T any](selectRows []string, id string) (map[string]string, error) {
	modelFields := GetDBFields[T]()
	var selected []string

	for _, field := range selectRows {
		if modelFields[field] {
			selected = append(selected, field)
		}
	}

	var zero T
	modelType := reflect.TypeOf(zero)
	result := reflect.New(modelType).Interface()

	// Query the database for a single record by ID
	dbResult := DB.Select(selected).Where("id = ?", id).First(result)

	if dbResult.Error != nil {
		return nil, dbResult.Error
	}

	// Use reflection to get the values from the result
	resultValue := reflect.ValueOf(result).Elem()

	// Populate the form fields with the database values
	var data map[string]string
	data = make(map[string]string)
	for _, field := range selected {
		fieldValue := resultValue.FieldByName(field)
		if fieldValue.IsValid() {
			strValue := fmt.Sprintf("%v", fieldValue.Interface())
			data[field] = strValue
		}
	}
	return data, nil
}

func QueryBuilder[T any](t table.ConcreteTable[T], rawColumns []string, ctx *context.ColumnContext) (any, int64) {
	requestData := ctx.TableRequest
	var zero T
	modelType := reflect.TypeOf(zero)
	results := reflect.New(reflect.SliceOf(modelType)).Interface()

	query := DB.Select(rawColumns)
	countQuery := DB.Find(results)

	// Apply filters
	for _, filterData := range requestData.Filters {
		if filterData.Value == "" {
			continue
		}
		filter, ok := t.GetFilters().Get(filterData.Name)
		if !ok {
			continue
		}
		filterContext := table.FilterQueryContext{
			Name:  filterData.Name,
			Value: filterData.Value,
		}
		filterQuery := filter.GetQuery()
		filterQuery(query, filterContext)
		filterQuery(countQuery, filterContext)
	}

	// Apply Search
	if requestData.Search != "" {
		if t.GetColumns().Len() > 0 {
			// Build OR conditions directly
			orQuery := DB.Model(modelType)

			first := true
			for _, column := range t.GetColumns().Values() {
				if column.GetSearchable() {
					searchContext := context.ColumnSearchQueryContext{
						Name:  column.GetKey(),
						Value: requestData.Search,
					}

					if first {
						// First condition uses Where
						column.GetSearchQuery()(orQuery, searchContext)
						first = false
					} else {
						// Subsequent conditions use Or
						tempQuery := DB.Model(modelType)
						column.GetSearchQuery()(tempQuery, searchContext)
						orQuery = orQuery.Or(tempQuery)
					}
				}
			}

			if !first { // Only apply if we added at least one condition
				query.Where(orQuery)
				countQuery.Where(orQuery)
			}
		}
	}
	// Apply Sorting
	for _, sortData := range requestData.Sort {
		if sortData.Direction == enum.SORTNONE {
			continue
		}
		sort, ok := t.GetColumns().Get(sortData.Column)
		if !ok {
			continue
		}
		sortContext := context.ColumnSortQueryContext{
			Name:  sortData.Column,
			Value: sortData.Direction,
		}
		sortQuery := sort.GetSortQuery()
		sortQuery(query, sortContext)
	}

	query.Debug().Find(results)

	var totalCount int64
	countQuery.Count(&totalCount)

	query.Offset(requestData.PerPage * (requestData.Page - 1)).
		Limit(requestData.PerPage).
		Find(results)

	return results, totalCount
}

func GetDBFields[T any]() map[string]bool {
	var zero T
	t := reflect.TypeOf(zero)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	fields := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Skip ignored fields
		if field.PkgPath != "" { // unexported
			continue
		}

		tag := field.Tag.Get("gorm")
		name := field.Name // default to field name

		// If custom column name is set
		if strings.Contains(tag, "column:") {
			parts := strings.Split(tag, ";")
			for _, part := range parts {
				if strings.HasPrefix(part, "column:") {
					name = strings.TrimPrefix(part, "column:")
					break
				}
			}
		}

		fields[name] = true
	}
	return fields
}
