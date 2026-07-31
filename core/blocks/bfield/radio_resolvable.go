package bfield

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/tools"
)

type RadioBlockResolvable[Ctx context.CustomContext] struct {
	OptionsArr       tools.Resolvable[Ctx, collections.IOrderedMap[string, string]]
	OptionAttributes tools.Resolvable[Ctx, map[string]templ.Attributes]
	DescriptionsArr  tools.Resolvable[Ctx, map[string]string]
	GroupedBool      tools.Resolvable[Ctx, bool]
	MultipleBool     tools.Resolvable[Ctx, bool]
}

func NewRadioBlockResolvable[Ctx context.CustomContext]() *RadioBlockResolvable[Ctx] {
	return &RadioBlockResolvable[Ctx]{
		OptionsArr:       tools.Resolvable[Ctx, collections.IOrderedMap[string, string]]{StaticValue: collections.NewOrderedMap[string, string]()},
		OptionAttributes: tools.Resolvable[Ctx, map[string]templ.Attributes]{},
	}
}

func (r *RadioBlockResolvable[Ctx]) Clone() *RadioBlockResolvable[Ctx] {
	var options tools.Resolvable[Ctx, collections.IOrderedMap[string, string]]
	var descriptions tools.Resolvable[Ctx, map[string]string]
	if r.OptionsArr.IsStatic {
		options = tools.Resolvable[Ctx, collections.IOrderedMap[string, string]]{StaticValue: r.OptionsArr.StaticValue.DeepCopy(), IsStatic: true}
	} else {
		options = r.OptionsArr
	}
	if r.DescriptionsArr.IsStatic {
		// TODO - write map copy method
		descriptions = tools.Resolvable[Ctx, map[string]string]{StaticValue: r.DescriptionsArr.StaticValue, IsStatic: true}
	} else {
		descriptions = r.DescriptionsArr
	}
	return &RadioBlockResolvable[Ctx]{

		OptionsArr:       options,
		OptionAttributes: r.OptionAttributes,
		DescriptionsArr:  descriptions,
		GroupedBool:      r.GroupedBool,
		MultipleBool:     r.MultipleBool,
	}
}
