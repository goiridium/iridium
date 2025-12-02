//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=Company -source=./test/integration/app/config/company/model.go -driver=array
package company

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/arraydriver"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

var companyDriver driver.IDriver[Company]

func NewCompanyResource() CompanyResource {
	companyDriver = arraydriver.NewArrayDriver[Company]([]Company{
		{Name: "Apple"},
		{Name: "Google"},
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

func NewListPage() page.IPanelPage {
	return panel.NewPanelTablePage[Company]("", "", GetCompanyTable()).
		Title("Appointments").
		Description("List of appointments")
}

func NewCreatePage() page.IPanelPage {
	return panel.NewPanelFormPage[Company]("create", "create", GetCompanyForm()).
		Title("Create City").
		Description("Create a new city")
}

func NewEditPage() page.IPanelPage {
	return panel.NewPanelFormPage[Company]("edit", "edit", GetCompanyForm()).
		Title("Create City").
		Description("Create a new city")
}

func NewViewPage() page.IPanelPage {
	return panel.NewPanelFormPage[Company]("view", "view", GetCompanyForm()).
		Title("Create City").
		Description("Create a new city")
}
