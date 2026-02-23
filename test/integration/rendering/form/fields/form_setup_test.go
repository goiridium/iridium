package fields_test

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page/panel"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type BasicModel struct {
	Id   uint
	Name string
}

func (b BasicModel) GetId() uint {
	return b.Id
}

func registerNewForm(mux *http.ServeMux, def *form.FormDefinitionResolvable[BasicModel]) {
	w := wrapper.NewGeneralMux(mux)
	p := panel.NewFormPage[BasicModel]("create", "create", def)
	p.RegisterRoutes(w)
}

func generateNewForm(def *form.FormDefinitionResolvable[BasicModel]) *form.FormResolvable[BasicModel] {
	return form.NewResolvableForm[BasicModel]("test", def)
}
