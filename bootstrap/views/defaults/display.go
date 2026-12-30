package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/field/display"
	displayViews "github.com/goiridium/iridium/view/core/field/display"
)

func displayFieldViews() {
	register(
		views.DisplayText, func(u *display.TextConcrete) (templ.Component, error) {
			return displayViews.NewText(u).Component(), nil
		},
	)
	register(
		views.DisplayBadge, func(u *display.BadgeConcrete) (templ.Component, error) {
			return displayViews.NewBadge(u).Component(), nil
		},
	)
	register(
		views.DisplayIcon, func(u *display.IconConcrete) (templ.Component, error) {
			return displayViews.NewIcon(u).Component(), nil
		},
	)
	register(
		views.DisplayImage, func(u *display.ImageConcrete) (templ.Component, error) {
			return displayViews.NewImage(u).Component(), nil
		},
	)
	register(
		views.DisplayColor, func(u *display.ColorConcrete) (templ.Component, error) {
			return displayViews.NewColor(u).Component(), nil
		},
	)
	register(
		views.DisplayKeyValue, func(u *display.KeyValueConcrete) (templ.Component, error) {
			return displayViews.NewKeyValue(u).Component(), nil
		},
	)
	register(
		views.DisplayRepeater, func(u *display.RepeaterConcrete) (templ.Component, error) {
			return displayViews.NewRepeater(u).Component(), nil
		},
	)
}
