package actions

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/attributes"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/network/request"
)

type AttributeStrategy[RoutingContext context.CustomContext, ButtonContext context.CustomContext, T core.Model] = func(slug string, panel string, actionConcrete *ActionConcrete, ar *ActionResolvable[RoutingContext, ButtonContext, T]) map[string]any

func RegisterActionResolvers[T core.Model]() {
	// General
	registerGeneralAction()

	// Menu
	registerPanelMenuAction[T]()

	// Pages
	registerPageHeaderAction[T]()
	registerPageHeaderRecordAction[T]()

	// Tables
	registerTableRowAction[T]()
	registerTableBulkAction[T]()
	registerTableHeaderAction[T]()
}

func registerGeneralAction() {
	bootstrap.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*context.Action, *context.Action, any], *context.Action](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*context.Action, *context.Action, any]) (*context.Action, error) {
			return &context.Action{
				Context: context.NewContext(r, w),
			}, nil
		},
	)
	registerConcreteResolver[*context.Action, *context.Action, any](nil)
}

func registerPanelMenuAction[T core.Model]() {
	bootstrap.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*context.PanelMenu, *context.PanelMenu, any], *context.PanelMenu](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*context.PanelMenu, *context.PanelMenu, any]) (*context.PanelMenu, error) {
			return &context.PanelMenu{
				Context: context.NewContext(r, w),
			}, nil
		},
	)
	registerConcreteResolver[*context.PanelMenu, *context.PanelMenu, any](nil)
}

func registerPageHeaderAction[T core.Model]() {
	bootstrap.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*context.PanelPage, *context.PanelPage, T], *context.PanelPage](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*context.PanelPage, *context.PanelPage, T]) (*context.PanelPage, error) {
			return &context.PanelPage{
				Context: context.NewContext(r, w),
			}, nil
		},
	)
	registerConcreteResolver[*context.PanelPage, *context.PanelPage, T](nil)
}

func registerPageHeaderRecordAction[T core.Model]() {
	bootstrap.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*context.PanelPageRecordContext[T], *context.PanelPageRecordContext[T], T], *context.PanelPageRecordContext[T]](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*context.PanelPageRecordContext[T], *context.PanelPageRecordContext[T], T]) (*context.PanelPageRecordContext[T], error) {
			if v.ModelDriver == nil {
				logger.Assert("Driver not set for Row Action")
				return nil, nil
			}
			model, _, err := driver.GetModelFromRequest[T](r, v.ModelDriver)
			if err != nil {
				logger.Assert("Could not bind model from request for Header Record Action")
				return nil, err
			}
			return &context.PanelPageRecordContext[T]{
				PanelPage: &context.PanelPage{Context: context.NewContext(r, w)},
				Model:     model,
			}, nil
		},
	)
	registerConcreteResolver[*context.PanelPageRecordContext[T], *context.PanelPageRecordContext[T], T](nil)
}

func registerTableHeaderAction[T core.Model]() {
	bootstrap.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*ctxTable.Table[T], *ctxTable.Table[T], T], *ctxTable.Table[T]](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*ctxTable.Table[T], *ctxTable.Table[T], T]) (*ctxTable.Table[T], error) {
			tableRequest := request.NewTableRequest(r)
			return &ctxTable.Table[T]{
				Context:      context.NewContext(r, w),
				TableRequest: tableRequest,
			}, nil
		},
	)
	registerConcreteResolver[*ctxTable.Table[T], *ctxTable.Table[T], T](nil)
}

func registerTableRowAction[T core.Model]() {
	bootstrap.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*ctxTable.TableRowAction[T], *ctxTable.TableRowAction[T], T], *ctxTable.TableRowAction[T]](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*ctxTable.TableRowAction[T], *ctxTable.TableRowAction[T], T]) (*ctxTable.TableRowAction[T], error) {
			if v.ModelDriver == nil {
				logger.Assert("Driver not set for Row Action")
				return nil, nil
			}
			model, _, err := driver.GetModelFromRequest[T](r, v.ModelDriver)
			if err != nil {
				logger.Assert("Could not bind model from request for Row Action")
				return nil, err
			}
			return &ctxTable.TableRowAction[T]{
				Context: context.NewContext(r, w),
				Model:   model,
			}, nil
		},
	)
	registerConcreteResolver[*ctxTable.TableRowAction[T], *ctxTable.TableRowAction[T], T](nil)
}

func registerTableBulkAction[T core.Model]() {
	bootstrap.RegisterActionContextFactoryAllRoutes[*ActionResolvable[*ctxTable.TableBulkAction[T], *ctxTable.Table[T], T], *ctxTable.TableBulkAction[T]](
		func(w http.ResponseWriter, r *http.Request, v *ActionResolvable[*ctxTable.TableBulkAction[T], *ctxTable.Table[T], T]) (*ctxTable.TableBulkAction[T], error) {
			if v.ModelDriver == nil {
				logger.Assert("Driver not set for Row Action")
				return nil, nil
			}
			err := r.ParseForm()
			if err != nil {
				return nil, err
			}
			ids := r.Form["ids"]
			//model, err := driver.GetModelFromRequest[T](r, v.Driver)
			var models = make([]T, 0)
			for _, id := range ids {
				logger.Debug("ID: " + id)
				model, err := v.ModelDriver.FindByID(id)
				if err != nil {
					logger.Assert("Could not bind model from request for Row Action")
					return nil, err
				}
				models = append(models, *model)
			}

			return &ctxTable.TableBulkAction[T]{
				Context: context.NewContext(r, w),
				Models:  models,
			}, nil
		},
	)
	registerConcreteResolver[*ctxTable.TableBulkAction[T], *ctxTable.Table[T], T](
		func(slug string, panel string, actionConcrete *ActionConcrete, ar *ActionResolvable[*ctxTable.TableBulkAction[T], *ctxTable.Table[T], T]) map[string]any {
			return attributes.BulkActionAttributes(ar.GetPostPath(""), panel)
		},
	)
}

func registerConcreteResolver[RoutingContext context.CustomSlugContext, ButtonContext context.CustomSlugContext, T core.Model](
	attrStrat AttributeStrategy[RoutingContext, ButtonContext, T],
) {
	blocks.RegisterButtonResolversWithContext[ButtonContext]()

	bootstrap.RegisterContextResolver[*ActionResolvable[RoutingContext, ButtonContext, T], *ActionConcrete, ButtonContext](
		resolvers.BaseActionResolver, func(ctx ButtonContext, ar *ActionResolvable[RoutingContext, ButtonContext, T]) (*ActionConcrete, error) {
			ac := &ActionConcrete{
				ButtonObj:   ar.ButtonObj.ResolveToConcrete(ctx),
				ActionRoute: ar.ActionRoute,
			}
			requiresConfirmation := ac.ButtonObj.RequiresConfirmationBool
			confirmationMessage := ac.ButtonObj.ConfirmationMessageStr
			confirmationTitle := ac.ButtonObj.ConfirmationTitleStr

			resolver := ar.SlugResolver
			slug, err := resolver(ac.SlugStr)(ctx)
			if err != nil {
				return nil, errors.New(fmt.Sprint("Failed to resolve slug: ", err))
			}

			var att map[string]any
			if ar.CallbackFn != nil {
				if attrStrat == nil {
					att = attributes.ActionAttributes(slug, requiresConfirmation,
						confirmationMessage, confirmationTitle, ctx.GetPanelPath(),
					)
				} else {
					att = attrStrat(slug, ctx.GetPanelPath(), ac, ar)
				}
			}

			// Merge with user's attributes
			if ac.ButtonObj.AttributesMap == nil {
				ac.ButtonObj.AttributesMap = make(templ.Attributes)
			}
			for key, value := range att {
				ac.ButtonObj.AttributesMap[key] = value
			}
			return ac, nil
		},
	)
}
