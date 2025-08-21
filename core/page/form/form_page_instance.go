package form

import (
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page"
)

type FormPageInstance struct {
	page.BasePanelPage
	Form form.FormInstance
}
