package column

type ColumnInstance[T any] struct {
	ColumConcrete[T]
	ColumnCellConcrete[T]
	ValueStr string
}
