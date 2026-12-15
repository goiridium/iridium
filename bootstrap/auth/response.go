package auth

import (
	"fmt"
	"net/http"

	"github.com/goiridium/iridium/i18n"
)

// Response is the answer to an authorization check: whether it allows the
// request, and for a denial what the user is told and the status it is
// answered with. A page, navigation group, resource or action takes one from
// its Authorize check, with an error when the check itself fails (the
// request then fails, and is never allowed); a gate's answer (gate.Inspect)
// and a policy's (policy.Check) can be returned as they are, with a nil
// error.
type Response struct {
	Allowed bool
	// Message tells the user why they were denied, in place of the status's
	// own message: htmx shows it in the error toast, and a page without the
	// ErrorPages middleware as its body. ErrorPages answers a full page load
	// with the status's error page. It is shown as it is, so translate it
	// (i18n.T). Empty, the status's message is shown.
	Message string
	Code    string // Optional error code for programmatic handling
	// Status is the HTTP status a denial is answered with, a client error
	// (4xx). Any other value, 0 included, answers 403.
	Status int
}

// Allow creates a successful authorization response
func Allow(message ...string) Response {
	msg := ""
	if len(message) > 0 {
		msg = message[0]
	}
	return Response{
		Allowed: true,
		Message: msg,
	}
}

// Deny denies with 403. message, when it isn't empty, is shown to the user
// (see Response.Message).
func Deny(message string, code ...string) Response {
	errorCode := ""
	if len(code) > 0 {
		errorCode = code[0]
	}
	return Response{
		Allowed: false,
		Message: message,
		Code:    errorCode,
	}
}

// DenyAsNotFound denies as though what was asked for doesn't exist: the
// request is answered with 404, and a page, group or resource denied this
// way leaves the sidebar and the page tabs even where denied entries are
// shown greyed out.
func DenyAsNotFound(message ...string) Response {
	return DenyWithStatus(http.StatusNotFound, message...)
}

// DenyWithStatus denies with status, a client error (4xx); any other
// status answers 403.
func DenyWithStatus(status int, message ...string) Response {
	msg := ""
	if len(message) > 0 {
		msg = message[0]
	}
	return Response{Message: msg, Status: status}
}

// AllowIf allows when allowed is true, and denies with 403 otherwise.
func AllowIf(allowed bool) Response {
	if allowed {
		return Allow()
	}
	return Deny("")
}

// AllowWhen turns a yes-or-no check that can't fail (a role on the signed-in
// user) into one Authorize takes: true allows, false denies with 403.
//
//	page.Authorize(auth.AllowWhen(access.Admin))
//
// A check that can fail, such as one that queries the database, is written
// as Authorize takes it, and its error fails the request:
//
//	page.Authorize(func(ctx *ctxpanel.PanelPage) (auth.Response, error) {
//		member, err := teams.IsMember(ctx, team)
//		return auth.AllowIf(member), err
//	})
func AllowWhen[C any](check func(ctx C) bool) func(ctx C) (Response, error) {
	if check == nil {
		panic("auth: AllowWhen needs a check")
	}
	return func(ctx C) (Response, error) { return AllowIf(check(ctx)), nil }
}

// HTTPStatus is the status a denial is answered with: Status when it is a
// client error (4xx), 403 otherwise.
func (r Response) HTTPStatus() int {
	if r.Status >= http.StatusBadRequest && r.Status < http.StatusInternalServerError {
		return r.Status
	}
	return http.StatusForbidden
}

// Hides reports whether the response denies as though what was asked for
// doesn't exist (DenyAsNotFound), so the navigation leaves it out.
func (r Response) Hides() bool {
	return !r.Allowed && r.HTTPStatus() == http.StatusNotFound
}

// Refuse answers req with the denial: its status, with its Message or else
// the status's own translated message. It writes nothing for a response that
// allows.
func (r Response) Refuse(w http.ResponseWriter, req *http.Request) {
	if r.Allowed {
		return
	}
	status := r.HTTPStatus()
	if r.Message != "" {
		http.Error(w, r.Message, status)
		return
	}
	i18n.Error(req.Context(), w, statusMessageKey(status), status)
}

// statusMessageKey is the translation key of the message a denial with status
// shows when it has none of its own.
func statusMessageKey(status int) string {
	switch status {
	case http.StatusForbidden:
		return "errors.forbidden"
	case http.StatusNotFound:
		return "errors.not_found"
	case http.StatusUnauthorized:
		return "errors.unauthorized"
	case http.StatusBadRequest:
		return "errors.bad_request"
	}
	return "errors.default"
}

// Error returns the response as an error if denied, nil if allowed
func (r Response) Error() error {
	if r.Allowed {
		return nil
	}
	if r.Message != "" {
		return fmt.Errorf("%s", r.Message)
	}
	return fmt.Errorf("access denied")
}

// String returns a string representation of the response
func (r Response) String() string {
	if r.Allowed {
		if r.Message != "" {
			return fmt.Sprintf("Allowed: %s", r.Message)
		}
		return "Allowed"
	}
	status := ""
	if r.HTTPStatus() != http.StatusForbidden {
		status = fmt.Sprintf(" (%d)", r.HTTPStatus())
	}
	if r.Message != "" {
		if r.Code != "" {
			return fmt.Sprintf("Denied%s [%s]: %s", status, r.Code, r.Message)
		}
		return fmt.Sprintf("Denied%s: %s", status, r.Message)
	}
	return "Denied" + status
}

// WithMessage returns a new response with a custom message
func (r Response) WithMessage(message string) Response {
	r.Message = message
	return r
}

// WithCode returns a new response with a custom error code
func (r Response) WithCode(code string) Response {
	r.Code = code
	return r
}
