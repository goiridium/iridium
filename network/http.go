package network

import (
	"context"
	"github.com/asosick/iridium/core"
	iridiumContext "github.com/asosick/iridium/core/context"
	"github.com/asosick/iridium/core/page"
	"github.com/asosick/iridium/core/resource"
	"github.com/asosick/iridium/network/request"
	"github.com/asosick/iridium/view/components/table"
	"github.com/asosick/iridium/view/layout"
	page2 "github.com/asosick/iridium/view/page"
	"net/http"
)

func GeneralRoutes(a *core.Panel, mux *http.ServeMux) {
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		root := layout.AppRoot(a, page2.Dashboard())
		root.Render(context.Background(), w)
	})
}

func SetupRoutes[T any](resource resource.Resource[T], mux *http.ServeMux) {
	// Register user resource
	// Setup routes for each resource

	// List page
	mux.HandleFunc(resource.GetSlug(), handleList(resource))
	mux.HandleFunc(resource.GetSlug()+"/table", handleTableData(resource))
	mux.HandleFunc(resource.GetSlug()+"/table/row", handleTableRows(resource))
	//// Create page
	//mux.HandleFunc("/admin/"+slug+"/create", a.handleCreate(resource))
	//// Edit page
	//mux.HandleFunc("/admin/"+slug+"/edit/", a.handleEdit(resource))
	//// View page
	//mux.HandleFunc("/admin/"+resource.GetSlug()+"/{id}", handleView(resource))

	for _, action := range resource.GetTable().Actions {
		route := resource.GetSlug() + "/" + action.GetSlug()
		mux.HandleFunc(route, action.HandleRegisterFunc)
	}

	for _, action := range resource.GetHeaderActions() {
		route := resource.GetSlug() + "/" + action.GetSlug()
		mux.HandleFunc(route, action.HandleRegisterFunc)
	}

	for _, page := range resource.GetPages() {
		page.RegisterRoutes(mux)
		//switch page.GetSlug() {
		//case "create":
		//	mux.HandleFunc("/admin/"+resource.GetSlug()+"/create", handleCreate(resource, page))
		//case "edit":
		//	mux.HandleFunc("/admin/"+resource.GetSlug()+"/{id}/edit", handleEdit(resource, page))
		//case "view":
		//	mux.HandleFunc("/admin/"+resource.GetSlug()+"/{id}", handleView(resource, page))
		//default:
		//	mux.HandleFunc("/admin/"+page.GetSlug(), func(w http.ResponseWriter, r *http.Request) {
		//		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		//		//component := page.Component()
		//		//err := component.Render(r.Context(), w)
		//		//if err != nil {
		//		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		//		return
		//		//}
		//	})
		//}
	}
}

func SetupPageRoutes(pages map[string]page.ResolvablePage, mux *http.ServeMux) {
	for _, p := range pages {
		mux.HandleFunc(p.GetSlug(), func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			err := p.Component(w, r).Render(r.Context(), w)
			if err != nil {
				http.Error(w, "Failed to render page", 400)
				return
			}
		})
	}
}

func SetupExternalPages(pages map[string]page.ResolvablePage, mux *http.ServeMux) {
	for _, p := range pages {
		mux.HandleFunc(p.GetSlug(), func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			err := layout.ExternalRoot(p.Component(w, r)).Render(r.Context(), w)
			if err != nil {
				http.Error(w, "Failed to render page", 400)
				return
			}
		})
	}
}

func loadRecordFromRequest[T any](r *http.Request) *T {
	var record T
	return &record
}

func handleTableRows[T any](resource resource.Resource[T]) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		t := resource.GetTable()
		ctx := iridiumContext.NewColumnContext(r, w, request.NewTableRequest(r))
		data, err := resource.GetDriver().ListQuery(t, ctx)

		component := table.TableRow[T](t.Resolve(ctx), *data)
		err = component.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func handleTableData[T any](resource resource.Resource[T]) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		t := resource.GetTable()
		ctx := iridiumContext.NewColumnContext(r, w, request.NewTableRequest(r))
		data, err := resource.GetDriver().ListQuery(t, ctx)

		component := table.TableContent[T](t.Resolve(ctx), *data)
		err = component.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

func handleList[T any](resource resource.Resource[T]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		t := resource.GetTable()
		ctx := iridiumContext.NewColumnContext(r, w, request.NewTableRequest(r))

		// Use the driver instead of direct database access
		data, err := resource.GetDriver().ListQuery(t, ctx)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		//baseTable := table.NewBaseTable[T](resource, t.Resolve(ctx), *data)
		component := layout.List[T](resource.GetName(), t.Resolve(ctx), *data, resource.ResolveActions(w, r))
		err = component.Render(r.Context(), w)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}

}

//func handleView[T any](resource resource.Resource[T], page resource.BaseResourcePage[T]) http.HandlerFunc {
//	return func(w http.ResponseWriter, r *http.Request) {
//		w.Header().Set("Content-Type", "text/html; charset=utf-8")
//
//		id := r.PathValue("id")
//
//		data, err := database.FieldQuery(resource, id)
//		if err != nil {
//			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
//			return
//		}
//
//		var zero T
//		form := resource.GetForm()
//		fields := form.Resolve(zero, r, data)
//		page.SetResource(resource)
//		page.SetFields(fields)
//		err = page.Component().Render(r.Context(), w)
//		if err != nil {
//			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
//			return
//		}
//	}
//}
//
//func handleCreate[T any](resource resource.Resource[T], page resource.BaseResourcePage[T]) http.HandlerFunc {
//	return func(w http.ResponseWriter, r *http.Request) {
//		// Parse the form body
//		if err := r.ParseForm(); err != nil {
//			http.Error(w, "Failed to parse form", http.StatusBadRequest)
//			return
//		}
//
//		// Convert to map[string]string (take only first value)
//		paramMap := make(map[string]string)
//		for key, values := range r.PostForm {
//			if len(values) > 0 {
//				paramMap[key] = values[0]
//			}
//		}
//
//		var zero T
//		form := resource.GetForm()
//		fields := form.Resolve(zero, r, paramMap)
//
//		concreteForm := form.NewConcreteForm[T](fields, resource.GetSlug())
//		if err := concreteForm.Component().Render(r.Context(), w); err != nil {
//			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
//			return
//		}
//	}
//}
//
//func handleEdit[T any](resource resource.Resource[T], page resource.BaseResourcePage[T]) http.HandlerFunc {
//	return func(w http.ResponseWriter, r *http.Request) {
//		id := r.PathValue("id")
//
//		_, err := database.FieldQuery(resource, id)
//		if err != nil {
//			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
//			return
//		}
//		//core.SetDefaultFieldValuesFromMap(resource.GetForm().GetSchema(), data)
//		page.SetResource(resource)
//		err = page.Component().Render(r.Context(), w)
//		if err != nil {
//			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
//			return
//		}
//	}
//}
