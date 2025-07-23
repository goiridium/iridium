package resource

import (
	"fmt"
	"iridium/core/context"
	"iridium/core/page"
)

func (r *BaseResource[T]) NewCreatePage() *page.FormPage[T] {
	return r.NewResourcePage("create",
		r.GetSlug()+"/create",
		func(ctx context.FormSubmitContext[T], data map[string]string) {
			fmt.Println(data)
		},
	)
}

func (r *BaseResource[T]) NewEditPage() *page.FormPage[T] {
	return r.NewResourcePage("Edit",
		r.GetSlug()+"/{id}/edit",
		func(ctx context.FormSubmitContext[T], data map[string]string) {
			fmt.Println(data)
		},
	)
}

func (r *BaseResource[T]) NewViewPage() *page.FormPage[T] {
	return r.NewResourcePage("View",
		r.GetSlug()+"/{id}/view",
		func(ctx context.FormSubmitContext[T], data map[string]string) {
			fmt.Println(data)
		},
	)
}
