//go:generate go run github.com/iridiumgo/iridium/cmd/alias -group=resource -type=City -source=./test/integration/basic_app/config/city/model.go -driver=gorm
package city

import (
	"strconv"

	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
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
	return Table(gormdriver.Get[City]()).
		Columns(
			TextColumn("Name").Sortable(),
		)
}

func GetCityForm() *CityForm {
	return Form(gormdriver.Get[City]()).
		Schema(
			FormInput("Name").Required(),
		)
}

func NewListPage() IPanel.IPanelPage {
	return panel.NewPanelTablePage[City]("", "", GetCityTable()).
		Title("Cities").
		Description("List of cities")
}
func NewViewPage() IPanel.IPanelPage {
	return panel.NewPanelFormRecordPage[City]("view", "{id}/view", GetCityForm()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecordContext[City]) string {
			return "Viewing #" + strconv.FormatUint(uint64(ctx.Model.ID), 10) + " City"
		}).
		Description("Viewing a city")
}

func NewCreatePage() IPanel.IPanelPage {
	return panel.NewPanelFormPage[City]("create", "create", GetCityForm()).
		Title("Create City").
		Description("Create a new city")
}

func NewEditPage() IPanel.IPanelPage {
	return panel.NewPanelFormRecordPage[City]("edit", "{id}/edit", GetCityForm()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecordContext[City]) string {
			return "Editing #" + strconv.FormatUint(uint64(ctx.Model.ID), 10) + " City"
		}).
		Description("Editing a city")
}
