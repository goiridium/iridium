package field

import (
	"errors"
	"net/http"

	"github.com/asosick/iridium/core/attributes"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
)

type BaseFormFieldResolvable[M any, Context context.FieldContext[M]] struct {
	BaseFieldResolvable[M, Context]
	FormRouteFn func(r *http.Request) (string, error)
	LiveBool    util.Resolvable[context.FieldContext[M], bool]
	DebounceStr util.Resolvable[context.FieldContext[M], string]
}

func NewBaseFormFieldResolvable[M any, Context context.FieldContext[M]](name string) *BaseFormFieldResolvable[M, Context] {
	return &BaseFormFieldResolvable[M, Context]{
		BaseFieldResolvable: *NewBaseFieldResolvable[M, Context](name),
		FormRouteFn: func(r *http.Request) (string, error) {
			return "", errors.New("form route callback not implemented")
		},
	}
}

func (bf *BaseFormFieldResolvable[M, Context]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	bf.FormRouteFn = fn
}

func (bf *BaseFormFieldResolvable[M, Context]) Resolve(context *context.FieldContext[M]) BaseFormFieldConcrete {
	bcff := BaseFormFieldConcrete{
		BaseFieldConcrete: bf.BaseFieldResolvable.Resolve(context),
		CLive:             bf.LiveBool.Get(context),
		CDebounce:         bf.DebounceStr.Get(context),
	}
	bcff.AttributesMap = bf.generateAttributes(context)
	return bcff
}

func (bf *BaseFormFieldResolvable[M, Context]) generateAttributes(context *context.FieldContext[M]) map[string]any {
	var att = map[string]any{}
	if bf.LiveBool.Get(context) == true {
		panel := context.Request.Context().Value("panelPath")
		if panel == nil {
			panel = ""
		}
		panelStr := panel.(string)
		if context.Request == nil {
			logger.Assert("Request is nil")
		}
		if bf.FormRouteFn == nil {
			logger.Assert("FormRouteFn is nil")
		}
		path, err := bf.FormRouteFn(context.Request)
		if err != nil {
			logger.Error("Error generating form route: %s", err.Error())
		}
		url := panelStr + path + "/form/live"

		att = util.MergeMaps(att, attributes.LiveFieldAttributes(url, bf.DebounceStr.Get(context)))
	}
	return att
}

func (bf *BaseFormFieldResolvable[M, Context]) Copy() BaseFormFieldResolvable[M, Context] {
	return BaseFormFieldResolvable[M, Context]{
		BaseFieldResolvable: bf.BaseFieldResolvable.Copy(),
		FormRouteFn:         bf.FormRouteFn,
		LiveBool:            bf.LiveBool,
		DebounceStr:         bf.DebounceStr,
	}
}
