package action

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field/components"
)

type IActionConcrete interface {
	GetName() string
	GetSlug() string
	GetIcon() *icon.Icon
	GetLabel() string
	ISetTrailingId(id string)
	Component() templ.Component
}

type ActionConcrete struct {
	Name                 string
	Label                string
	Icon                 *icon.Icon
	Slug                 string
	Url                  string
	Color                string
	Style                components.ButtonStyle
	Confirmation         string
	Visible              bool
	RequiresConfirmation bool
	Attributes           templ.Attributes
	ViewComponent        templ.Component
}

func NewActionConcrete(name string) *ActionConcrete {
	return &ActionConcrete{
		Name:    name,
		Label:   name,
		Visible: true,
	}
}

func (a *ActionConcrete) GetName() string {
	return a.Name
}

func (a *ActionConcrete) GetLabel() string {
	return a.Label
}

func (a *ActionConcrete) GetIcon() *icon.Icon {
	return a.Icon
}

func (a *ActionConcrete) GetSlug() string {
	return a.Slug
}

func (a *ActionConcrete) ISetTrailingId(id string) {
	if a.Attributes == nil {
		return
	}
	_, found := a.Attributes["hx-post"]
	if !found {
		return
	}
	a.Attributes["hx-post"] = a.Attributes["hx-post"].(string) + "/" + id
}

func (a *ActionConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.ActionView, a)
}
