package repeater

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

// KeyValueConcrete is a resolved key-value field. Its rows are repeater rows
// (RepeaterCardConcrete), each holding a key input and a value input, and it
// answers structural commands as a repeater does.
type KeyValueConcrete struct {
	*RepeaterConcrete
	KeyLabelStr   string
	ValueLabelStr string
	AddLabelStr   string
}

func NewKeyValueConcrete(name string) *KeyValueConcrete {
	return &KeyValueConcrete{RepeaterConcrete: NewRepeaterConcrete(name)}
}

func (kv *KeyValueConcrete) Component() templ.Component {
	if kv.HiddenBool {
		return templ.NopComponent
	}
	return registry.MustResolveViewFromConcrete(viewname.KeyValue, kv)
}
