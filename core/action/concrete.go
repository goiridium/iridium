package action

// TODO RENAME TO CONVENTION

type IConcreteAction interface {
	GetName() string
	GetSlug() string
	GetIcon() string
	GetLabel() string
}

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

func (a *ConcreteAction[Context]) GetIcon() string {
	return a.Icon
}

func (a *ConcreteAction[Context]) GetSlug() string {
	return a.Slug
}
