//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=City -source=./test/integration/app/config/city/model.go -driver=gorm
package city

import (
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewCityResource() CityResource {
	return Resource("City").
		Driver(gormdriver.Get[City]()).
		Icon(icons.Calendar).
		NavGroup("Resources").
		Pages(
			NewListPage(),
			NewViewPage(),
			NewCreatePage(),
			NewEditPage(),
		)
}

func GetCityTable() *CityTable {
	return Table("city", gormdriver.Get[City]()).
		Columns(
			TextColumn("Name").Sortable(),
		)
}

func GetCityForm() *CityForm {
	return Form("city", gormdriver.Get[City]()).
		Schema(
			FormInput("Name").Required(),
		)
}

func NewListPage() page.IPanelPage {
	return panel.NewPanelTablePage[City]("", "", GetCityTable()).
		Title("Appointments").
		Description("List of appointments")
}

func NewCreatePage() page.IPanelPage {
	return panel.NewPanelFormPage[City]("create", "create", GetCityForm()).
		Title("Create City").
		Description("Create a new city")
}

func NewEditPage() page.IPanelPage {
	return panel.NewPanelFormPage[City]("edit", "edit", GetCityForm()).
		Title("Create City").
		Description("Create a new city")
}

func NewViewPage() page.IPanelPage {
	return panel.NewPanelFormPage[City]("view", "view", GetCityForm()).
		Title("Create City").
		Description("Create a new city")
}
