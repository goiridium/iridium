package action

import "iridium/core/context"

// TODO RENAME TO CONVENTION

type ConcreteAction[M any] struct {
	Name                 string
	Label                string
	Icon                 string
	Slug                 string
	Url                  string
	Color                string
	Confirmation         string
	Visible              bool
	RequiresConfirmation bool
	HandlerFunc          func(ctx *context.RecordActionContext[M])
}

func (a *ConcreteAction[M]) GetName() string {
	return a.Name
}

func (a *ConcreteAction[M]) GetLabel() string {
	return a.Label
}
