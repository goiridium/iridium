package filter

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/context"
	"gorm.io/gorm"
)

type TextFilterConcrete[T any] struct {
	UniversalFilter[T]
	TextStr        string
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	PlaceholderStr string
	AttributesMap  templ.Attributes
}

func NewTextFilterConcrete[T any](name string) *TextFilterConcrete[T] {
	return &TextFilterConcrete[T]{
		UniversalFilter: *NewUniversalFilter[T](name),
	}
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

func (tfc *TextFilterConcrete[T]) Component() templ.Component {
	tfc.AttributesMap = map[string]any{}
	return bootstrap.MustResolveTypedView(views.TableInputFilter, tfc)
}
