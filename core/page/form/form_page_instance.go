package form

import (
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
)

type FormPageInstance struct {
	panel.PanelPageConcrete
	Form form.FormConcrete
}
