//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=City -source=./test/integration/basic_app/config/city/model.go
package city

import (
	"strconv"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
)

func NewCityResource() CityResource {
	return Resource("City").
		NavIcon(icons.Calendar).
		NavGroup("Resources").
		Pages(
			NewListPage(),
			NewViewPage(),
			NewCreatePage(),
			NewEditPage(),
		)
}

func GetCityTable() *CityTable {
	return Table(gormdriver.New[City]()).
		Columns(
			TextColumn("Name").Sortable(),
		)
}

func GetCityForm() *CityForm {
	return Form(gormdriver.New[City]()).
		Schema(
			FormInput("Name").Required(),
		)
}

func NewListPage() pages.IPanelPage {
	return pages.NewPanelTablePage("", "", GetCityTable()).
		Title("Cities").
		Description("List of cities")
}
func NewViewPage() pages.IPanelPage {
	return pages.NewPanelFormRecordPage("view", "{id}/view", GetCityForm().Disabled()).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[City]) string {
			return "Viewing #" + strconv.FormatUint(uint64(ctx.Model.ID), 10) + " City"
		}).
		Description("Viewing a city")
}

func NewCreatePage() pages.IPanelPage {
	return pages.NewPanelFormPage("create", "create", GetCityForm()).
		Title("Create City").
		Description("Create a new city")
}

func NewEditPage() pages.IPanelPage {
	return pages.NewPanelFormRecordPage[City]("edit", "{id}/edit", GetCityForm()).
		TitleFn(func(ctx *ctxPanel.PanelPageRecord[City]) string {
			return "Editing #" + strconv.FormatUint(uint64(ctx.Model.ID), 10) + " City"
		}).
		Description("Editing a city")
}
