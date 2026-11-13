package net

import (
	"context"
	"net/http"
)

// ModalChrome is a modal's text worked out for one request, by an action's
// ModalTitleFn, ModalDescriptionFn and ModalSubmitLabelFn. A nil field keeps
// the modal's static text.
type ModalChrome struct {
	Title, Description, SubmitLabel *string
}

type modalChromeKey struct{}

// WithModalChrome returns r carrying chrome for the modal form it serves.
func WithModalChrome(r *http.Request, chrome ModalChrome) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), modalChromeKey{}, chrome))
}

// ModalChromeFrom returns the chrome WithModalChrome put on r.
func ModalChromeFrom(r *http.Request) (ModalChrome, bool) {
	if r == nil {
		return ModalChrome{}, false
	}
	chrome, ok := r.Context().Value(modalChromeKey{}).(ModalChrome)
	return chrome, ok
}
