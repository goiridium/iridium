package resources

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page/pages"
)

// handoverSeen is the button on the toast that newHandoverPage sends.
var handoverSeen = notification.Register(notification.NewAction[struct{}]("e2e-handover-seen", func(*ctxnotification.Action[struct{}]) error {
	return nil
}).Label("Seen"))

// newHandoverPage is a form that sends a toast and moves on to a page that
// loads in full: another panel's, or with a Region this panel's own.
func newHandoverPage(driver *gormdriver.GormDriver[City]) pages.IPanelPage {
	city := form.New[City](driver).
		Schema(
			fields.NewInput[City]("Name"),
			fields.NewInput[City]("Region"),
		).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			model, err := ctx.FormModel()
			if err != nil {
				return err
			}
			notification.New("Handed over").Success().Actions(notification.Invoke(handoverSeen)).Send(ctx)
			if model.Region != "" {
				ctx.HardRedirect("city")
			} else {
				ctx.RedirectRaw("/modern/city")
			}
			return nil
		})
	return pages.NewPanelFormPage[City]("handover", "handover", city).
		Title("Hand over").
		NavHidden()
}
