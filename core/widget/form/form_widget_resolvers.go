package form

import (
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/widget"
)

type FormWidgetResolvable[M core.Model] struct {
	widget.WidgetResolvable[*ctxWidget.Widget]
	Form *form.FormResolvable[M]
}

func NewResolvableTableWidget[M core.Model](slug string, definition *form.FormDefinitionResolvable[M]) *FormWidgetResolvable[M] {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}
	return &FormWidgetResolvable[M]{
		WidgetResolvable: *widget.NewResolvableWidget[*ctxWidget.Widget](slug),
		Form:             form.NewResolvableForm(slug, definition),
	}
}
