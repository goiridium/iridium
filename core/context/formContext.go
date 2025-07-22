package context

import "net/http"

type FormContext interface {
	Set(target string, value any)
	Get(path string) any
}

type FieldContext[M any] struct {
	Setter    func(target string, value any)
	Getter    func(path string) any
	Request   *http.Request
	Model     M
	operation string
}

func (fc FieldContext[M]) Set(target string, value any) {
	fc.Setter(target, value)
}

func (fc FieldContext[M]) Get(path string) any {
	return fc.Getter(path)
}

type TableFieldContext[M any] struct {
}
