package database

import (
	"fmt"
	"gorm.io/gorm"
	"iridium/core/enum"
	"iridium/core/resource"
	"iridium/core/table"
	"iridium/network/request"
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

func getRawColumns(columns []table.Column) ([]string, bool) {
	var rawColumns []string
	// Always ensure 'ID' is part of the selected columns, even if not explicitly defined in GetColumns
	idColumnExists := false
	for _, column := range columns {
		if column.GetKey() == "ID" {
			idColumnExists = true
		}
		rawColumns = append(rawColumns, column.GetKey())
	}

	if !idColumnExists {
		// Prepend ID to rawColumns if it's not already there, ensuring it's queried
		rawColumns = append([]string{"ID"}, rawColumns...)
	}
	return rawColumns, idColumnExists
}

func ListQuery[T any](resource resource.Resource[T], requestData *request.TableRequest) ListQueryResult {
	columns := resource.GetTable().GetColumnList()
	rawColumns, idColumnExists := getRawColumns(columns)

	// Query the database
	perPage := resource.GetTable().GetPaginationOptions().PerPage
	results, totalCount := QueryBuilder[T](resource, rawColumns, requestData)

	// Prepare the final result structure
	queryResult := NewListQueryResult()
	queryResult.Count = totalCount
	queryResult.Page = int64(requestData.Page)
	queryResult.Limit = perPage
	queryResult.Limit = resource.GetTable().GetPaginationOptions().PerPage
	//queryResult.Page = resource.GetTable().GetPaginationOptions().Page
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
				strValue = fmt.Sprintf("%v", fieldValue.Interface())
			} else {
				strValue = ""
			}
			rowData = append(rowData, strValue)
		}
		queryResult.Rows = append(queryResult.Rows, ListQueryResultRow{ID: rowID, Data: rowData})
	}
	return queryResult
}

func FieldQuery[T any](resource resource.Resource[T], id string) (map[string]string, error) {
	form := resource.GetForm()
	formFields := form.GetFlatSchema()

	modelFields := GetDBFields[T]()
	var selected []string

	for _, field := range formFields {
		if modelFields[field.GetKey()] {
			selected = append(selected, field.GetKey())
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
	for _, field := range formFields {
		structFieldName := field.GetKey()
		fieldValue := resultValue.FieldByName(structFieldName)
		if fieldValue.IsValid() {
			strValue := fmt.Sprintf("%v", fieldValue.Interface())
			data[field.GetKey()] = strValue
		}
	}
	return data, nil
}

func QueryBuilder[T any](resource resource.Resource[T], rawColumns []string, requestData *request.TableRequest) (any, int64) {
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
		t := resource.GetTable()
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
		if resource.GetTable().GetColumns().Len() > 0 {
			// Build OR conditions directly
			orQuery := DB.Model(modelType)

			first := true
			for _, column := range resource.GetTable().GetColumns().Values() {
				if column.GetSearchable() {
					searchContext := table.ColumnSearchQueryContext{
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
		t := resource.GetTable()
		sort, ok := t.GetColumns().Get(sortData.Column)
		if !ok {
			continue
		}
		sortContext := table.ColumnSortQueryContext{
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
