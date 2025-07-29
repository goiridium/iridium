package action

// TODO RENAME TO CONVENTION

type ConcreteAction struct {
	Name                 string
	Label                string
	Icon                 string
	Slug                 string
	Url                  string
	Color                string
	Confirmation         string
	Visible              bool
	RequiresConfirmation bool
}
