package defaults

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/view/pages/example"
)

func pageViews() {
	bootstrap.RegisterStaticView(views.PageLogin, example.Login())
}
