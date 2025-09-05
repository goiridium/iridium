package form

import (
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page"
)

type FormPageInstance struct {
	page.PanelPageConcrete
	Form form.FormInstance
}
