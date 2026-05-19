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
}

func NewRadioBlockResolvable[Ctx context.CustomContext]() *RadioBlockResolvable[Ctx] {
	return &RadioBlockResolvable[Ctx]{
		OptionsArr:       tools.Resolvable[Ctx, collections.IOrderedMap[string, string]]{StaticValue: collections.NewOrderedMap[string, string]()},
		OptionAttributes: tools.Resolvable[Ctx, map[string]templ.Attributes]{},
	}
}
