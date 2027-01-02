package pages

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
	"github.com/goiridium/iridium/network/wrapper"
)

type TablePage[T core.Model] struct {
	page.BasePage
	*table.TableResolvable[T]
	// viewFn renders the page around its table (View); nil uses the default.
	viewFn func(w http.ResponseWriter, r *http.Request, table templ.Component) (templ.Component, error)
}

// NewStandaloneTablePage builds a table page served without a panel's chrome:
// register it with a panel's StandalonePages or the app's
// RegisterStandalonePages. NewPanelTablePage builds one inside the panel.
func NewStandaloneTablePage[T core.Model](name string, slug string, t *table.TableDefinition[T]) *TablePage[T] {
	batch.RegisterUserType[T]()
	slug = routes.Slugify(slug)
	resolvableTable := table.NewTableResolvable[T](slug, t)
	tp := &TablePage[T]{
		BasePage:        page.NewBasePage(name, slug),
		TableResolvable: resolvableTable,
	}
	return tp
}

// ViewFn overrides how the page renders around its table, as FormPage.ViewFn
// does for a form: fn gets the resolved table to embed. Without it a
// standalone table page renders the table in the base page document, and a
// panel table page in the panel's page.
func (fp *TablePage[T]) ViewFn(fn func(w http.ResponseWriter, r *http.Request, table templ.Component) (templ.Component, error)) *TablePage[T] {
	fp.viewFn = fn
	return fp
}

// content is what the page shows: the View's rendering of the table, or the
// table itself.
func (fp *TablePage[T]) content(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	table := fp.TableResolvable.ResolveRaw(w, r)
	if fp.viewFn != nil {
		return fp.viewFn(w, r, table)
	}
	return table, nil
}

// GetComponent renders a standalone table page: its View, or the table in
// the base page document (as a standalone form page renders), not a bare
// fragment.
func (fp *TablePage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	if fp.viewFn != nil {
		return fp.content(w, r)
	}
	return registry.ResolveTypedView(viewname.BasePage, &page.BasePageInstance{
		Name:       fp.NameStr,
		Slug:       fp.SlugStr,
		ContentObj: fp.TableResolvable.ResolveRaw(w, r),
	})
}

func (fp *TablePage[T]) RegisterRoutes(mux wrapper.IMux) {
	mux = mux.WithMiddleware(page.MarkDialogs)
	scopedMux := fp.GetPageMux(mux)
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
	fp.TableResolvable.RegisterRoutes(scopedMux)
	// A copy, since the page may be registered again (in a second panel).
	fp.TableDefinition.Actionable.DeepCopy().Prefix(fp.SlugStr).Execute(scopedMux)
}

// Authorize guards the page and its routes: a request fn denies is answered
// with the denial, 403 unless it says otherwise (auth.DenyAsNotFound,
// auth.DenyWithStatus), and with its message. fn takes the page context
// every other page's Authorize takes, so one check can guard a table page
// and a form page alike. Each call adds a check.
// A check that returns an error fails the request: it is answered with the
// error, and never let through.
func (fp *TablePage[T]) Authorize(fn func(ctx *ctxpanel.PanelPage) (auth.Response, error)) *TablePage[T] {
	fp.AuthMiddleware(pageAccess(panelPageContext, authorizeCheck(fn)))
	return fp
}

func (fp *TablePage[T]) Slug(value string) {
	fp.BasePage.SetSlug(value)
	fp.TableResolvable.SetSlug(fp.SlugStr)
}

// Middleware adds custom middleware applied to the page. Each call adds to the
// list: a second call runs after the first.
func (fp *TablePage[T]) Middleware(middleware ...func(http.Handler) http.Handler) *TablePage[T] {
	fp.MiddlewareArr = append(fp.MiddlewareArr, middleware...)
	return fp
}

func (p *TablePage[T]) SkipPanel(on ...bool) *TablePage[T] {
	p.SkipPanelBool = len(on) == 0 || on[0]
	return p
}
func (p *TablePage[T]) SkipAuth(on ...bool) *TablePage[T] {
	p.SkipAuthBool = len(on) == 0 || on[0]
	return p
}
