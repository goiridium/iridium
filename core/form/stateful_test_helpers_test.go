package form_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/gorilla/sessions"
)

func TestMain(m *testing.M) {
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	os.Exit(m.Run())
}

func configureStatefulForms(t *testing.T) {
	t.Helper()
	previousConfig := apptest.Config()
	previousStore := auth.Store
	t.Cleanup(func() {
		apptest.SetConfig(previousConfig)
		auth.Store = previousStore
	})

	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
}

func renderStatefulForm[T core.Model](t *testing.T, resolvable *form.FormResolvable[T], path string) (*form.FormConcrete, []*http.Cookie) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	return renderStatefulFormRequest(t, resolvable, request)
}

func renderStatefulFormRequest[T core.Model](t *testing.T, resolvable *form.FormResolvable[T], request *http.Request) (*form.FormConcrete, []*http.Cookie) {
	t.Helper()
	recorder := httptest.NewRecorder()
	concrete, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[T], *form.FormConcrete, *ctxform.FormSubmit[T]](
		recorder, request, resolvers.FormResolverFill, resolvable,
	)
	if err != nil {
		t.Fatal(err)
	}
	cookies := (&http.Response{Header: recorder.Header()}).Cookies()
	if concrete.StateTokenStr == "" || concrete.StateRevision == 0 {
		t.Fatalf("initial render did not issue a state checkpoint: token=%t revision=%d", concrete.StateTokenStr != "", concrete.StateRevision)
	}
	if len(cookies) == 0 {
		t.Fatal("initial render did not establish the protected form binding session")
	}
	return concrete, cookies
}

func statefulFormRequest[T core.Model](
	t *testing.T,
	method string,
	path string,
	checkpoint *form.FormConcrete,
	cookies []*http.Cookie,
	requestID string,
	submitted url.Values,
	touched []string,
	extra url.Values,
) *http.Request {
	t.Helper()
	_ = requestID
	values := url.Values{
		form.StateFieldName: {checkpoint.StateTokenStr},
	}
	for _, field := range checkpoint.FieldsArr {
		// A hidden field renders no control, so a browser never submits it.
		if field.IsHidden() {
			continue
		}
		if name := field.GetFormName(); name != "" {
			for _, item := range field.GetValue() {
				values.Add(name, item)
			}
		}
	}
	for key, items := range submitted {
		values[key] = append([]string(nil), items...)
	}
	if len(touched) != 0 {
		meta, err := json.Marshal(formstate.SubmissionMeta{
			Version: formstate.SubmissionMetaProtocolVersion,
			Touched: touched,
		})
		if err != nil {
			t.Fatal(err)
		}
		values[form.MetaFieldName] = []string{string(meta)}
	}
	for key, items := range extra {
		for _, item := range items {
			values.Add(key, item)
		}
	}
	request := httptest.NewRequest(method, path, bytes.NewBufferString(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	return request
}

func newLifecycleManager[T core.Model](
	definition *form.FormDefinitionConcrete[T],
	data any,
	ctx *ctxform.FormSubmit[T],
	validationOptions *options.FieldValidation,
	restoredState ...*formstate.State,
) *form.FormLifecycleManager[T] {
	state := formstate.NewWithIdentity(formstate.Identity{Operation: ctx.Operation, RecordID: ctx.TargetID})
	if len(restoredState) > 0 && restoredState[0] != nil {
		state = restoredState[0]
	} else {
		values := make(map[string]formstate.Value)
		switch typed := data.(type) {
		case nil:
		case map[string][]string:
			for path, items := range typed {
				values[path] = formstate.PresentValues(items)
			}
		case url.Values:
			for path, items := range typed {
				values[path] = formstate.PresentValues(items)
			}
		default:
			panic("unsupported test form data type")
		}
		if err := state.Replace(values); err != nil {
			panic(err)
		}
	}
	ctx.SetState(state)
	return form.NewFormLifecycleManager(definition, ctx, validationOptions, state)
}
