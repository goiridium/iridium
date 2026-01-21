package ctxTable

import "github.com/iridiumgo/iridium/core/context"

type FilterQuery struct {
	context.Context
	Name  string
	Value string
}
