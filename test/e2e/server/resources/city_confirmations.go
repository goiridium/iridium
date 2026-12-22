package resources

import (
	"strconv"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// newConfirmationsPage is a table whose bulk action and icon-only row action
// ask before they run, in Iridium's own words.
func newConfirmationsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	cities := table.New[City](driver).
		Columns(columns.NewText[City]("Name")).
		BulkActions(
			tableactions.NewBulkAction[City]("archive").
				Label("Archive").
				RequiresConfirmation().
				Callback(func(ctx *ctxtable.TableBulkAction[City]) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Selected-Count", strconv.Itoa(len(ctx.Models)))
					return nil
				}),
		).
		RowActions(
			tableactions.NewRowAction[City]("remove").
				Label("").
				Icon(icons.Trash2).
				Tooltip("Remove").
				RequiresConfirmation().
				Callback(func(*ctxtable.TableRowAction[City]) error { return nil }),
		)
	return pages.NewPanelTablePage[City]("confirmations", "confirmations", cities).
		Title("Confirmations").
		NavHidden()
}
