package filter

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"gorm.io/gorm"
)

type TextFilterConcrete[T core.Model] struct {
	UniversalFilter[T]
	LabelStr         string
	TextStr          string
	TypeStr          string
	ModeStr          string
	NumericStepInt   int
	AutoCompleteBool bool
	DescriptionStr   string
	InlineBool       bool
	DisabledBool     bool
	PrefixIconObj    *icon.Icon
	PostfixIconObj   *icon.Icon
	AttributesMap    templ.Attributes
}

func NewTextFilterConcrete[T core.Model](name string) *TextFilterConcrete[T] {
	return &TextFilterConcrete[T]{
		UniversalFilter: *NewUniversalFilter[T](name),
		TypeStr:         "text",
	}
}

// Local
func (tfc *TextFilterConcrete[T]) Type(typeStr string) *TextFilterConcrete[T] {
	tfc.TypeStr = typeStr
	return tfc
}

func (tfc *TextFilterConcrete[T]) Mode(modeStr string) *TextFilterConcrete[T] {
	tfc.ModeStr = modeStr
	return tfc
}

func (tfc *TextFilterConcrete[T]) Label(labelStr string) *TextFilterConcrete[T] {
	tfc.LabelStr = labelStr
	return tfc
}

func (tfc *TextFilterConcrete[T]) Description(descriptionStr string) *TextFilterConcrete[T] {
	tfc.DescriptionStr = descriptionStr
	return tfc
}

func (tfc *TextFilterConcrete[T]) Inline() *TextFilterConcrete[T] {
	tfc.InlineBool = true
	return tfc
}

func (tfc *TextFilterConcrete[T]) SingleValue(value string) *TextFilterConcrete[T] {
	tfc.TextStr = value
	return tfc
}

func (tfc *TextFilterConcrete[T]) NumericStep(step int) *TextFilterConcrete[T] {
	tfc.NumericStepInt = step
	return tfc
}

func (tfc *TextFilterConcrete[T]) AutoComplete() *TextFilterConcrete[T] {
	tfc.AutoCompleteBool = true
	return tfc
}

func (tfc *TextFilterConcrete[T]) Disabled() *TextFilterConcrete[T] {
	tfc.DisabledBool = true
	return tfc
}

func (tfc *TextFilterConcrete[T]) PrefixIcon(ic *icon.Icon) *TextFilterConcrete[T] {
	tfc.PrefixIconObj = ic
	return tfc
}

func (tfc *TextFilterConcrete[T]) PostfixIcon(ic *icon.Icon) *TextFilterConcrete[T] {
	tfc.PostfixIconObj = ic
	return tfc
}

// Inherited

func (tfc *TextFilterConcrete[T]) Pinned() *TextFilterConcrete[T] {
	tfc.PinnedBool = true
	return tfc
}

func (tfc *TextFilterConcrete[T]) AboveTable() *TextFilterConcrete[T] {
	tfc.AboveTableBool = true
	return tfc
}

func (tfc *TextFilterConcrete[T]) GormQuery(fn func(query *gorm.DB, ctx context.FilterQueryContext)) *TextFilterConcrete[T] {
	tfc.GormQueryFn = fn
	return tfc
}

// View Interfaces

func (tfc *TextFilterConcrete[T]) GetPrefixIcon() *icon.Icon {
	return tfc.PrefixIconObj
}

func (tfc *TextFilterConcrete[T]) GetPostfixIcon() *icon.Icon {
	return tfc.PostfixIconObj
}

func (tfc *TextFilterConcrete[T]) GetType() string {
	return tfc.TypeStr
}

func (tfc *TextFilterConcrete[T]) GetMode() string {
	return tfc.ModeStr
}

func (tfc *TextFilterConcrete[T]) GetName() string {
	return tfc.Key
}

func (tfc *TextFilterConcrete[T]) GetLabel() string {
	return tfc.LabelStr
}

func (tfc *TextFilterConcrete[T]) GetSingleValue() string {
	return ""
}

func (tfc *TextFilterConcrete[T]) GetDescription() string {
	return tfc.DescriptionStr
}

func (tfc *TextFilterConcrete[T]) GetInline() bool {
	return tfc.InlineBool
}

func (tfc *TextFilterConcrete[T]) GetNumericStep() int {
	return tfc.NumericStepInt
}

func (tfc *TextFilterConcrete[T]) IsAutoCompleted() bool {
	return tfc.AutoCompleteBool
}

func (tfc *TextFilterConcrete[T]) IsDisabled() bool {
	return tfc.DisabledBool
}

func (tfc *TextFilterConcrete[T]) GetAttributes() templ.Attributes {
	return tfc.AttributesMap
}

func (tfc *TextFilterConcrete[T]) Component() templ.Component {
	tfc.AttributesMap = map[string]any{
		"@input.debounce": "setFilter('" + tfc.Key + "', $event.target.value)",
	}
	return bootstrap.MustResolveTypedView(views.TableInputFilter, tfc)
}
