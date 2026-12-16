package resources

import (
	"errors"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
)

// newInlineEditPage is a table whose selects save as they change: the styled
// select in one column, the browser's own in the next. Saving "Refused"
// fails, so a spec can see what a failed save leaves in the cell.
func newInlineEditPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	options := []collections.Pair[string, string]{
		{Key: "Edmonton", Value: "Edmonton"},
		{Key: "Red Deer", Value: "Red Deer"},
		{Key: "Kamloops", Value: "Kamloops"},
		{Key: "Refused", Value: "Refused"},
	}
	allow := func(*ctxtable.InlineEdit[City]) bool { return true }
	save := func(set func(city *City, state string)) func(string, *ctxtable.InlineEdit[City]) error {
		return func(state string, ctx *ctxtable.InlineEdit[City]) error {
			if state == "Refused" {
				return errors.New("the region is closed")
			}
			set(ctx.Model, state)
			_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
			return err
		}
	}
	cities := table.New[City](driver).
		ID("inline-edit").
		Columns(
			columns.NewText[City]("Name"),
			columns.NewSelect[City]("Region").
				Options(options).
				AuthorizeUsing(allow).
				UpdateUsing(save(func(city *City, state string) { city.Region = state })),
			columns.NewSelect[City]("Notes").
				Field(fields.NewSelect[City]("Notes").Options(options).Native()).
				AuthorizeUsing(allow).
				UpdateUsing(save(func(city *City, state string) { city.Notes = state })),
		)
	return pages.NewPanelTablePage[City]("inline-edit", "inline-edit", cities).
		Title("Inline edits").
		NavHidden()
}
