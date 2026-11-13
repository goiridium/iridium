package fields_test

import (
	"net/http"

	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/panel"
	"github.com/goiridium/iridium/network/wrapper"
)

type BasicModel struct {
	Id   uint
	Name string
}

func (b BasicModel) GetID() uint {
	return b.Id
}

func registerNewForm(mux *http.ServeMux, def *form.FormDefinitionResolvable[BasicModel]) {
	w := wrapper.NewGeneralMux(mux)
	p := panel.NewStandaloneFormPage[BasicModel]("create", "create", def)
	p.RegisterRoutes(w)
}

func generateNewForm(def *form.FormDefinitionResolvable[BasicModel]) *form.FormResolvable[BasicModel] {
	return form.NewFormResolvable[BasicModel]("test", def)
}
