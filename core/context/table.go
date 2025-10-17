package context

import "github.com/iridiumgo/iridium/network/request"

type TableContext[M any] struct {
	Context
	TableRequest request.TableRequest
}
