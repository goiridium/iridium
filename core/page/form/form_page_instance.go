package form

import (
	"github.com/asosick/iridium/core/form"
	"github.com/asosick/iridium/core/page/panel"
)

type FormPageInstance struct {
	panel.PanelPageConcrete
	Form form.FormConcrete
}
