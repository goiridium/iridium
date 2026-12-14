//go:generate go run github.com/goiridium/iridium/cmd/alias -group=resource -type=City -source=./test/integration/basic_app/config/city/model.go
package city

import (
	"strconv"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/page/pages"
	"gorm.io/gorm"
)

func NewCityResource(db *gorm.DB) CityResource {
	return Resource("City").
		NavIcon(icons.Calendar).
		NavGroup("Resources").
		Pages(
			NewListPage(db),
			NewViewPage(db),
			NewCreatePage(db),
			NewEditPage(db),
		)
}

func GetCityTable(db *gorm.DB) *CityTable {
	return Table(gormdriver.New[City](db)).
		Columns(
			TextColumn("Name").Sortable(),
		)
}

func GetCityForm(db *gorm.DB) *CityForm {
	return Form(gormdriver.New[City](db)).
		Schema(
			FormInput("Name").Required(),
		)
}

func NewListPage(db *gorm.DB) pages.IPanelPage {
	return pages.NewPanelTablePage("", "", GetCityTable(db)).
		Title("Cities").
		Description("List of cities")
}
func NewViewPage(db *gorm.DB) pages.IPanelPage {
	return pages.NewPanelFormRecordPage("view", "{id}/view", GetCityForm(db).Disabled()).
		Operation(enum.FormOperationView.String()).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[City]) (string, error) {
			return "Viewing #" + strconv.FormatUint(uint64(ctx.Model.ID), 10) + " City", nil
		}).
		Description("Viewing a city")
}

func NewCreatePage(db *gorm.DB) pages.IPanelPage {
	return pages.NewPanelFormPage("create", "create", GetCityForm(db)).
		Title("Create City").
		Description("Create a new city")
}

func NewEditPage(db *gorm.DB) pages.IPanelPage {
	return pages.NewPanelFormRecordPage[City]("edit", "{id}/edit", GetCityForm(db)).
		TitleFn(func(ctx *ctxpanel.PanelPageRecord[City]) (string, error) {
			return "Editing #" + strconv.FormatUint(uint64(ctx.Model.ID), 10) + " City", nil
		}).
		Description("Editing a city")
}
