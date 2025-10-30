package panel

import (
	"context"

	"github.com/iridiumgo/iridium/core/page/new/form"
)

type PanelFormPage[T any] struct {
	panelPage PanelPageResolvable
	form      form.FormPage[T]
}

func (pfp *PanelFormPage[T]) Resolve(ctx context.Context) *PanelPageInstance {
	return &PanelPageInstance{
		//PanelPageConcrete: pfp.panelPage.Resolve(ctx),
		//Content: pfp.form.Component(),
	}
}
