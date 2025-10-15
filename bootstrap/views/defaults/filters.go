package defaults

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/app/models"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/view/components/fields"
)

func filterViews() {
	bootstrap.RegisterNamedView[*filter.SwitchFilterConcrete[models.User]](
		views.TableSwitchFilter, func(u *filter.SwitchFilterConcrete[models.User]) (templ.Component, error) {
			return fields.NewSwitch(u).Component(), nil
		},
	)
}
