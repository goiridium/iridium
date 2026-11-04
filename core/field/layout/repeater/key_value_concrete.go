package repeater

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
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
	return bootstrap.MustResolveViewFromConcrete(views.KeyValue, kv)
}
