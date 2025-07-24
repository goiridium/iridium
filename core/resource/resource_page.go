package resource

import (
	"fmt"
	"iridium/app/models"
	"iridium/core/context"
	"iridium/core/driver/database"
	"iridium/core/notification"
	"iridium/core/page"
)

// TODO Handle getting the default field columns and inserting them & regenerating a struct based on the type for insertion.
func (r *BaseResource[T]) NewCreatePage() *page.FormPage[T] {
	return r.NewResourcePage("create",
		r.GetSlug()+"/create",
		func(ctx context.FormSubmitContext[T], data map[string]string) {
			user := models.User{
				Name:  data["Name"],
				Email: data["Email"],
			}
			result := database.DB.Create(&user)
			if result.Error != nil {
				fmt.Println(result.Error)
			}
			fmt.Println(result.RowsAffected)
			notification.Notify(ctx.Writer, notification.Notification{
				Title:    "User Created",
				Type:     "success",
				Icon:     "AlarmCheck",
				Position: "bottom-right",
			})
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
			data, err := database.FieldQuery[T]([]string{"Name", "Email"}, ctx.Request.PathValue("id"))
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
			data, err := database.FieldQuery[T]([]string{"Name", "Email"}, ctx.Request.PathValue("id"))
			if err != nil {
				return map[string]string{}
			}
			return data
		},
	)
}
