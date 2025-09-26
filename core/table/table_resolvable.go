package table

import (
	"strings"

	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/core/util"
)

/* Fix current issue with resolvables. Work on route intents for all resolvables. See comment bellow:

I was thinking a little more about route registration.
Right now i have forms for example, that have sub fields like inputs. An input could have an action in the icon. So u can click that and a user should be able to customize the action that gets performed, whether that is client side, or server side with a dedicated route i need to register. What i don't love is having my resolvable structs also dealing with route registration.

The thing is, say i have an input, on a form, on a table. Then its custom action route sould be page/form/field/action for example. So it needs to know the chain to register an appropriate route (if thought about uuid routes, but i prefer clarity). I was thinking maybe if a certain struct like a form can have fields that can have actions, those fields can register a network callback with the parent form. The parent form can register a network call back with the parent page. At the top level it can decend this chain and register all the routes together with the appropriate slugs. I dunno ive been debating this.

We've got a nice setup with the resolver.go to handle resolve->concrete->view, but the entry to that chain is the actual route (not always as some resolvables dont have deciated routes like most form fields), but forms do have entry points with dedocated routes. Ideas?

ou’re thinking in the right direction: push route registration up the hierarchy so “leaf” components don’t know about URLs. Let parents collect “route intents” from children, compose the final path, and register everything in one place. That keeps resolvables declarative and your routing deterministic.
A pragmatic pattern that fits your setup
- Core idea
    - Leaf resolvables (e.g., Input on a Form) expose capabilities: “I can handle an action named X via a server handler.”
    - They don’t register routes or know URLs.
    - Parents (Form, Page, Panel) “collect” these capabilities, compute the final route path according to a naming convention, and register them with the mux.

- Route spec, not handler
    - Define a small, serializable spec for routes. Example:
        - RouteSpec: Method, Name, PathParts []string, HandlerFactory func(w, r) http.HandlerFunc (or a ResolverRef)

    - PathParts are semantic segments that parents can prepend/append to.
    - Handlers can be produced via your registry by context+resolver names, instead of being closures defined at the leaf.

- Hierarchical collection and composition
    - Field-level: Input exposes something like:
        - GetRouteIntents(ctx) []RouteIntent where intent includes “action:suffix” and optionally a registry resolver key

    - Form-level: Walk the field tree, gather child RouteIntents, add field’s FullPath, and return FormRouteIntent with PathParts: [panel, page, form, fieldFullPath, actionSlug]
    - Page-level: Gather form/table/widget intents; add page slug. Return PageRouteIntent.
    - Panel-level (top): Finalizes [panelSlug, nested parts...] into concrete routes and registers them.

- Deterministic path convention
    - Define one convention and stick to it:
        - /:panel/:page/:form/:fieldPath/:action
        - fieldPath is your existing “FullPath” (use + or / consistently; if your internal path uses +, map to / for URLs).

    - Prefer clarity over UUIDs. It’s debuggable and bookmarkable.

- Late binding via registry
    - Let a RouteIntent carry a ResolverRef like:
        - ResolverRef: ResolverName, ContextType, ResolvableRef (pointer or function to get it)

    - At mux time, your handler simply:
        - Builds the context via registered factory
        - Calls MustResolveConcreteWithRequest for the target resolvable/context
        - Executes whatever it needs (e.g., action handler, render fragment, mutate state)

    - This keeps handlers uniform and entirely registry-driven.

- Example shapes (sketch)
    - Leaf (Input) declares:
        - FieldAction(name string, onClick func(ctx *FieldContext[T]) error)
        - Under the hood, store ActionSlug and a resolvable for a handler; expose GetRouteIntents() that returns:
            - { Method: POST, Name: "click", Parts: ["field-action"], ResolverRef: { name: resolvers.InputAction, ctx: *FieldContext[T], resolvable: input } }

    - Form aggregates:
        - For each child action, build PathParts: [panel, page, formSlug, child.FullPath, actionSlug]

    - Page/Panel register:
        - mux.Handle(method, path, BuildHandler(intent)) // BuildHandler uses registry to resolve and execute.

- Client-side vs server-side
    - If action is client-side, it won’t create a RouteIntent. It can still have a slug for consistency, but no server registration.
    - For HTMX/Live actions, keep an “HX” variant or share the same endpoint with headers indicating live updates. The intent can carry a “kind” (live, full, ajax) so the handler routes logic accordingly.

- Collision detection and idempotency
    - While composing, track a set of registered paths; if a collision is detected, log a clear error (show the two producers).
    - Make registration idempotent; if called twice for the same type/page, skip duplicates.

- Overrides and customization
    - Allow field/form/page to override the default slug for their segment (e.g., .RoutePrefix("/custom")).
    - Let advanced users inject a custom PathComposer to alter the convention.
    - Permit replacing a RouteIntent’s handler through registry by registering a different resolver for that context/type/name.

- Security and middleware
    - Attach route metadata (auth required, csrf required, roles) to the RouteIntent.
    - The top-level registrar wraps handlers with appropriate middleware (auth, CSRF, panel context).

- Where does this live?
    - Don’t put routing in resolvables. Add small interfaces:
        - RouteProvider: CollectRoutes() []RouteIntent
        - RouteProvider on Form walks its schema tree (it already has FullPath and keys), collects all field-level intents.
        - Page implements RouteProvider that aggregates from Form and other components.
        - Panel has a RegisterRoutes(panel Panel, mux) that walks its resources/pages and registers everything.

- Keep the registry the entry point for execution
    - Your resolvers/contexts already model the runtime behavior neatly.
    - Use route handlers only as thin adapters: build context via factory ➜ resolve via registry ➜ call method on concrete or call an action func from the resolvable/concrete.

- Useful types to introduce
    - RouteIntent
        - Method string
        - Parts []string
        - Name string
        - Middlewares []Middleware
        - ResolverRef { ResolverName string, ContextType any, Resolvable any }

    - PathComposer
        - Compose(panel, page, form, fieldPath, actionSlug) string
        - Default implementation uses deterministic segments; users can inject their own.

- Forms are a natural root
    - Form has canonical entry routes already (submit, live, action). Extend its CollectRoutes() to include:
        - Built-in: /form, /form/live, /form/action
        - Field actions: /form/:fieldPath/:actionSlug

    - This aligns perfectly with your existing FormLifecycleManager and Tree traversal.

- Tables and pages
    - Tables already have /table, /table/data, /table/row. You can attach per-column or per-row actions similarly:
        - /table/:rowId/:columnSlug/:actionSlug

    - Pages (panel pages) act as aggregators and namespace roots.

Why this is a good fit for your framework
- Keeps resolvables pure and declarative: they express “I have this action,” not “I bind this URL.”
- Deterministic paths: easy to inspect and document, consistent with Filament-like expectations.
- Fully leverages your registry: the handler is a thin shell that delegates to the same resolution pipeline as rendering.
- Extensible: users can override slugs, inject middleware, or swap resolvers without touching leaf components.

If you want a minimal starting point
- Add a RouteProvider interface and RouteIntent struct.
- Implement CollectRoutes() on:
    - Input/field: returns zero or more intents (for icon actions, live hooks if needed).
    - Form: walks the tree, returns built-ins plus aggregated child intents with composed paths.
    - Page: aggregates its form/table/widget route intents and adds page/panel segments.

- Panel.RegisterRoutes(mux): walk resources/pages, collect all intents, compose final paths, detect collisions, register.

This will give you clarity, keep routes in one place, and re-use your existing resolver/context machinery as the “execution engine” for route handlers.


*/

type TableResolvable[M any] struct {
	Slug               string
	ColumnsMap         *collections.OrderedMap[string, IColumnResolvable[M]]
	BulkActionsArr     []action.IResolvableAction
	ActionsArr         []action.IResolvableAction
	Sort               []Sort
	FiltersMap         *collections.OrderedMap[string, filter.IFilters]
	PaginationOptions  PaginationOptions
	PaginateBool       bool
	InfiniteScrollBool util.Resolvable[*context.ColumnContext, bool]
	ModelDriver        driver.IDriver[M]
}

func NewTable[M any](slug string) *TableResolvable[M] {
	if !strings.HasPrefix(slug, "/") {
		slug = "/" + slug
	}
	return &TableResolvable[M]{
		Slug:           slug,
		ColumnsMap:     collections.NewOrderedMap[string, IColumnResolvable[M]](),
		BulkActionsArr: make([]action.IResolvableAction, 0),
		ActionsArr:     make([]action.IResolvableAction, 0),
		FiltersMap:     collections.NewOrderedMap[string, filter.IFilters](),
		Sort:           make([]Sort, 0),
	}
}

// Setters

func (rt *TableResolvable[T]) Driver(driver driver.IDriver[T]) *TableResolvable[T] {
	rt.ModelDriver = driver
	return rt
}

func (rt *TableResolvable[M]) Columns(columns ...IColumnResolvable[M]) *TableResolvable[M] {
	for _, c := range columns {
		rt.ColumnsMap.Set(c.GetKey(), c)
	}
	return rt
}

func (rt *TableResolvable[M]) BulkActions(actions ...action.IResolvableAction) *TableResolvable[M] {
	rt.BulkActionsArr = actions
	return rt
}

func (rt *TableResolvable[M]) Actions(actions ...action.IResolvableAction) *TableResolvable[M] {
	for _, a := range actions {
		a.ISetSlug(rt.Slug + "/action/" + a.GetName())
	}
	rt.ActionsArr = actions
	return rt
}

func (rt *TableResolvable[M]) InfiniteScroll() *TableResolvable[M] {
	util.SetFieldValue(&rt.InfiniteScrollBool, true)
	return rt
}

func (rt *TableResolvable[M]) Filters(filters ...filter.IFilters) *TableResolvable[M] {
	for _, f := range filters {
		rt.FiltersMap.Set(f.GetField().GetName(), f)
	}
	return rt
}

// Getters

func (rt *TableResolvable[M]) GetColumnList(ctx context.ColumnContext) []string {
	var columnList = make([]string, 0)
	for _, key := range rt.ColumnsMap.Keys() {
		columnList = append(columnList, key)
	}
	return columnList
}

func (rt *TableResolvable[M]) GetColumns() *collections.OrderedMap[string, IColumnResolvable[M]] {
	return rt.ColumnsMap
}

func (rt *TableResolvable[T]) GetBulkActions() []action.IResolvableAction {
	return rt.BulkActionsArr
}

func (rt *TableResolvable[T]) GetFilterList() []filter.IFilters {
	return rt.FiltersMap.Values()
}

func (rt *TableResolvable[T]) GetDriver() driver.IDriver[T] {
	return rt.ModelDriver
}

// Resolvers

func (rt *TableResolvable[M]) Resolve(context *context.ColumnContext) *TableConcrete {
	return &TableConcrete{
		Slug:               rt.Slug,
		ColumnsMap:         rt.resolveColumns(context),
		BulkActionsArr:     rt.resolveBulkActions(context).Values(),
		ActionsArr:         rt.resolveActions(context).Values(),
		SortArr:            rt.Sort,
		FiltersMap:         rt.FiltersMap,
		PaginationOptions:  rt.PaginationOptions,
		PaginateBool:       rt.PaginateBool,
		InfiniteScrollBool: rt.InfiniteScrollBool.Get(context),
	}
}

func (rt *TableResolvable[M]) resolveColumns(c *context.ColumnContext) *collections.OrderedMap[string, column.IColumn] {
	var columns = collections.NewOrderedMap[string, column.IColumn]()
	for _, pair := range rt.ColumnsMap.Items() {
		if pair.Value.IsHidden(c) {
			continue
		}
		columns.Set(pair.Key, pair.Value.Resolve(c))
	}
	return columns
}

func (rt *TableResolvable[M]) resolveBulkActions(c *context.ColumnContext) *collections.OrderedMap[string, action.IActionConcrete] {
	var actions = collections.NewOrderedMap[string, action.IActionConcrete]()
	for _, a := range rt.BulkActionsArr {
		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
	}
	return actions
}

func (rt *TableResolvable[M]) resolveActions(c *context.ColumnContext) *collections.OrderedMap[string, action.IActionConcrete] {
	var actions = collections.NewOrderedMap[string, action.IActionConcrete]()
	for _, a := range rt.ActionsArr {
		actions.Set(a.GetName(), a.Resolve(c.Writer, c.Request))
	}
	return actions
}

func (rt *TableResolvable[T]) ResolveColumns(ctx *context.ColumnContext) *collections.OrderedMap[string, column.IColumn] {
	var columns = collections.NewOrderedMap[string, column.IColumn]()
	for _, pair := range rt.ColumnsMap.Items() {
		columns.Set(pair.Key, pair.Value.Resolve(ctx))
	}
	return columns
}
