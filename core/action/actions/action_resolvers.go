package actions

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	appconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/attributes"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/internal/recordlookup"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/count"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/request"
	"github.com/goiridium/iridium/network/routes"
)

type AttributeStrategy[RoutingContext ctxbase.CustomContext, ButtonContext ctxbase.CustomContext, T core.Model] = func(ctx ButtonContext, slug string, panel string, actionConcrete *ActionConcrete, ar *ActionResolvable[RoutingContext, ButtonContext, T]) map[string]any

func RegisterActionResolvers[T core.Model]() {
	// General
	RegisterGeneralAction()

	// Menu
	RegisterPanelMenuAction[T]()

	// Pages
	RegisterPageHeaderAction[T]()
	RegisterPageHeaderRecordAction[T]()

	// Tables
	RegisterTableRowAction[T]()
	RegisterTableBulkAction[T]()
	RegisterTableHeaderAction[T]()
	RegisterTableMenuAction[T]()
}

func RegisterGeneralAction() {
	registerActionResolverOnce[*ActionResolvable[*ctxaction.Action, *ctxaction.Action, any]](func() {
		registerGeneralAction()
	})
}

func registerGeneralAction() {
	registry.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*ctxaction.Action, *ctxaction.Action, any], *ctxaction.Action](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*ctxaction.Action, *ctxaction.Action, any]) (*ctxaction.Action, error) {
			return &ctxaction.Action{
				Context: ctxbase.NewContext(r, w),
			}, nil
		},
	)
	registerConcreteResolver[*ctxaction.Action, *ctxaction.Action, any](nil)
}

// RegisterPanelMenuAction registers the panel menu's actions for T and for
// any, the model panel.NewMenuAction uses. Each is registered once, however
// many models ask for it.
func RegisterPanelMenuAction[T core.Model]() {
	registerActionResolverOnce[*ActionResolvable[*ctxpanel.PanelMenu, *ctxpanel.PanelMenu, any]](registerPanelMenuActionOf[any])
	registerActionResolverOnce[*ActionResolvable[*ctxpanel.PanelMenu, *ctxpanel.PanelMenu, T]](registerPanelMenuActionOf[T])
}

func registerPanelMenuActionOf[T core.Model]() {
	registry.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*ctxpanel.PanelMenu, *ctxpanel.PanelMenu, T], *ctxpanel.PanelMenu](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*ctxpanel.PanelMenu, *ctxpanel.PanelMenu, T]) (*ctxpanel.PanelMenu, error) {
			return &ctxpanel.PanelMenu{
				Context: ctxbase.NewContext(r, w),
			}, nil
		},
	)
	registerConcreteResolver[*ctxpanel.PanelMenu, *ctxpanel.PanelMenu, T](nil)
}

func RegisterPageHeaderAction[T core.Model]() {
	registerActionResolverOnce[*ActionResolvable[*ctxpanel.PanelPage, *ctxpanel.PanelPage, T]](func() {
		registerPageHeaderAction[T]()
	})
}

func registerPageHeaderAction[T core.Model]() {
	registry.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*ctxpanel.PanelPage, *ctxpanel.PanelPage, T], *ctxpanel.PanelPage](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*ctxpanel.PanelPage, *ctxpanel.PanelPage, T]) (*ctxpanel.PanelPage, error) {
			return &ctxpanel.PanelPage{
				Context: ctxbase.NewContext(r, w),
			}, nil
		},
	)
	registerConcreteResolver[*ctxpanel.PanelPage, *ctxpanel.PanelPage, T](nil)
}

func RegisterPageHeaderRecordAction[T core.Model]() {
	registerActionResolverOnce[*ActionResolvable[*ctxpanel.PanelPageRecord[T], *ctxpanel.PanelPageRecord[T], T]](func() {
		registerPageHeaderRecordAction[T]()
	})
}

func registerPageHeaderRecordAction[T core.Model]() {
	registry.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*ctxpanel.PanelPageRecord[T], *ctxpanel.PanelPageRecord[T], T], *ctxpanel.PanelPageRecord[T]](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*ctxpanel.PanelPageRecord[T], *ctxpanel.PanelPageRecord[T], T]) (*ctxpanel.PanelPageRecord[T], error) {
			dCtx := ctxdriver.NewResolveContext(w, r)
			d, err := requiredRecordActionDriver(dCtx, v)
			if err != nil {
				return nil, err
			}
			model, _, err := driver.GetModelFromRequest[T](r, v.RecordParamStr, d)
			if err != nil {
				recordlookup.Log("header record action", err)
				return nil, err
			}
			if model == nil {
				return nil, &driver.RecordLookupError{Param: v.RecordParamStr, Err: errors.New("route value is missing")}
			}
			return &ctxpanel.PanelPageRecord[T]{
				PanelPage:      &ctxpanel.PanelPage{Context: ctxbase.NewContext(r, w)},
				Model:          model,
				RecordParamStr: v.RecordParamStr,
			}, nil
		},
	)
	registerConcreteResolver[*ctxpanel.PanelPageRecord[T], *ctxpanel.PanelPageRecord[T], T](nil)
}

func requiredRecordActionDriver[T core.Model](
	ctx *ctxdriver.Resolve,
	action *ActionResolvable[*ctxpanel.PanelPageRecord[T], *ctxpanel.PanelPageRecord[T], T],
) (driver.IDriver[T], error) {
	d, err := action.ModelDriver.Resolve(ctx)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, errors.New("record action requires a driver: pass one to RecordAction(...), call .Driver(...), or configure .DriverFn(...) to return a driver")
	}
	return d, nil
}

func RegisterTableHeaderAction[T core.Model]() {
	registerActionResolverOnce[*ActionResolvable[*ctxtable.Table[T], *ctxtable.Table[T], T]](func() {
		registerTableHeaderAction[T]()
	})
}

func registerTableHeaderAction[T core.Model]() {
	registry.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*ctxtable.Table[T], *ctxtable.Table[T], T], *ctxtable.Table[T]](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*ctxtable.Table[T], *ctxtable.Table[T], T]) (*ctxtable.Table[T], error) {
			// The button posts the table's current state in its URL (see
			// TableRowActionAttributes), with the table's front-end id.
			return &ctxtable.Table[T]{
				Context:      ctxbase.NewContext(r, w),
				TableRequest: request.NewTableRequest(r),
				TableFEID:    r.URL.Query().Get("feid"),
			}, nil
		},
	)
	registerConcreteResolver[*ctxtable.Table[T], *ctxtable.Table[T], T](func(ctx *ctxtable.Table[T], slug string, panel string, actionConcrete *ActionConcrete, ar *ActionResolvable[*ctxtable.Table[T], *ctxtable.Table[T], T]) map[string]any {
		return attributes.TableRowActionAttributes(slug, actionConcrete.ButtonObj.RequiresConfirmationBool, actionConcrete.ButtonObj.ConfirmationMessageStr, actionConcrete.ButtonObj.ConfirmationTitleStr, panel, ctx.GetRequest().Context())
	})
}

func RegisterTableRowAction[T core.Model]() {
	registerActionResolverOnce[*ActionResolvable[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T]](func() {
		registerTableRowAction[T]()
	})
}

func registerTableRowAction[T core.Model]() {
	registry.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T], *ctxtable.TableRowAction[T]](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T]) (*ctxtable.TableRowAction[T], error) {
			dCtx := ctxdriver.NewResolveContext(w, r)
			d, err := v.ModelDriver.Resolve(dCtx)
			if err != nil {
				return nil, err
			}
			if d == nil {
				logger.Assert("Driver not set for Row Action")
				return nil, errors.New("row action requires a driver")
			}
			model, _, err := driver.GetModelFromRequest[T](r, routes.TableRowParam, d)
			if err == nil && model == nil {
				// A row action runs on a record: a callback never sees a nil
				// Model.
				err = &driver.RecordLookupError{Param: routes.TableRowParam}
			}
			if err != nil {
				recordlookup.Log("row action", err)
				refreshWithoutMissing(w, err)
				return nil, err
			}
			return &ctxtable.TableRowAction[T]{
				Context:      ctxbase.NewContext(r, w),
				Model:        model,
				RowIndex:     request.RowIndex(r),
				TableRequest: request.NewTableRequestForTable(r, ""),
			}, nil
		},
	)
	registerRowActionResolver[T]()
}

// refreshWithoutMissing refreshes the page's tables, without the row or rows
// an action was for, when err says that they no longer exist.
func refreshWithoutMissing(w http.ResponseWriter, err error) {
	if recordlookup.Missing(err) {
		ctxbase.AddTrigger(w.Header(), "refresh-table", nil)
	}
}

func RegisterTableMenuAction[T core.Model]() {
	registerActionResolverOnce[*MenuActionResolvable[*ctxtable.TableRowAction[T], T]](func() {
		registerTableMenuAction[T]()
	})
}

func registerTableMenuAction[T core.Model]() {
	registry.RegisterActionContextFactoryAllRoutes[*MenuActionResolvable[*ctxtable.TableRowAction[T], T], *ctxtable.TableRowAction[T]](
		func(w http.ResponseWriter, r *http.Request, v *MenuActionResolvable[*ctxtable.TableRowAction[T], T]) (*ctxtable.TableRowAction[T], error) {
			dCtx := ctxdriver.NewResolveContext(w, r)
			d, err := v.ModelDriver.Resolve(dCtx)
			if err != nil {
				return nil, err
			}
			if d == nil {
				logger.Assert("Driver not set for Row Action")
				return nil, errors.New("table menu action requires a driver")
			}
			model, _, err := driver.GetModelFromRequest[T](r, routes.TableRowParam, d)
			if err == nil && model == nil {
				// A row action runs on a record: a callback never sees a nil
				// Model.
				err = &driver.RecordLookupError{Param: routes.TableRowParam}
			}
			if err != nil {
				recordlookup.Log("row action", err)
				refreshWithoutMissing(w, err)
				return nil, err
			}
			return &ctxtable.TableRowAction[T]{
				Context:      ctxbase.NewContext(r, w),
				Model:        model,
				RowIndex:     request.RowIndex(r),
				TableRequest: request.NewTableRequestForTable(r, ""),
			}, nil
		},
	)
	registerRowActionResolver[T]()
}

// rowActionResolver is the registration key of registerRowActionResolver.
type rowActionResolver[T core.Model] struct{}

// registerRowActionResolver registers the resolver of a row's buttons, which
// its own actions and its menu's share, once for both.
func registerRowActionResolver[T core.Model]() {
	registerActionResolverOnce[rowActionResolver[T]](func() {
		registerConcreteResolver[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T](func(ctx *ctxtable.TableRowAction[T], slug string, panel string, actionConcrete *ActionConcrete, ar *ActionResolvable[*ctxtable.TableRowAction[T], *ctxtable.TableRowAction[T], T]) map[string]any {
			return attributes.WithRowIndex(attributes.TableRowActionAttributes(slug, actionConcrete.ButtonObj.RequiresConfirmationBool, actionConcrete.ButtonObj.ConfirmationMessageStr, actionConcrete.ButtonObj.ConfirmationTitleStr, panel, ctx.GetRequest().Context()), ctx.RowIndex)
		})
	})
}

func RegisterTableBulkAction[T core.Model]() {
	registerActionResolverOnce[*ActionResolvable[*ctxtable.TableBulkAction[T], *ctxtable.Table[T], T]](func() {
		registerTableBulkAction[T]()
	})
}

func registerTableBulkAction[T core.Model]() {
	registry.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*ctxtable.TableBulkAction[T], *ctxtable.Table[T], T], *ctxtable.TableBulkAction[T]](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*ctxtable.TableBulkAction[T], *ctxtable.Table[T], T]) (*ctxtable.TableBulkAction[T], error) {
			dCtx := ctxdriver.NewResolveContext(w, r)
			d, err := v.ModelDriver.Resolve(dCtx)
			if err != nil {
				return nil, err
			}
			if d == nil {
				logger.Assert("Driver not set for Row Action")
				return nil, errors.New("table bulk action requires a driver")
			}
			err = r.ParseForm()
			if err != nil {
				return nil, err
			}
			ids := uniqueSelectionIDs(r.Form["ids"])
			// Each selected row costs a lookup, and the action's own checks
			// need the rows, so an oversized selection is refused first.
			if limit := appconfig.From(r.Context()).GetBulkActionMaxSelection(); len(ids) > limit {
				return nil, &bulkSelectionTooLargeError{selected: len(ids), limit: limit}
			}
			models := make([]T, 0, len(ids))
			skipped := 0
			if many, ok := driver.FindByIDsOf(d); ok {
				// One query for the whole selection. A driver whose FindByIDs is
				// not its own (embedded, under a FindByID of its own) is asked
				// row by row, so that its FindByID runs.
				found, err := many.FindByIDs(r.Context(), ids)
				if err != nil {
					recordlookup.Log("bulk action", err)
					return nil, &driver.RecordLookupError{Param: "ids", Err: err}
				}
				for _, model := range found {
					models = append(models, *model)
				}
				// A selected row that no longer exists, or left the table's
				// scope, is skipped with a warning.
				skipped = len(ids) - len(found)
			} else {
				for _, id := range ids {
					model, err := d.FindByID(r.Context(), id)
					if (err == nil && model == nil) || errors.Is(err, driver.ErrNotFound) {
						// The row was deleted, or left the table's scope, after it was
						// selected. Act on the rows that still exist and warn the user.
						logger.Debug("bulk action: skipping selected row %q that no longer exists", id)
						skipped++
						continue
					}
					if err != nil {
						recordlookup.Log("bulk action", err)
						return nil, &driver.RecordLookupError{Param: "ids", Err: err}
					}
					models = append(models, *model)
				}
			}
			if skipped > 0 && len(models) == 0 {
				err := &driver.RecordLookupError{Param: "ids", Err: driver.ErrNotFound}
				refreshWithoutMissing(w, err)
				return nil, err
			}

			bulkCtx := &ctxtable.TableBulkAction[T]{
				Context:      ctxbase.NewContext(r, w),
				Models:       models,
				TableRequest: request.NewTableRequestForTable(r, ""),
			}
			if skipped > 0 {
				bulkCtx.Trigger("notify", map[string]any{
					"type":        "warning",
					"message":     i18n.T(r.Context(), "ui.table.bulk_rows_skipped_title"),
					"description": i18n.T(r.Context(), "ui.table.bulk_rows_skipped", count.Arg(r.Context(), int64(skipped))),
				})
			}
			return bulkCtx, nil
		},
	)
	registerConcreteResolver[*ctxtable.TableBulkAction[T], *ctxtable.Table[T], T](
		func(ctx *ctxtable.Table[T], slug string, panel string, actionConcrete *ActionConcrete, ar *ActionResolvable[*ctxtable.TableBulkAction[T], *ctxtable.Table[T], T]) map[string]any {
			return attributes.BulkActionAttributes(
				slug,
				actionConcrete.ButtonObj.RequiresConfirmationBool,
				actionConcrete.ButtonObj.ConfirmationMessageStr,
				actionConcrete.ButtonObj.ConfirmationTitleStr,
				panel,
				ctx.GetRequest().Context(),
			)
		},
	)
}

// emptyBulkSelection reports whether ctx is a bulk action's context without
// any selected record. The table only offers bulk actions for a selection, so
// such a request is forged or raced, and a callback that acts on "the
// selection" (deleting it, say) must not run with nothing selected.
func emptyBulkSelection[RoutingContext ctxbase.CustomContext, T core.Model](ctx RoutingContext) bool {
	bulk, ok := any(ctx).(*ctxtable.TableBulkAction[T])
	return ok && len(bulk.Models) == 0
}

// bulkSelectionTooLargeError refuses a bulk action whose selection is over
// config.BulkActionMaxSelection.
type bulkSelectionTooLargeError struct {
	selected, limit int
}

func (e *bulkSelectionTooLargeError) Error() string {
	return fmt.Sprintf("bulk action selects %d rows, more than BulkActionMaxSelection (%d)", e.selected, e.limit)
}

func (e *bulkSelectionTooLargeError) HTTPStatus() int { return http.StatusBadRequest }

func (e *bulkSelectionTooLargeError) TranslationKey() string {
	return "errors.bulk_selection_too_large"
}

// uniqueSelectionIDs reads the selected row ids. The table sends them as a
// JSON array, so an id may contain a comma; a value that isn't one (an older
// page, or a hand-built request) is read as comma-separated ids, which is how
// htmx joins an array value.
func uniqueSelectionIDs(ids []string) []string {
	unique := make([]string, 0, len(ids))
	seen := make(map[string]struct{}, len(ids))
	add := func(id string) {
		if id == "" {
			return
		}
		if _, exists := seen[id]; exists {
			return
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	for _, rawID := range ids {
		if list, ok := jsonSelectionIDs(rawID); ok {
			for _, id := range list {
				add(id)
			}
			continue
		}
		for _, id := range strings.Split(rawID, ",") {
			add(strings.TrimSpace(id))
		}
	}
	return unique
}

func jsonSelectionIDs(raw string) ([]string, bool) {
	if !strings.HasPrefix(strings.TrimSpace(raw), "[") {
		return nil, false
	}
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil, false
	}
	return list, true
}

func registerConcreteResolver[RoutingContext ctxbase.CustomContext, ButtonContext ctxbase.CustomContext, T core.Model](
	attrStrat AttributeStrategy[RoutingContext, ButtonContext, T],
) {
	blocks.RegisterButtonResolversWithContext[ButtonContext]()

	registry.RegisterContextResolver[*ActionResolvable[RoutingContext, ButtonContext, T], *ActionConcrete, ButtonContext](
		resolvers.BaseActionResolver, func(ctx ButtonContext, ar *ActionResolvable[RoutingContext, ButtonContext, T]) (*ActionConcrete, error) {
			ac := &ActionConcrete{
				ButtonObj:   ar.ButtonObj.ResolveToConcrete(ctx),
				ActionRoute: ar.ActionRoute,
			}
			if !ac.ButtonObj.HiddenBool && ar.refusesButton(ctx) {
				// The button would only answer 403.
				ac.ButtonObj.HiddenBool = true
			}
			requiresConfirmation := ac.ButtonObj.RequiresConfirmationBool
			confirmationMessage := ac.ButtonObj.ConfirmationMessageStr
			confirmationTitle := ac.ButtonObj.ConfirmationTitleStr

			resolver := ar.SlugResolver
			slug, err := resolver(ac.SlugStr)(ctx)
			if err != nil {
				return nil, fmt.Errorf("failed to resolve slug: %w", err)
			}

			var att map[string]any
			url := ar.URLStr.Get(ctx)
			if url == "" && (ar.Registerable != nil || ar.CallbackFn != nil) && linksOnly(ctxbase.RequestContext(ctx)) {
				// The user can't reach the route it calls.
				ac.ButtonObj.HiddenBool = true
			}
			if url != "" {
				// A link action goes to its URL: no callback, no modal form.
				ac.ButtonObj.IsHTMLLinkBool = true
				att = linkAttributes(url, ac.ButtonObj.DisabledBool, ar.NewTabBool.Get(ctx))
			} else if ar.Registerable != nil {
				att = map[string]any{
					"hx-get":    ctx.PanelPath() + slug + "/modal/form",
					"hx-target": "#modal-content",
					"hx-swap":   "innerHTML",
				}
			} else if ar.CallbackFn != nil {
				if attrStrat == nil {
					att = attributes.ActionAttributes(slug, requiresConfirmation,
						confirmationMessage, confirmationTitle, ctx.PanelPath(),
						ctx.GetRequest().Context(),
					)
				} else {
					att = attrStrat(ctx, slug, ctx.PanelPath(), ac, ar)
				}
				att = attributes.WithConfirmationButton(att, ac.ButtonObj.ConfirmationButtonLabelStr)
			}

			ac.ButtonObj.AttributesMap = withAppAttributes(att, ac.ButtonObj.AttributesMap)
			return ac, nil
		},
	)
}

// withAppAttributes merges the attributes that run an action with the app's
// Attributes, which win, as a field's win over its live attributes. An
// attribute the app sets replaces Iridium's also when either is bound through
// Alpine, so a binding such as a table action's :hx-post can't put Iridium's
// value back. The result is a fresh map: the resolvable's AttributesMap is
// shared across concurrent requests.
func withAppAttributes(own map[string]any, app templ.Attributes) templ.Attributes {
	appSets := make(map[string]bool, len(app))
	for key := range app {
		appSets[attributeName(key)] = true
	}
	merged := make(templ.Attributes, len(own)+len(app))
	for key, value := range own {
		if !appSets[attributeName(key)] {
			merged[key] = value
		}
	}
	maps.Copy(merged, app)
	return merged
}

// attributeName is the attribute a key sets: an Alpine binding, :name or
// x-bind:name, sets name.
func attributeName(key string) string {
	if name, ok := strings.CutPrefix(key, "x-bind:"); ok {
		return name
	}
	return strings.TrimPrefix(key, ":")
}

// linkAttributes are a link action's: its address, sanitized (templ.URL
// refuses a javascript: URL), or none when it is disabled, and a new tab
// opened without access to this page.
func linkAttributes(url string, disabled, newTab bool) map[string]any {
	att := map[string]any{}
	if disabled {
		att["aria-disabled"] = "true"
	} else {
		att["href"] = string(templ.URL(url))
	}
	if newTab {
		att["target"] = "_blank"
		att["rel"] = "noopener noreferrer"
	}
	return att
}
