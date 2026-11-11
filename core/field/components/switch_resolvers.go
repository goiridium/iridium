package components

import (
	"strings"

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

func registerSwitch[T core.Model, Val types.Value]() {
	registerComponentResolverOnce[*SwitchResolvable[T, Val]](func() {
		registerSwitchResolver[T, Val]()
	})
}

func registerSwitchResolver[T core.Model, Val types.Value]() {
	bootstrap.RegisterContextResolver[*SwitchResolvable[T, Val], *SwitchConcrete, *ctxForm.Field[T]](
		resolvers.SwitchResolver,
		func(ctx *ctxForm.Field[T], i *SwitchResolvable[T, Val]) (*SwitchConcrete, error) {
			return resolveSwitch(ctx, i.BaseFormFieldResolvable.Resolve(ctx), i.SwitchBlockResolvable, i.UserDefinedRules.GetRules())
		},
	)
}

func resolveSwitch[C fieldContext](ctx C, base *field.BaseFormFieldConcrete, block *bfield.SwitchBlockResolvable[C], rules []rules.IRule) (*SwitchConcrete, error) {
	switchConcrete := &SwitchConcrete{
		BaseFormFieldConcrete: base,
		SwitchBlock: &bfield.SwitchBlock{
			CheckboxBool: block.CheckboxBool.Get(ctx),
		},
	}

	// The switch template emits a hidden "false" input after the
	// checkbox so that unchecked switches always post a value (browsers
	// omit unchecked checkboxes entirely). This produces two values
	// when checked — ["true","false"] — which would trip the implicit
	// Single rule. Normalise to a single canonical value first so both
	// the rule and the decoder see exactly one string.
	switchConcrete.ValueArr = normalizeCheckboxValue(switchConcrete.ValueArr)

	switchConcrete.Validate(ctx, switchConcrete.ValueArr, rules, switchConcrete.GenerateImplicitRules())
	if !switchConcrete.DisabledBool && !switchConcrete.ReadOnlyBool {
		var err error
		switchConcrete.AttributesMap, err = attributes.GenerateLiveToggleFieldAttributes(switchConcrete.BaseFormFieldConcrete, ctx)
		if err != nil {
			return nil, err
		}
	}
	return switchConcrete, nil
}

// normalizeCheckboxValue collapses the raw submission from a checkbox+hidden
// pair into a single canonical string. The hidden input always posts "false";
// the checkbox posts "true" (only when checked) before it. So the raw slice
// is either ["true","false"] (checked) or ["false"] (unchecked). We return
// ["true"] or ["false"] accordingly so downstream validation and decoding
// always see exactly one value.
func normalizeCheckboxValue(vals []string) []string {
	for _, v := range vals {
		switch strings.ToLower(v) {
		case "true", "1", "yes", "on":
			return []string{"true"}
		}
	}
	return []string{"false"}
}
