package field

import (
	"fmt"
	"github.com/asosick/iridium/core/attributes"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/util"
)

type BaseResolvableFormField[M any, Context context.FieldContext[M]] struct {
	BaseResolvableField[M, Context]
	formRoute string
	Live      util.Resolvable[context.FieldContext[M], bool]
	Debounce  util.Resolvable[context.FieldContext[M], string]
}

//func NewBaseResolvableFormField[M any, Context context.FieldContext[M]](name string) *BaseResolvableFormField[M, Context] {
//	return &BaseResolvableFormField[M, Context]{
//		BaseResolvableField: BaseResolvableField[M, Context]{
//			Name: name,
//		},
//	}
//}

func (bf *BaseResolvableFormField[M, Context]) ISetFormRoute(route string) {
	bf.formRoute = route
}

func (bf *BaseResolvableFormField[M, Context]) Resolve(context *context.FieldContext[M], withValidation bool) BaseConcreteFormField {
	bcff := BaseConcreteFormField{
		BaseConcreteField: bf.BaseResolvableField.Resolve(context, withValidation),
		Live:              bf.Live.Get(context),
		Debounce:          bf.Debounce.Get(context),
	}
	bcff.Attributes = bf.generateAttributes(context)
	return bcff
}

func (bf *BaseResolvableFormField[M, Context]) Validate(context *context.FieldContext[M]) (bool, []string, string) {
	value := bf.GetCurrentValueFromContext(context)

	var passed = true
	var validationMessage string
	for _, validationFunc := range bf.ValidationFuncs {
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
	fmt.Println(bf.formRoute)
	fmt.Println("EHEHEHE")
	if bf.Live.Get(context) == true {
		//fmt.Println(context.Request.URL.Path)
		//// todo fix. - kludge
		panel := context.Request.Context().Value("panelPath").(string)
		fmt.Println("Panel path" + panel)
		url := panel + bf.formRoute + "/live"
		fmt.Println("url" + url)

		//if !strings.Contains(url, "form/live") {
		//	url = url + "/form/live"
		//}
		att = util.MergeMaps(att, attributes.LiveFieldAttributes(url, bf.Debounce.Get(context)))
	}
	return att
}

//func (bf *BaseResolvableField[M, Context]) GetAttributes(context *context.FieldContext[M]) map[string]any {
//	resolvedAttributes := bf.Attributes.Get(context)
//	return util.MergeMaps(resolvedAttributes, bf.fixedAttributes)
//}
//
//func (bf *BaseResolvableField[M, Context]) SetFixedAttributes(attributes templ.Attributes) *BaseResolvableField[M, Context] {
//	bf.fixedAttributes = util.MergeMaps(bf.fixedAttributes, attributes)
//	return bf
//}
