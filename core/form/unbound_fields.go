package form

import (
	"net/url"
	"reflect"
	"strings"
	"sync"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field/fieldUtil"
	"github.com/goiridium/iridium/core/form/formConfig"
	"github.com/goiridium/iridium/core/logger"
)

type unboundField struct {
	model reflect.Type
	name  string
}

// warnedUnbound holds the fields already warned about, so each is logged once.
var warnedUnbound sync.Map

// warnUnboundFields logs, in development, each submitted field whose name
// matches no field of the model a save decodes into: the decoder drops its
// value without an error. The usual causes are a name in the wrong case, an
// unexported field, and a struct field with a different `form` tag. Only the
// first part of a nested name is checked, so a map's keys never warn.
func warnUnboundFields(model reflect.Type, values url.Values) {
	if model == nil || !config.Config.IsDevelopment() {
		return
	}
	for key := range values {
		name := key
		if cut := strings.IndexAny(name, formConfig.DataPathDelimiter+"["); cut >= 0 {
			name = name[:cut]
		}
		if name == "" {
			continue
		}
		if _, ok := fieldUtil.ModelFieldType(model, name); ok {
			continue
		}
		if _, seen := warnedUnbound.LoadOrStore(unboundField{model: model, name: name}, struct{}{}); seen {
			continue
		}
		logger.Warn("form field %q matches no field of %s, so a save drops its value: check the name's case, "+
			"that the struct field is exported and its form tag", name, model.String())
	}
}
