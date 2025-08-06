package context

type FieldContext[M any] struct {
	Context
	Set       func(target string, value string)
	Get       func(path string) any
	Model     M
	Form      M
	operation string
}
