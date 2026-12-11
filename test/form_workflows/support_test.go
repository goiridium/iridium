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

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/gorilla/sessions"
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
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	c := config.New()
	c.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{17}, 32))
	c.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{34}, 32))
	apptest.SetConfig(c)
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{51}, 32), bytes.Repeat([]byte{68}, 32))
}

func renderStatefulFormRequest[T core.Model](t *testing.T, v *form.FormResolvable[T], request *http.Request) (*form.FormConcrete, []*http.Cookie) {
	t.Helper()
	w := httptest.NewRecorder()
	concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[T], *form.FormConcrete, *ctxform.FormSubmit[T]](w, request, resolvers.FormResolverFill, v)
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
