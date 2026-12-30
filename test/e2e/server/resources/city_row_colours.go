package resources

import (
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	colcfg "github.com/goiridium/iridium/core/table/column/columns/config"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// newRowColoursPage colours its rows with RowBackgroundColorFn: Auckland
// light (#fde68a, dark text), Berlin dark (#1e3a8a, light text), Calgary a
// translucent tint that keeps the theme's text colour. Every row has a link,
// an outline and a destructive button, an outline badge and the coloured
// badges.
func newRowColoursPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	colours := map[string]string{
		"Auckland": "#fde68a",
		"Berlin":   "#1e3a8a",
		"Calgary":  "color-mix(in oklab, #22c55e 15%, transparent)",
	}
	none := func(*ctxtable.TableRowAction[City]) error { return nil }
	badge := func(name, label string, variant colcfg.BadgeVariant) *columns.BadgeColumnResolvable[City] {
		return columns.NewBadge[City](name).Label(label).Variant(variant).
			StateFn(func(string, *ctxdriver.TableCell[City]) (string, error) { return label, nil })
	}
	return pages.NewPanelTablePage[City]("row-colours", "row-colours", table.New[City](driver).
		Columns(
			columns.NewText[City]("Name"),
			columns.NewBadge[City]("Region").Variant(colcfg.BadgeOutline),
			badge("Description", "Late", colcfg.BadgeDestructive),
			badge("Notes", "Open", colcfg.BadgeSuccess),
			badge("Logo", "New", colcfg.BadgeInfo),
		).
		RowBackgroundColorFn(func(ctx *ctxtable.TableRowAction[City]) (string, error) {
			return colours[ctx.Model.Name], nil
		}).
		RowActions(
			tableactions.NewRowAction[City]("open").Label("Open").Link().Callback(none),
			tableactions.NewRowAction[City]("copy").Label("Copy").Outline().Callback(none),
			tableactions.NewRowAction[City]("remove").Label("Remove").Destructive().Callback(none),
		).
		PerPage(5)).
		Title("Row colours").
		NavHidden()
}
