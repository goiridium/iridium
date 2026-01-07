package context

import "github.com/iridiumgo/iridium/network/request"
import "github.com/iridiumgo/iridium/core"

type Table[M core.Model] struct {
	Context
	TableRequest request.TableRequest
}
