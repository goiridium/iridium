//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=Company -source=./test/integration/basic_app/config/company/model.go
package company

import (
	"strconv"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
)

var companyDriver driver.IDriver[Company]

func NewCompanyResource() CompanyResource {
	companyDriver = slicedriver.New[Company](&[]Company{
		{ID: 1, Name: "Apple"},
		{ID: 2, Name: "Google"},
	}, nil)

	return Resource("Company").
		NavIcon(icons.Calendar).
		NavGroup("Resources").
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

func NewListPage() pages.IPanelPage {
	return pages.NewPanelTablePage[Company]("", "", GetCompanyTable()).
		Title("Companies").
		Description("List of companies")
}

func NewViewPage() pages.IPanelPage {
	return pages.NewPanelFormRecordPage[Company]("view", "{id}/view", GetCompanyForm().Disabled()).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[Company]) (string, error) {
			return "Viewing #" + strconv.FormatUint(uint64(ctx.Model.ID), 10) + " Company", nil
		}).
		Description("View a company")
}

func NewCreatePage() pages.IPanelPage {
	return pages.NewPanelFormPage[Company]("create", "create", GetCompanyForm()).
		Title("Create Company").
		Description("Create a new company")
}

func NewEditPage() pages.IPanelPage {
	return pages.NewPanelFormRecordPage[Company]("edit", "{id}/edit", GetCompanyForm()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[Company]) (string, error) {
			return "Editing #" + strconv.FormatUint(uint64(ctx.Model.ID), 10) + " Company", nil
		}).
		Description("Edit a company")
}
