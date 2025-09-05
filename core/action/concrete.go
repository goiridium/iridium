package action

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/field/components"
)

type IConcreteAction interface {
	GetName() string
	GetSlug() string
	GetIcon() *icon.Icon
	GetLabel() string
	Component() templ.Component
}

type ConcreteAction struct {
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
	Button               *components.Button
}

func NewConcreteAction(name string) *ConcreteAction {
	return &ConcreteAction{
		Name:    name,
		Label:   name,
		Visible: true,
		Button:  components.NewButton(name),
	}
}

func (a *ConcreteAction) GetName() string {
	return a.Name
}

func (a *ConcreteAction) GetLabel() string {
	return a.Label
}

func (a *ConcreteAction) GetIcon() *icon.Icon {
	return a.Icon
}

func (a *ConcreteAction) GetSlug() string {
	return a.Slug
}

func (a *ConcreteAction) Component() templ.Component {
	a.Button = a.Button.SetLabel(a.Label).SetIcon(a.Icon).SetStyle(a.Style).SetAttributes(a.Attributes)
	comp, err := bootstrap.ResolveTypedView[ConcreteAction](views.ActionView, a)
	if err != nil {
		panic(err)
	}
	return comp
}
