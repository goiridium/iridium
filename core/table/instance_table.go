package table

import (
	"github.com/asosick/iridium/core/driver"
	"github.com/asosick/iridium/network/request"
)

type InstanceTable[M any] struct {
	Schema  ConcreteTable[M]
	Options request.TableRequest
	Data    driver.ListQueryResult
}
