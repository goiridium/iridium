package defaults

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/field/display"
	displayViews "github.com/iridiumgo/iridium/view/core/field/display"
)

func displayFieldViews() {
	bootstrap.RegisterNamedView[*display.TextConcrete](
		views.DisplayText, func(u *display.TextConcrete) (templ.Component, error) {
			return displayViews.NewText(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*display.BadgeConcrete](
		views.DisplayBadge, func(u *display.BadgeConcrete) (templ.Component, error) {
			return displayViews.NewBadge(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*display.IconConcrete](
		views.DisplayIcon, func(u *display.IconConcrete) (templ.Component, error) {
			return displayViews.NewIcon(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*display.ImageConcrete](
		views.DisplayImage, func(u *display.ImageConcrete) (templ.Component, error) {
			return displayViews.NewImage(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*display.ColorConcrete](
		views.DisplayColor, func(u *display.ColorConcrete) (templ.Component, error) {
			return displayViews.NewColor(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*display.KeyValueConcrete](
		views.DisplayKeyValue, func(u *display.KeyValueConcrete) (templ.Component, error) {
			return displayViews.NewKeyValue(u).Component(), nil
		},
	)
	bootstrap.RegisterNamedView[*display.RepeaterConcrete](
		views.DisplayRepeater, func(u *display.RepeaterConcrete) (templ.Component, error) {
			return displayViews.NewRepeater(u).Component(), nil
		},
	)
}
