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
			fields.NewInput("ID"),
			fields.NewInput("Name"),
			fields.NewInput("Email"),
			fields.NewSwitch("Active"),
		),
		)
}
