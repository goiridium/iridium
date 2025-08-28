package context

import (
	"net/url"

	"github.com/asosick/iridium/core/enum"
)

type FieldContext[M any] struct {
	Context
	RenderConfig
	Set          func(target string, value string) error
	SetArr       func(target string, value []string) error
	Get          func(path string) (string, error)
	GetArr       func(path string) ([]string, error)
	Model        *M
	Operation    enum.FormOperation
	Data         url.Values
	WillValidate bool
}

type RenderConfig struct {
	WillValidate bool
}
