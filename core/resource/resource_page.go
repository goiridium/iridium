package resource

import (
	"fmt"
	"github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/notification"
	"github.com/asosick/iridium/core/page"
)

// TODO Handle getting the default field columns and inserting them & regenerating a struct based on the type for insertion.
func (r *BaseResource[T]) NewCreatePage() *page.FormPage[T] {
	return r.NewResourcePage("create",
		r.GetSlug()+"/create",
		func(ctx context.FormSubmitContext[T], data map[string]string) {
			converted := make(map[string]interface{})

			for k, v := range data {
				converted[k] = v
			}
			_, err := r.driver.Create(converted)
			if err != nil {
				fmt.Println(err.Error())
			}
			notification.Notify(ctx.Writer, notification.Notification{
				Title:    "User Created",
				Type:     "success",
				Icon:     "AlarmCheck",
				Position: "bottom-right",
			})
			ctx.HXRedirect("/admin/users")
		},
		func(ctx context.FormSubmitContext[T]) map[string]string {
			return map[string]string{}
		},
	)
}

func (r *BaseResource[T]) NewEditPage() *page.FormPage[T] {
	return r.NewResourcePage("Edit",
		r.GetSlug()+"/{id}/edit",
		func(ctx context.FormSubmitContext[T], data map[string]string) {
			fmt.Println(data)
		},
		func(ctx context.FormSubmitContext[T]) map[string]string {
			data, err := r.driver.FindByIDRaw(ctx.Request.PathValue("id"))
			if err != nil {
				return map[string]string{}
			}
			return data
		},
	)
}

func (r *BaseResource[T]) NewViewPage() *page.FormPage[T] {
	return r.NewResourcePage("View",
		r.GetSlug()+"/{id}/view",
		func(ctx context.FormSubmitContext[T], data map[string]string) {
			fmt.Println(data)
		},
		func(ctx context.FormSubmitContext[T]) map[string]string {
			data, err := r.driver.FindByIDRaw(ctx.Request.PathValue("id"))
			fmt.Println(data)
			if err != nil {
				return map[string]string{}
			}
			return data
		},
	)
}
