package resource

import (
	"iridium/core/form"
	"iridium/core/page"
)

type BaseResourcePage[T any] struct {
	page.BasePage
	Form form.CoreForm[T]
}
