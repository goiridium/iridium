package table

import (
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/table"
)

type TablePageResolvable[T any] struct {
	page.BasePage
	*table.TableResolvable[T]
}
