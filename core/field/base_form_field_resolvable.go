package field

import (
	"errors"
	"net/http"

	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseFormFieldResolvable[Context context.CustomContext] struct {
	BaseFieldResolvable[Context]
	FormRouteFn func(r *http.Request) (string, error)
	LiveBool    util.Resolvable[Context, bool]
	DebounceStr util.Resolvable[Context, string]
}

func NewBaseFormFieldResolvable[Context context.CustomContext](name string) *BaseFormFieldResolvable[Context] {
	return &BaseFormFieldResolvable[Context]{
		BaseFieldResolvable: *NewBaseFieldResolvable[Context](name),
		FormRouteFn: func(r *http.Request) (string, error) {
			return "", errors.New("form route callback not implemented")
		},
	}
}

func (bf *BaseFormFieldResolvable[Context]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	bf.FormRouteFn = fn
}

func (bf *BaseFormFieldResolvable[Context]) Copy() BaseFormFieldResolvable[Context] {
	return BaseFormFieldResolvable[Context]{
		BaseFieldResolvable: bf.BaseFieldResolvable.Copy(),
		FormRouteFn:         bf.FormRouteFn,
		LiveBool:            bf.LiveBool,
		DebounceStr:         bf.DebounceStr,
	}
}
