package action

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium/view/components/fields"
)

type IConcreteAction interface {
	GetName() string
	GetSlug() string
	GetIcon() string
	GetLabel() string
}

type ConcreteAction struct {
	Name                 string
	Label                string
	Icon                 string
	Slug                 string
	Url                  string
	Color                string
	Style                fields.ButtonStyle
	Confirmation         string
	Visible              bool
	RequiresConfirmation bool
	Attributes           templ.Attributes
	Button               *fields.Button
}

func NewConcreteAction(name string) *ConcreteAction {
	return &ConcreteAction{
		Name:    name,
		Label:   name,
		Visible: true,
		Button:  fields.NewButton(name),
	}
}

func (a *ConcreteAction) GetName() string {
	return a.Name
}

func (a *ConcreteAction) GetLabel() string {
	return a.Label
}

func (a *ConcreteAction) GetIcon() string {
	return a.Icon
}

func (a *ConcreteAction) GetSlug() string {
	return a.Slug
}
