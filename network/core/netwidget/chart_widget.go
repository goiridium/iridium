package netwidget

//func RegisterRoutes(mux wrapper.Mux, widget resolvable.ResolvableChartWidget) {
//	mux.HandleFunc("/widgets/test", func(w http.ResponseWriter, r *http.Request) {
//		comp, err := presenter.SVC.PresentHTTP(r, w, widget)
//		if err != nil {
//			http.Error(w, err.Error(), http.StatusInternalServerError)
//			return
//		}
//
//		// Render the component.
//		if err := comp.Render(r.Context(), w); err != nil {
//			http.Error(w, err.Error(), http.StatusInternalServerError)
//		}
//	})
//}
