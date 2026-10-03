package formworkflows_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
)

type pathLine struct{ Note string }
type pathArchive struct{ Items []pathLine }
type pathModel struct {
	ID      uint
	Items   []pathLine
	Archive pathArchive
}

var renderedStateToken = regexp.MustCompile(`name="` + form.StateFieldName + `"[^>]*value="([^"]*)"|value="([^"]*)"[^>]*name="` + form.StateFieldName + `"`)

func configureStatefulForms(t *testing.T) {
	previousConfig, previousStore := config.Config, auth.Store
	t.Cleanup(func() { config.Config = previousConfig; auth.Store = previousStore })
	c := config.NewIridiumConfig()
	c.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{17}, 32))
	c.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{34}, 32))
	config.Config = c
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{51}, 32), bytes.Repeat([]byte{68}, 32))
}

func renderStatefulFormRequest[T core.Model](t *testing.T, v *form.FormResolvable[T], request *http.Request) (*form.FormConcrete, []*http.Cookie) {
	t.Helper()
	w := httptest.NewRecorder()
	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[T], *form.FormConcrete, *ctxForm.FormSubmit[T]](w, request, resolvers.FormResolverFill, v)
	if err != nil {
		t.Fatal(err)
	}
	if concrete.StateTokenStr == "" {
		t.Fatal("render did not issue a protected checkpoint")
	}
	return concrete, (&http.Response{Header: w.Header()}).Cookies()
}

func statefulFormRequest[T core.Model](t *testing.T, method, path string, checkpoint *form.FormConcrete, cookies []*http.Cookie, _ string, submitted url.Values, touched []string, extra url.Values) *http.Request {
	t.Helper()
	values := url.Values{form.StateFieldName: {checkpoint.StateTokenStr}}
	for _, f := range flattenedFields(checkpoint.FieldsArr) {
		if _, layout := f.(field.IFormLayout); layout || f.IsHidden() || f.IsDisabled() {
			continue
		}
		if name := f.GetFormName(); name != "" {
			values[name] = append([]string(nil), f.GetValue()...)
		}
	}
	for k, v := range submitted {
		values[k] = v
	}
	if len(touched) > 0 {
		meta, _ := json.Marshal(formstate.SubmissionMeta{Version: 1, Touched: touched})
		values.Set(form.MetaFieldName, string(meta))
	}
	for k, v := range extra {
		values[k] = v
	}
	r := httptest.NewRequest(method, path, strings.NewReader(values.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		r.AddCookie(c)
	}
	return r
}

func flattenedFields(fields []field.IField) []field.IField {
	var flat []field.IField
	for _, f := range fields {
		flat = append(flat, f)
		if layout, ok := f.(field.IFormLayout); ok {
			flat = append(flat, flattenedFields(layout.GetFields())...)
		}
	}
	return flat
}
