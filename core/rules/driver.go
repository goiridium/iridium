package rules

import "github.com/asosick/iridium/core/context"

// TODO - update for driver support.

type ExistsChecker[Context context.CustomContext] func(ctx Context, table, column string, value string) bool
type UniqueChecker[Context context.CustomContext] func(ctx Context, table, column string, value string, exceptID string) bool

// ExistsRule checks if a value exists in your chosen data based on your provided resource driver.
// For a GORM struct, this will check the database has a record with the provided ID.
func ExistsRule[Context context.CustomContext](table, column string, check ExistsChecker[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
func UniqueRule[Context context.CustomContext](table, column, exceptID string, check UniqueChecker[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
