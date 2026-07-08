package ctxTable

import "github.com/iridiumgo/iridium/core/context"

type FilterQuery struct {
	context.Context
	Name   string
	Values []string
}

func (q *FilterQuery) Get() string {
	if len(q.Values) == 0 {
		return ""
	}
	return q.Values[0]
}

func (q *FilterQuery) GetAll() []string {
	return append([]string(nil), q.Values...)
}
