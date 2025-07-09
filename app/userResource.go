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
		SetForm(
			&core.BaseForm{
				Schema: []core.Component{
					fields.NewSection("User Details").
						SetDescription("Hello world!").
						Schema(
							fields.NewInput().SetText("Hello!"),
						),
					fields.NewInput().SetText("Hi There!"),
					fields.NewInput().SetText("Hello!!"),
					fields.NewGrid().
						SetColumns(map[string]int{
							"sm": 2,
							"lg": 4,
						}).
						Schema(
							fields.NewInput().SetText("In Grid").ColumnSpan(1),
							fields.NewInput().SetText("In 2").ColumnSpan(2),
							fields.NewInput().SetText("In 2").ColumnSpan(2),
						),
				},
				//,					fields.Input("Name", "Name").Required(true),
				//					fields.NewTextInput("Email", "Email").Required(true),
				//					fields.NewSelect("Active", "Status").Options(map[string]interface{}{
				//						"true":  "Active",
				//						"false": "Inactive",
				//					}),
			},
		)
}

//SetHeaderActions(
//	actions.NewCreateAction(),
//	actions.NewImportAction(),
//).
//SetTableActions(
//	actions.NewViewAction(),
//	actions.NewEditAction(),
//	actions.NewDeleteAction(),
//)
