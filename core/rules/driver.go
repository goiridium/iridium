package rules

import "github.com/iridiumgo/iridium/core/context"

// TODO - update for driver support.

type ExistsChecker[M any] func(ctx *context.FieldContext[M], table, column string, value string) bool
type UniqueChecker[M any] func(ctx *context.FieldContext[M], table, column string, value string, exceptID string) bool

// ExistsRule checks if a value exists in your chosen data based on your provided resource driver.
// For a GORM struct, this will check the database has a record with the provided ID.
func ExistsRule[M any](table, column string, check ExistsChecker[M]) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if !check(ctx, table, column, s) {
				return false, "Does not exist"
			}
		}
		return true, ""
	}
}

// UniqueRule checks if a value is unique in your chosen data based on your provided resource driver.
// For a GORM struct, this will check the database has a record with the provided ID.
func UniqueRule[M any](table, column, exceptID string, check UniqueChecker[M]) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if !check(ctx, table, column, s, exceptID) {
				return false, "Must be unique"
			}
		}
		return true, ""
	}
}
