package table

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type TableFooterConcrete struct {
	LeftText  string // Generally just the count of records
	Paginator PaginationConcrete
}

func (tf *TableFooterConcrete) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableFooter, tf)
}
