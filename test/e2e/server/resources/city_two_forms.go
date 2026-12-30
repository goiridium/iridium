package resources

import (
	"fmt"
	"strings"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/widget/formwidget"
)

// newTwoFormsPage shows one form as the page's own, in two widgets and in an
// action's modal, for the spec that checks each one's labels, messages and
// rows are its own. The action's slug starts with a digit, so an id made from
// it does too.
func newTwoFormsPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	city := form.New[City](driver).
		Operation(enum.FormOperationCreate.String()).
		FillState(func(ctx *ctxform.FormSubmit[City]) error {
			if err := ctx.SetStateCollection("Attributes", []string{"attr-a", "attr-b", "attr-c"}); err != nil {
				return err
			}
			for index, key := range []string{"colour", "size", "fit"} {
				if err := ctx.SetStateValue(fmt.Sprintf("Attributes[%d].Key", index), formstate.Present(key)); err != nil {
					return err
				}
			}
			return nil
		}).
		Schema(
			fields.NewInput[City]("Name").Required().Live(),
			fields.NewSelect[City]("Region").
				Searchable().
				SearchResultsUsing(func(ctx *ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
					var found []collections.Pair[string, string]
					for _, region := range cityRegionOptions {
						if strings.Contains(strings.ToLower(region.Value), strings.ToLower(ctx.Search)) {
							found = append(found, region)
						}
					}
					return found, nil
				}),
			fields.NewRadio[City]("Logo").Label("Shape").Options(cityLogoOptions),
			fields.NewTime[City]("Founded"),
			fields.NewFileUpload[City]("DataFile").Label("Data").Path("city_data"),
			tabs.NewTabContainer[City]("Details").Schema(
				tabs.NewTab[City]("About").Schema(fields.NewTextArea[City]("Description")),
				tabs.NewTab[City]("More").Schema(fields.NewInput[City]("Notes")),
			),
			repeater.NewKeyValue[City]("Attributes").Reorderable(),
		).
		Action(func(*ctxform.FormSubmit[City]) error { return nil })
	return pages.NewPanelFormPage[City]("two-forms", "two-forms", city).
		Title("Two forms").
		FooterWidgets(formwidget.New("first", city), formwidget.New("second", city)).
		HeaderActions(page.NewHeaderAction[City]("2nd city").ModalForm(city)).
		NavHidden()
}
