package field

import (
	"errors"
	"net/http"

	"github.com/asosick/iridium/core/attributes"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/logger"
	"github.com/asosick/iridium/core/util"
)

type BaseResolvableFormField[M any, Context context.FieldContext[M]] struct {
	BaseResolvableField[M, Context]
	FormRouteFn func(r *http.Request) (string, error)
	LiveBool    util.Resolvable[context.FieldContext[M], bool]
	DebounceStr util.Resolvable[context.FieldContext[M], string]
}

func NewBaseResolvableFormField[M any, Context context.FieldContext[M]](name string) *BaseResolvableFormField[M, Context] {
	return &BaseResolvableFormField[M, Context]{
		BaseResolvableField: *NewBaseResolvableField[M, Context](name),
		FormRouteFn: func(r *http.Request) (string, error) {
			return "", errors.New("form route callback not implemented")
		},
	}
}

func (bf *BaseResolvableFormField[M, Context]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	bf.FormRouteFn = fn
}

func (bf *BaseResolvableFormField[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) BaseConcreteFormField {
	bcff := BaseConcreteFormField{
		BaseConcreteField: bf.BaseResolvableField.Resolve(context, withValidation),
		CLive:             bf.LiveBool.Get(context),
		CDebounce:         bf.DebounceStr.Get(context),
	}
	bcff.AttributesMap = bf.generateAttributes(context)
	return bcff
}

func (bf *BaseResolvableFormField[M, Context]) Validate(context *context.FieldContext[M]) (bool, []string, string) {
	value := bf.GetCurrentValueFromContext(context)

	var passed = true
	var validationMessage string
	for _, validationFunc := range bf.ValidationRulesFn {
		ok, errorMessage := validationFunc(context, value)
		if ok != true {
			passed = false
			validationMessage = errorMessage
			break
		}
	}
	return passed, value, validationMessage
}

func (bf *BaseResolvableFormField[M, Context]) generateAttributes(context *context.FieldContext[M]) map[string]any {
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

func (bf *BaseResolvableFormField[M, Context]) Copy() BaseResolvableFormField[M, Context] {
	return BaseResolvableFormField[M, Context]{
		BaseResolvableField: bf.BaseResolvableField.Copy(),
		FormRouteFn:         bf.FormRouteFn,
		LiveBool:            bf.LiveBool,
		DebounceStr:         bf.DebounceStr,
	}
}

// func (bf *BaseResolvableField[M, Context]) GetAttributes(context *context.FieldContext[M]) map[string]any {
//	resolvedAttributes := bf.AttributesMap.Get(context)
//	return util.MergeMaps(resolvedAttributes, bf.fixedAttributes)
// }
//
// func (bf *BaseResolvableField[M, Context]) SetFixedAttributes(attributes templ.AttributesMap) *BaseResolvableField[M, Context] {
//	bf.fixedAttributes = util.MergeMaps(bf.fixedAttributes, attributes)
//	return bf
// }
