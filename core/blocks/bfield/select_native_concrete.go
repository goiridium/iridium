package bfield

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/internal/registry"
)

type ISelectNativeBlock interface {
	IFieldBlock
	GetOptions() collections.IOrderedMap[string, string]
	GetDisabledOptionKeys() []string
	IsOptionDisabled(key string) bool
	HasOption(key string) bool
	ShowsEmptyOption(value string, required bool) bool
	GetPlaceholder() string
	BlockComponent(block ISelectNativeBlock) templ.Component
}

type SelectNativeBlock struct {
	OptionsArr            collections.IOrderedMap[string, string]
	DisabledOptionKeysArr []string
	// PlaceholderStr labels the empty option.
	PlaceholderStr string
}

func NewSelectNativeBlock() *SelectNativeBlock {
	return &SelectNativeBlock{
		OptionsArr: collections.NewOrderedMap[string, string](),
	}
}

func (snb *SelectNativeBlock) GetOptions() collections.IOrderedMap[string, string] {
	return snb.OptionsArr
}

func (snb *SelectNativeBlock) GetDisabledOptionKeys() []string {
	return snb.DisabledOptionKeysArr
}

func (snb *SelectNativeBlock) IsOptionDisabled(key string) bool {
	for _, disabledKey := range snb.DisabledOptionKeysArr {
		if key == disabledKey {
			return true
		}
	}
	return false
}

// HasOption reports whether key is one of the select's options.
func (snb *SelectNativeBlock) HasOption(key string) bool {
	if snb.OptionsArr == nil {
		return false
	}
	_, ok := snb.OptionsArr.Get(key)
	return ok
}

// ShowsEmptyOption reports whether the select starts with an empty option:
// when it is optional, so it can be cleared, and when value is not one of its
// options, so the browser shows (and submits) nothing rather than falling
// back to the first option.
func (snb *SelectNativeBlock) ShowsEmptyOption(value string, required bool) bool {
	if snb.HasOption("") {
		return false
	}
	return !required || !snb.HasOption(value)
}

func (snb *SelectNativeBlock) GetPlaceholder() string {
	return snb.PlaceholderStr
}

func (snb *SelectNativeBlock) BlockComponent(block ISelectNativeBlock) templ.Component {
	return registry.MustResolveTypedView(views.SelectNativeBlock, block)
}
