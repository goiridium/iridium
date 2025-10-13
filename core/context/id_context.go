package context

type IDContext[T any] struct {
	Context
	IDs []string
}
