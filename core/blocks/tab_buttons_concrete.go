package blocks

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

type TabButtonsConcrete struct {
	OptionsMap          collections.IOrderedMap[string, string]
	AttributesMap       templ.Attributes
	OptionAttributesMap map[string]templ.Attributes
}

func NewTabButtonsConcrete() *TabButtonsConcrete {
	return &TabButtonsConcrete{}
}

func (tc *TabButtonsConcrete) Options(options []collections.Pair[string, string]) *TabButtonsConcrete {
	tc.OptionsMap = collections.NewOrderedMapFromPairs(options)
	return tc
}

func (tc *TabButtonsConcrete) OptionsUnordered(options map[string]string) *TabButtonsConcrete {
	tc.OptionsMap = collections.NewUnorderedMap(options)
	return tc
}

func (tc *TabButtonsConcrete) Attributes(attributes templ.Attributes) *TabButtonsConcrete {
	tc.AttributesMap = attributes
	return tc
}

func (tc *TabButtonsConcrete) OptionAttributes(attributes map[string]templ.Attributes) *TabButtonsConcrete {
	tc.OptionAttributesMap = attributes
	return tc
}

func (tc *TabButtonsConcrete) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.TabButtons, tc)
}
