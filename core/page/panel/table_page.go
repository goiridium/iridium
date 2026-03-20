package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/table"
	networkTable "github.com/iridiumgo/iridium/network/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type TablePage[T core.Model] struct {
	page.BasePage
	*table.TableResolvable[T]
}

func NewTablePage[T core.Model](name string, slug string, t *table.TableDefinition[T]) *TablePage[T] {
	slug = routes.Slugify(slug)
	resolvableTable := table.NewResolvableTable[T](slug, t)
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
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
	networkTable.RegisterRoutes[T](fp.TableResolvable, mux)
}

func (fp *TablePage[T]) CanAccess(fn func(ctx *context.Context) bool) *TablePage[T] {
	fp.AuthMiddleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				ctx := context.NewContext(r, w)
				if fn(&ctx) {
					next.ServeHTTP(w, r)
				}
				http.Redirect(w, r, "/", http.StatusForbidden)
				return
			},
		)
	})
	return fp
}

func (fp *TablePage[T]) Slug(value string) {
	fp.SlugStr = value
	fp.TableResolvable.Slug(value)
}

func (fp *TablePage[T]) CustomMiddleware(middleware ...func(http.Handler) http.Handler) *TablePage[T] {
	fp.CustomMiddlewareArr = middleware
	return fp
}

func (p *TablePage[T]) SkipPanel() *TablePage[T] {
	p.SkipPanelBool = true
	return p
}
func (p *TablePage[T]) SkipAuth() *TablePage[T] { p.SkipAuthBool = true; return p }
