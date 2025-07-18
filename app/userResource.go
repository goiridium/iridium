package app

import (
	"gorm.io/gorm"
	"iridium/core"
	"iridium/core/context"
	"iridium/view/components/columns"
	"iridium/view/components/fields"
	"iridium/view/components/filters"
	"iridium/view/page/crud"
	"math/rand"
	"strconv"
)

type User struct {
	gorm.Model
	Name   string `json:"name"`
	Email  string `json:"email"`
	Active bool   `json:"active"`
}

type UserResource core.Resource[User]

func NewUserResource() UserResource {
	r := core.NewResource[User]("Users").
		SetIcon("users").
		SetTable(core.NewTable[User](
			columns.NewTextColumn("ID").SetSortable(false),
			columns.NewTextColumn("Name").SetSearchable(true).SetSearchQuery(func(query *gorm.DB, ctx core.ColumnSearchQueryContext) {
				query.Where("name LIKE ?", ctx.Value)
			}),
			columns.NewTextColumn("Email").SetSearchable(true),
			columns.NewBooleanColumn("Active"),
		).SetPaginationOptions(core.PaginationOptions{
			PerPage: 15,
		}).SetFilters(
			filters.NewFilter("email").SetQuery(func(query *gorm.DB, ctx core.FilterQueryContext) {
				query.Where("email LIKE ?", "%"+ctx.Value+"%")
			}).SetPinned(true),
			//filters.NewSelectFilter("HiThere!"),
		).SetBulkActions(
			core.NewCoreAction[User]("Joe"),
		),
		).
		SetForm(core.NewForm[User](
			fields.NewInput("ID").SetLabel(func(ctx *context.FieldContext) string {
				return strconv.Itoa(rand.Int())
			}).SetDefaultValue(func(ctx *context.FieldContext) string {
				return "JOE"
			}),
			fields.NewInput("Name"),
			fields.NewInput("Email"),
			//fields.NewSwitch("Active"),
			//fields.NewSection("hello").Schema(),
		)).
		//SetHeaderActions(
		//	core.NewCoreAction[User]("create").SetHandler(func(ctx *core.RecordActionContext[User]) {
		//		fmt.Println(ctx.Request.URL.Path)
		//		ctx.HXRedirect("/admin/users/create")
		//	}).SetLabel(func(ctx *core.RecordActionContext[User]) string {
		//		return "Create"
		//	}),
		//))
		SetPages(
			crud.NewCreatePage[User](),
			crud.NewViewPage[User](),
			crud.NewEditPage[User](),
		)
	return r
}
