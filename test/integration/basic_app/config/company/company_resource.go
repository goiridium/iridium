//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Company -source=./test/integration/basic_app/config/company/model.go
package company

import (
	"strconv"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

var companyDriver driver.IDriver[Company]

func NewCompanyResource() CompanyResource {
	companyDriver = slicedriver.NewSliceDriver[Company](&[]Company{
		{ID: 1, Name: "Apple"},
		{ID: 2, Name: "Google"},
	}, nil)

	return Resource("Company").
		Driver(companyDriver).
		NavigationIcon(icons.Calendar).
		NavigationGroup("Resources").
		Pages(
			NewListPage(),
			NewViewPage(),
			NewCreatePage(),
			NewEditPage(),
		)
}

func GetCompanyTable() *CompanyTable {
	return Table(companyDriver).
		Columns(
			TextColumn("Name").Sortable(),
		)

}

func GetCompanyForm() *CompanyForm {
	return Form(companyDriver).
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
	return panel.NewPanelFormRecordPage[Company]("view", "{id}/view", GetCompanyForm().Disabled()).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[Company]) string {
			return "Viewing #" + strconv.FormatUint(uint64(ctx.Model.ID), 10) + " Company"
		}).
		Description("View a company")
}

func NewCreatePage() IPanel.IPanelPage {
	return panel.NewPanelFormPage[Company]("create", "create", GetCompanyForm()).
		Title("Create Company").
		Description("Create a new company")
}

func NewEditPage() IPanel.IPanelPage {
	return panel.NewPanelFormRecordPage[Company]("edit", "{id}/edit", GetCompanyForm()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[Company]) string {
			return "Editing #" + strconv.FormatUint(uint64(ctx.Model.ID), 10) + " Company"
		}).
		Description("Edit a company")
}
