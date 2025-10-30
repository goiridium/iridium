package table

import "github.com/iridiumgo/iridium/core/table"

type TablePageResolvable[T any] struct {
	*table.TableResolvable[T]
}
