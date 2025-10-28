package resource

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/enum"
	form2 "github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page/form"
	"github.com/iridiumgo/iridium/core/page/table"
)

func (r *BaseResource[T]) NewCreatePage() *form.FormPage[T] {
	return r.NewResourceFormPage(
		"create",
		enum.FormOperationCreate,
		r.GetSlug()+"/create",
		func(rq *http.Request) (string, error) {
			return r.GetSlug() + "/create", nil
		},
		func(ctx *context.FormSubmitContext[T], data url.Values) error {
			data = form2.ParseFormToGorilla(data)
			tp, err := form2.FormValuesToType[T](data)
			_, err = r.driver.Create(tp)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			notification.Notify(
				ctx.Writer, &notification.Notification{
					TitleStr:    "Created Record",
					TypeStr:     "success",
					IconStr:     "AlarmCheck",
					PositionStr: "bottom-right",
				},
			)
			ctx.HXRedirect(ctx.GetPanelPath() + r.GetSlug())
			return nil
		},
		func(ctx *context.FormSubmitContext[T]) (url.Values, error) {
			return url.Values{}, nil
		},
	)
}

func (r *BaseResource[T]) NewEditPage() *form.FormPage[T] {
	return r.NewResourceFormPage(
		"{id}/edit",
		enum.FormOperationEdit,
		r.GetSlug()+"/{id}/edit",
		func(rq *http.Request) (string, error) {
			id := rq.PathValue("id")
			logger.Debug("ID: %s", id)
			if id == "" {
				return "", errors.New("id not found in query params")
			}
			return r.GetSlug() + "/" + id + "/edit", nil
		},
		func(ctx *context.FormSubmitContext[T], data url.Values) error {
			// Need to include the ID as part of the struct so you can call Save correctly...
			data["ID"] = []string{ctx.Request.PathValue("id")}
			data = form2.ParseFormToGorilla(data)
			tp, err := form2.FormValuesToType[T](data)
			_, err = r.driver.Update(tp)
			if err != nil {
				fmt.Println(err.Error())
				return err
			}
			notification.Notify(
				ctx.Writer, &notification.Notification{
					TitleStr:    "Updated Record",
					TypeStr:     "success",
					IconStr:     "AlarmCheck",
					PositionStr: "bottom-right",
				},
			)
			return nil
		},
		func(ctx *context.FormSubmitContext[T]) (url.Values, error) {
			data := form2.ParseTypeToValues[T](*ctx.Model)
			return data, nil
		},
	)
}

func (r *BaseResource[T]) NewViewPage() *form.FormPage[T] {
	logger.Debug("Creating View Page for resource %s", r.GetName())
	return r.NewResourceFormPage(
		"{id}/view",
		enum.FormOperationView,
		r.GetSlug()+"/{id}/view",
		func(rq *http.Request) (string, error) {
			id := rq.PathValue("id")
			if id == "" {
				return "", errors.New("id not found in query params")
			}
			return r.GetSlug() + "/" + id + "/view", nil
		},
		func(ctx *context.FormSubmitContext[T], data url.Values) error {
			notification.Notify(
				ctx.Writer, notification.NewNotification("Created "+r.GetName()).Type(notification.Success),
			)
			ctx.HXRedirect("/admin/users")
			return nil
		},
		func(ctx *context.FormSubmitContext[T]) (url.Values, error) {
			//data, err := r.driver.FindByIDRaw(ctx.Request.PathValue("id"))
			//if err != nil {
			//	return url.Values{}, err
			//}
			data := form2.ParseTypeToValues[T](*ctx.Model)
			return data, nil
		},
	)
}

func (r *BaseResource[T]) NewListPage() *table.TablePageResolvable[T] {
	return r.NewResourceListPage("List", r.GetSlug())
}
