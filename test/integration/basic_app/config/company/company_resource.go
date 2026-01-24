//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Company -source=./test/integration/app/config/company/model.go -driver=array
package company

import (
	"strconv"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/arraydriver"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/view/icon/icons"
)

var companyDriver driver.IDriver[Company]

func NewCompanyResource() CompanyResource {
	companyDriver = arraydriver.NewArrayDriver[Company](&[]Company{
		{Id: 1, Name: "Apple"},
		{Id: 2, Name: "Google"},
	})

	return Resource("Company").
		Driver(companyDriver).
		Icon(icons.Calendar).
		NavGroup("Resources").
		Pages(
			NewListPage(),
			NewViewPage(),
			NewCreatePage(),
			NewEditPage(),
		)
}

func GetCompanyTable() *CompanyTable {
	return Table("city", companyDriver).
		Columns(
			TextColumn("Name").Sortable(),
		)

}

func GetCompanyForm() *CompanyForm {
	return Form("city", companyDriver).
		Schema(
			FormInput("Name").Required(),
		)
}

func NewListPage() IPanel.IPanelPage {
	return panel.NewPanelTablePage[Company]("", "", GetCompanyTable()).
		Title("Companies").
		Description("List of companies")
}

func NewViewPage() IPanel.IPanelPage {
	return panel.NewPanelFormRecordPage[Company]("view", "{id}/view", GetCompanyForm(), companyDriver).
		TitleFn(func(ctx *context.PanelPageRecordContext[Company]) string {
			return "Viewing #" + strconv.FormatUint(uint64(ctx.Model.Id), 10) + " Company"
		}).
		Description("View a company")
}

func NewCreatePage() IPanel.IPanelPage {
	return panel.NewPanelFormPage[Company]("create", "create", GetCompanyForm()).
		Title("Create Company").
		Description("Create a new company")
}

func NewEditPage() IPanel.IPanelPage {
	return panel.NewPanelFormRecordPage[Company]("edit", "{id}/edit", GetCompanyForm(), companyDriver).
		TitleFn(func(ctx *context.PanelPageRecordContext[Company]) string {
			return "Editing #" + strconv.FormatUint(uint64(ctx.Model.Id), 10) + " Company"
		}).
		Description("Edit a company")
}
