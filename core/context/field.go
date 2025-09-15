package context

import (
	"net/url"
)

type FieldContext[M any] struct {
	FormSubmitContext[M]
	RenderConfig
	Set          func(target string, value string) error
	SetArr       func(target string, value []string) error
	Get          func(path string) (string, error)
	GetArr       func(path string) ([]string, error)
	Data         url.Values
	WillValidate bool
}

type RenderConfig struct {
	WillValidate bool
}
