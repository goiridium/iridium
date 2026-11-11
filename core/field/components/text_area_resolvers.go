package components

import (
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/attributes"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/core/types"
)

func registerTextArea[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*TextAreaResolvable[T, Val]](func() {
		registerTextAreaResolver[T, Val]()
	})
}

func registerTextAreaResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*TextAreaResolvable[T, Val], *TextAreaConcrete, *ctxForm.Field[T]](
		resolvers.TextAreaResolver,
		func(ctx *ctxForm.Field[T], i *TextAreaResolvable[T, Val]) (*TextAreaConcrete, error) {
			return resolveTextArea(ctx, i.BaseFormFieldResolvable.Resolve(ctx), i.TextAreaBlockResolvable, i.UserDefinedRules.GetRules())
		},
	)
}

func resolveTextArea[C fieldContext](ctx C, base *field.BaseFormFieldConcrete, block *bfield.TextAreaBlockResolvable[C], rules []rules.IRule) (*TextAreaConcrete, error) {
	textAreaConcrete := &TextAreaConcrete{
		BaseFormFieldConcrete: base,
		TextAreaBlock: &bfield.TextAreaBlock{
			PlaceholderStr:    block.PlaceholderStr.Get(ctx),
			ResizableBool:     block.ResizableBool.Get(ctx),
			MaxLengthInt:      block.MaxLengthInt.Get(ctx),
			MinLengthInt:      block.MinLengthInt.Get(ctx),
			SpellCheckBool:    block.SpellCheckBool.Get(ctx),
			SpellCheckSetBool: block.SpellCheckBool.IsSet(),
			RowsInt:           block.RowsInt.Get(ctx),
		},
	}
	textAreaConcrete.Validate(ctx, textAreaConcrete.ValueArr, rules, textAreaConcrete.GenerateImplicitRules())

	if !textAreaConcrete.DisabledBool && !textAreaConcrete.ReadOnlyBool {
		var err error
		textAreaConcrete.AttributesMap, err = attributes.GenerateLiveFieldAttributes(textAreaConcrete.BaseFormFieldConcrete, ctx)
		if err != nil {
			return nil, err
		}
	}
	return textAreaConcrete, nil
}
