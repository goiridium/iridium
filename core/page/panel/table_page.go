package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type TablePage[T core.Model] struct {
	page.BasePage
	*table.TableResolvable[T]
}

func NewTablePage[T core.Model](name string, slug string, t *table.TableDefinition[T]) *TablePage[T] {
	// A table renders through views registered per model type, which
	// core/table can't register itself without an import cycle.
	batch.RegisterUserType[T]()
	slug = routes.Slugify(slug)
	resolvableTable := table.NewTableResolvable[T](slug, t)
	tp := &TablePage[T]{
		BasePage:        page.NewBasePage(name, slug),
		TableResolvable: resolvableTable,
	}
	return tp
}

func (fp *TablePage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return fp.TableResolvable.ResolveRaw(w, r), nil
}

func (fp *TablePage[T]) RegisterRoutes(mux wrapper.IMux) {
	scopedMux := fp.GetPageMux(mux)
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
	fp.TableResolvable.RegisterRoutes(scopedMux)
}

func (fp *TablePage[T]) CanAccess(fn func(ctx *context.Context) bool) *TablePage[T] {
	fp.AuthMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				ctx := context.NewContext(r, w)
				if fn(&ctx) {
					next.ServeHTTP(w, r)
					return
				}
				denyPageAccess(w, r)
				return
			},
		)
	})
	return fp
}

func (fp *TablePage[T]) Slug(value string) {
	fp.BasePage.SetSlug(value)
	fp.TableResolvable.SetSlug(fp.SlugStr)
}

func (fp *TablePage[T]) Middleware(middleware ...func(http.Handler) http.Handler) *TablePage[T] {
	fp.MiddlewareArr = middleware
	return fp
}

func (p *TablePage[T]) SkipPanel() *TablePage[T] {
	p.SkipPanelBool = true
	return p
}
func (p *TablePage[T]) SkipAuth() *TablePage[T] { p.SkipAuthBool = true; return p }
