package context

type FieldContext[M any] struct {
	Context
	Set       func(target string, value string)
	SetArr    func(target string, value []string)
	Get       func(path string) string
	GetArr    func(path string) []string
	Model     M
	Form      M
	operation string
}
