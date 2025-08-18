package resource

import (
	"errors"
	"fmt"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/enum"
	"github.com/asosick/iridium/core/notification"
	"github.com/asosick/iridium/core/page"
	"net/http"
	"net/url"
)

// TODO Handle getting the default field columns and inserting them & regenerating a struct based on the type for insertion.
func (r *BaseResource[T]) NewCreatePage() *page.FormPage[T] {
	return r.NewResourceFormPage("Create",
		enum.FormOperationCreate,
		r.GetSlug()+"/create",
		func(rq *http.Request) (string, error) {
			return r.GetSlug() + "/create", nil
		},
		func(ctx context.FormSubmitContext[T], data url.Values) {
			converted := make(map[string]interface{})

			for k, v := range data {
				converted[k] = v
			}
			_, err := r.driver.Create(converted)
			if err != nil {
				fmt.Println(err.Error())
			}
			notification.Notify(ctx.Writer, &notification.Notification{
				Title:    "User Created",
				Type:     "success",
				Icon:     "AlarmCheck",
				Position: "bottom-right",
			})
			ctx.HXRedirect("/admin/users")
		},
		func(ctx context.FormSubmitContext[T]) url.Values {
			return url.Values{}
		},
	)
}

func (r *BaseResource[T]) NewEditPage() *page.FormPage[T] {
	return r.NewResourceFormPage("Edit",
		enum.FormOperationEdit,
		r.GetSlug()+"/{id}/edit",
		func(rq *http.Request) (string, error) {
			id := rq.PathValue("id")
			if id == "" {
				return "", errors.New("id not found in query params")
			}
			return r.GetSlug() + "/" + id + "/edit", nil
		},
		func(ctx context.FormSubmitContext[T], data url.Values) {
			fmt.Println(data)
		},
		func(ctx context.FormSubmitContext[T]) url.Values {
			data, err := r.driver.FindByIDRaw(ctx.Request.PathValue("id"))
			if err != nil {
				return url.Values{}
			}
			return data
		},
	)
}

func (r *BaseResource[T]) NewViewPage() *page.FormPage[T] {
	return r.NewResourceFormPage("View",
		enum.FormOperationView,
		r.GetSlug()+"/{id}/view",
		func(rq *http.Request) (string, error) {
			id := rq.PathValue("id")
			if id == "" {
				return "", errors.New("id not found in query params")
			}
			return r.GetSlug() + "/" + id + "/view", nil
		},
		func(ctx context.FormSubmitContext[T], data url.Values) {
			fmt.Println("VIEW ACTION")
			notification.Notify(ctx.Writer, notification.NewNotification("Created "+r.GetName()).SetType(notification.Success))
			ctx.HXRedirect("/admin/users")
		},
		func(ctx context.FormSubmitContext[T]) url.Values {
			fmt.Println(ctx.Request.PathValue("id"))
			data, err := r.driver.FindByIDRaw(ctx.Request.PathValue("id"))
			fmt.Println(data)
			if err != nil {
				return url.Values{}
			}
			return data
		},
	)
}

func (r *BaseResource[T]) NewListPage() *page.TablePage[T] {
	return r.NewResourceListPage("List", r.GetSlug())
}
