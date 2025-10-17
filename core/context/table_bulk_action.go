package context

type TableBulkActionContext[T any] struct {
	Context
	Models []T
}
