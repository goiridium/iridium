package core

import (
	"context"
	"github.com/a-h/templ"
	"io"
)

type ActionContext struct {
	Resource Resource
	Id       string
}

type Action interface {
	GetLabel() string
	GetIcon() string
	SetSlug(string) Action
	GetSlug() string
	GetUrl() string
	GetAction() func()
	SetAction(func()) Action
	GetMethod() string
	GetConfirmation() string
	GetColor() string
	RequiresConfirmation() bool
	IsVisible() bool
	Component() templ.Component
	ExecuteAction()
}

type BaseAction struct {
	Label                    string
	Icon                     string
	Url                      string
	Action                   func()
	Method                   string
	Confirmation             string
	Color                    string
	Visible                  bool
	DoesRequiresConfirmation bool
}

func (ba *BaseAction) SetSlug(slug string) Action {
	ba.Label = slug
	return ba
}

func (ba *BaseAction) GetSlug() string {
	return ba.Label
}

func (ba *BaseAction) SetAction(f func()) Action {
	ba.Action = f
	return ba
}

func (ba *BaseAction) GetLabel() string {
	return ba.Label
}

func (ba *BaseAction) GetIcon() string {
	return ba.Icon
}

func (ba *BaseAction) GetUrl() string {
	return ba.Url
}

func (ba *BaseAction) GetAction() func() {
	return ba.Action
}

func (ba *BaseAction) GetMethod() string {
	return ba.Method
}

func (ba *BaseAction) GetConfirmation() string {
	return ba.Confirmation
}

func (ba *BaseAction) GetColor() string {
	return ba.Color
}

func (ba *BaseAction) RequiresConfirmation() bool {
	return ba.DoesRequiresConfirmation
}

func (ba *BaseAction) IsVisible() bool {
	return ba.Visible
}

func (ba *BaseAction) ExecuteAction() {
	if ba.Action != nil {
		ba.Action()
	}
}

func (ba *BaseAction) Component() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return nil // Empty component
	})
}
