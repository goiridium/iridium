package app

import (
	"gorm.io/gorm"
	"iridium/core"
	"iridium/view/components/columns"
	"iridium/view/components/fields"
	//"iridium/view/components/fields"
)

type User struct {
	gorm.Model
	Name   string `json:"name"`
	Email  string `json:"email"`
	Active bool   `json:"active"`
}

func NewUserResource() core.Resource {
	return core.NewResource(&User{}, "Users").
		SetIcon("users").
		SetColumns(
			columns.NewTextColumn("ID", "ID").Width("w-16"),
			columns.NewTextColumn("Name", "Name").Searchable(true),
			columns.NewTextColumn("Email", "Email").Searchable(true),
			columns.NewBooleanColumn("Active", "Status"),
		).
		SetForm(core.NewForm(
			fields.NewSection("User Details").
				Description("Hello world!").
				Schema(
					fields.NewInput().Text("Hello!"),
				),
			fields.NewInput().Text("Hi There!"),
			fields.NewInput().Text("Hello!!"),
			fields.NewGrid().
				Columns(map[string]int{
					"sm": 2,
					"lg": 4,
				}).
				Schema(
					fields.NewInput().Text("In Grid").ColumnSpan(1),
					fields.NewInput().Text("In 2").ColumnSpan(2),
					fields.NewInput().Text("In 2").ColumnSpan(2),
					fields.NewSwitch().Title("Switch").ColumnSpan(2),
					fields.NewSelect().Options(map[string]string{
						"1": "One",
						"2": "Two",
						"3": "Three",
					}).ColumnSpan(2),
				),
		),
		)
}
