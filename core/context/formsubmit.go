package context

type FormSubmitContext[M any] struct {
	Context
	Model      M
	Form       M
	FieldNames []string
}
