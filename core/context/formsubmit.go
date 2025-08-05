package context

type FormSubmitContext[M any] struct {
	Context
	Model      M
	FieldNames []string
}
