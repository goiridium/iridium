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

//func ViewQuery(resource Resource, id string) []string {
//	fields := resource.GetForm().GetFields()
//	var rawColumns []string
//	for _, field := range fields {
//		rawColumns = append(rawColumns, field.GetKey())
//	}
//	return nil
//}
