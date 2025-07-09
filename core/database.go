package core

import (
	"fmt"
	"gorm.io/gorm"
	"reflect"
)

var DB *gorm.DB

func SetDB(db *gorm.DB) *gorm.DB {
	DB = db
	return db
}

func ListQuery(resource Resource) [][]string {
	columns := resource.GetColumns()
	var rawColumns []string
	for _, column := range columns {
		rawColumns = append(rawColumns, column.GetKey())
	}

	modelType := reflect.TypeOf(resource.GetModel()).Elem()
	results := reflect.New(reflect.SliceOf(modelType)).Interface()

	// Query the database
	result := DB.Select(rawColumns).Find(results)

	if result.Error != nil {
		return [][]string{}
	}

	// Convert to nested array of strings
	var data [][]string

	// Use reflection to iterate through the results
	resultsValue := reflect.ValueOf(results).Elem()
	for i := 0; i < resultsValue.Len(); i++ {
		record := resultsValue.Index(i)
		var row []string

		for _, column := range columns {
			fieldValue := record.FieldByName(column.GetKey())
			var strValue string
			if fieldValue.IsValid() {
				strValue = fmt.Sprintf("%v", fieldValue.Interface())
			} else {
				strValue = ""
			}
			row = append(row, strValue)
		}
		data = append(data, row)
	}

	return data
}

func ViewQuery(resource Resource, id string) error {
	fields := resource.GetForm().GetSchema()
	var rawColumns []string
	for _, field := range fields {
		rawColumns = append(rawColumns, field.GetStructField())
	}

	modelType := reflect.TypeOf(resource.GetModel()).Elem()
	result := reflect.New(modelType).Interface()

	// Query the database for a single record by ID
	dbResult := DB.Select(rawColumns).Where("id = ?", id).First(result)

	if dbResult.Error != nil {
		return dbResult.Error
	}

	// Use reflection to get the values from the result
	resultValue := reflect.ValueOf(result).Elem()

	// Populate the form fields with the database values
	for _, field := range fields {
		structFieldName := field.GetStructField()
		fieldValue := resultValue.FieldByName(structFieldName)

		if fieldValue.IsValid() {
			// Convert the field value to string and set it as default
			strValue := fmt.Sprintf("%v", fieldValue.Interface())

			// You'll need to add a SetDefaultValue method to your Field interface
			// and implement it in BaseField
			if setter, ok := field.(interface{ SetDefaultValue(string) }); ok {
				setter.SetDefaultValue(strValue)
			}
			if setter, ok := field.(interface{ SetDisabled(bool) }); ok {
				setter.SetDisabled(true)
			}
		}
	}

	return nil
}
