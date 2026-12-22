package fields

import (
	"slices"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/rules"
)

// optionsRule is the rule of a field with options: its value must be one of
// them. The message names those the user can choose, by their labels, or says
// the option is gone when the field at path still holds the value its form
// opened with (or there is nothing to choose). It never repeats a value that
// isn't an option.
func optionsRule(path string, options collections.IOrderedMap[string, string], disabled []string) rules.IRule {
	return &rules.Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			labels := optionLabels(options, disabled, false)
			err := rules.In(options.Keys(), labels...).Validate(ctx, value)
			if err == nil || wordsListOnly(ctx) || len(labels) > 0 && !isUnchanged(ctx, path) {
				return err
			}
			return rules.NewValidationError(rules.Message(ctx, "validation.option_unavailable"))
		},
	}
}

// disabledOptionsRule refuses the disabled options, named by their labels.
func disabledOptionsRule(options collections.IOrderedMap[string, string], disabled []string) rules.IRule {
	return &rules.Rule{
		ValidationCallback: func(ctx ctxrules.ICtxRule, value []string) error {
			return rules.NotIn(disabled, optionLabels(options, disabled, true)...).Validate(ctx, value)
		},
	}
}

// optionLabels returns the labels of the disabled options, or of the others.
// An option without one (an empty first option) is left out.
func optionLabels(options collections.IOrderedMap[string, string], disabled []string, wantDisabled bool) []string {
	var labels []string
	for _, option := range options.Items() {
		if option.Value != "" && slices.Contains(disabled, option.Key) == wantDisabled {
			labels = append(labels, option.Value)
		}
	}
	return labels
}

// isUnchanged reports whether the field at path holds the value its form
// opened with.
func isUnchanged(ctx ctxrules.ICtxRule, path string) bool {
	form, ok := ctx.(interface{ StatePointer() *formstate.State })
	return ok && form.StatePointer().IsUnchanged(path)
}

// wordsListOnly reports whether the field words the options rule's message
// itself but not the one for an option that is gone: its own then says both.
func wordsListOnly(ctx ctxrules.ICtxRule) bool {
	messages, ok := ctx.(ctxrules.IValidationMessages)
	if !ok {
		return false
	}
	_, list := messages.ValidationMessage("validation.in")
	_, gone := messages.ValidationMessage("validation.option_unavailable")
	return list && !gone
}
