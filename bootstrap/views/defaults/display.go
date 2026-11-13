package defaults

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/internal/registry"
	displayViews "github.com/goiridium/iridium/view/core/field/display"
)

func displayFieldViews() {
	registry.RegisterNamedView[*display.TextConcrete](
		views.DisplayText, func(u *display.TextConcrete) (templ.Component, error) {
			return displayViews.NewText(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*display.BadgeConcrete](
		views.DisplayBadge, func(u *display.BadgeConcrete) (templ.Component, error) {
			return displayViews.NewBadge(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*display.IconConcrete](
		views.DisplayIcon, func(u *display.IconConcrete) (templ.Component, error) {
			return displayViews.NewIcon(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*display.ImageConcrete](
		views.DisplayImage, func(u *display.ImageConcrete) (templ.Component, error) {
			return displayViews.NewImage(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*display.ColorConcrete](
		views.DisplayColor, func(u *display.ColorConcrete) (templ.Component, error) {
			return displayViews.NewColor(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*display.KeyValueConcrete](
		views.DisplayKeyValue, func(u *display.KeyValueConcrete) (templ.Component, error) {
			return displayViews.NewKeyValue(u).Component(), nil
		},
	)
	registry.RegisterNamedView[*display.RepeaterConcrete](
		views.DisplayRepeater, func(u *display.RepeaterConcrete) (templ.Component, error) {
			return displayViews.NewRepeater(u).Component(), nil
		},
	)
}
