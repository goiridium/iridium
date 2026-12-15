package net

import (
	"errors"
	"net/http"
	"strings"

	"github.com/goiridium/iridium/core/report"
)

// HTTPStatusError lets request-resolution errors select a safe HTTP response
// without exposing their internal message to the client.
type HTTPStatusError interface {
	error
	HTTPStatus() int
}

// ErrorStatus returns an error's declared HTTP status or 500. Invalid custom
// statuses also fall back to 500.
func ErrorStatus(err error) int {
	return report.Status(err)
}

// ErrorTranslationKey returns the public message for ErrorStatus. Detailed
// error text remains server-side. An error with a TranslationKey method
// chooses its own message.
func ErrorTranslationKey(err error) string {
	var translated interface{ TranslationKey() string }
	if errors.As(err, &translated) && translated.TranslationKey() != "" {
		return translated.TranslationKey()
	}
	if ErrorStatus(err) == http.StatusNotFound {
		return "errors.not_found"
	}
	return "errors.internal"
}

// DropHandlerHeaders removes the headers a handler set for a response it
// gives up to answer with an error instead: sent with the error, htmx would
// still follow HX-Redirect or HX-Location and fire HX-Trigger's events (a
// success toast), and Content-Disposition would describe a body that is not
// there.
func DropHandlerHeaders(header http.Header) {
	for key := range header {
		canonical := http.CanonicalHeaderKey(key)
		if strings.HasPrefix(canonical, "Hx-") || canonical == "Content-Disposition" {
			delete(header, key)
		}
	}
}
