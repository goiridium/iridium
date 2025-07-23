package app

import (
	"gorm.io/gorm"
	"iridium/core/action"
	"iridium/core/context"
	"iridium/core/form"
	"iridium/core/resource"
	"iridium/core/rules"
	"iridium/core/table"
	"iridium/view/components/columns"
	"iridium/view/components/fields"
	"iridium/view/components/filters"
	"iridium/view/page/crud"
)

type User struct {
	gorm.Model
	Name   string `json:"name"`
	Email  string `json:"email"`
	Active bool   `json:"active"`
}

type UserResource resource.Resource[User]

func NewUserResource() UserResource {
	r := resource.NewResource[User]("Users").
		SetIcon("users").
		SetTable(table.NewTable[User](
			columns.NewTextColumn("ID").SetSortable(false),
			columns.NewTextColumn("Name").SetSearchable(true).SetSearchQuery(func(query *gorm.DB, ctx table.ColumnSearchQueryContext) {
				query.Where("name LIKE ?", ctx.Value)
			}),
			columns.NewTextColumn("Email").SetSearchable(true),
			columns.NewBooleanColumn("Active"),
		).SetPaginationOptions(table.PaginationOptions{
			PerPage: 15,
		}).SetFilters(
			filters.NewFilter("email").SetQuery(func(query *gorm.DB, ctx table.FilterQueryContext) {
				query.Where("email LIKE ?", "%"+ctx.Value+"%")
			}).SetPinned(true),
			//filters.NewSelectFilter("HiThere!"),
		).SetBulkActions(
			action.NewCoreAction[User]("Joe"),
		),
		).
		SetForm(*form.NewForm[User]().
			SetFields(
				fields.NewFormInput[User]("Name").SetLabel(func(ctx *context.FieldContext[User]) string {

					return "Name"
				}).SetRules(rules.In[User]([]string{"Joe"})),
				fields.NewFormInput[User]("Whatever").SetLabel("Whatever").SetRules(rules.In[User]([]string{"Joe"})),
				fields.NewFormGrid[User]("personal-info").SetFields(
					fields.NewFormInput[User]("Email").SetLabel(func(ctx *context.FieldContext[User]) string {
						return "Joe"
					}),
					fields.NewFormInput[User]("Phone").SetDefaultValue(func(ctx *context.FieldContext[User]) string {
						ctx.Get("../Name")
						return ""
					}).SetLabel("Phone"),
				).SetFixedColumns(2),
				fields.NewFormInput[User]("Active").SetLabel("joe4").SetDefaultValue("Hello"),
			)).
		SetHeaderActions(
			*action.NewCoreAction[User]("create").SetHandler(func(ctx *context.RecordActionContext[User]) {
				ctx.HXRedirect("/admin/users/create")
			}).SetLabel(func(ctx *context.RecordActionContext[User]) string {
				return "Create"
			}),
		).
		SetPages(
			crud.NewCreatePage[User](),
			crud.NewViewPage[User](),
			crud.NewEditPage[User](),
		)
	return r
}
