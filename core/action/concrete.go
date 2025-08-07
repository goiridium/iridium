package action

import (
	"fmt"
	"github.com/a-h/templ"
	"github.com/asosick/iridium/core/field"
	"github.com/asosick/iridium/view/components/fields"
)

// TODO RENAME TO CONVENTION

type IConcreteAction interface {
	GetName() string
	GetSlug() string
	GetIcon() string
	GetLabel() string
	Component() templ.Component
}

type ConcreteAction[Context any] struct {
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
	HandlerFunc          func(ctx *Context)
	button               *fields.Button
}

func NewConcreteAction[Context any](name string) *ConcreteAction[Context] {
	return &ConcreteAction[Context]{
		Name:    name,
		Label:   name,
		Visible: true,
		button:  fields.NewButton(name),
	}
}

func (a *ConcreteAction[Context]) GetName() string {
	return a.Name
}

func (a *ConcreteAction[Context]) GetLabel() string {
	return a.Label
}

func (a *ConcreteAction[Context]) GetIcon() string {
	return a.Icon
}

func (a *ConcreteAction[Context]) GetSlug() string {
	return a.Slug
}

func (a *ConcreteAction[Context]) Component() templ.Component {
	a.button = &fields.Button{
		BaseConcreteField: field.BaseConcreteField{
			Name:       a.Name,
			Label:      a.Label,
			Attributes: a.GetAttributes(),
		},
		Icon:  a.Icon,
		Style: a.Style,
	}

	fmt.Println(a.Style)
	return a.button.Component()
}

func (a *ConcreteAction[Context]) GetAttributes() map[string]any {
	var attributes map[string]any
	attributes = map[string]any{
		"hx-post": a.Slug,
		"hx-swap": "none",
	}
	if a.RequiresConfirmation {
		attributes["hx-confirm"] = a.Confirmation
	}
	return attributes
}
