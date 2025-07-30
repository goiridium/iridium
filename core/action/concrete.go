package action

// TODO RENAME TO CONVENTION

type ConcreteAction[Context any] struct {
	Name                 string
	Label                string
	Icon                 string
	Slug                 string
	Url                  string
	Color                string
	Confirmation         string
	Visible              bool
	RequiresConfirmation bool
	HandlerFunc          func(ctx *Context)
}

func (a *ConcreteAction[Context]) GetName() string {
	return a.Name
}

func (a *ConcreteAction[Context]) GetLabel() string {
	return a.Label
}
