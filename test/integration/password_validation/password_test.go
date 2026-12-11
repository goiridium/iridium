package password_validation_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/gorilla/sessions"
)

type account struct {
	ID       uint
	Username string
	Password string
}

// A complete live request sends an untouched password as an empty string.
// Only its own interaction or a submit should expose its required error.
func TestPasswordValidationFollowsInteraction(t *testing.T) {
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	cfg := config.New()
	cfg.AppEnv = config.EnvTest
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
	batch.RegisterUserType[account]()
	saves := 0
	var savedState *formstate.State
	definition := form.New[account](nil).Operation("create").Schema(
		fields.NewInput[account]("Username").Live().Required(),
		fields.NewInput[account]("Password").Password().Required(),
	).Action(func(ctx *ctxform.FormSubmit[account]) error {
		saves++
		savedState = ctx.StatePointer()
		return nil
	})
	resolvable := form.NewFormResolvable("password-validation", definition)
	fill := httptest.NewRecorder()
	initial, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[account], *form.FormConcrete, *ctxform.FormSubmit[account]](
		fill, httptest.NewRequest(http.MethodGet, "/password-validation/form", nil), resolvers.FormResolverFill, resolvable)
	if err != nil {
		t.Fatal(err)
	}
	cookies := fill.Result().Cookies()
	if initial.StateTokenStr == "" || len(cookies) == 0 {
		t.Fatal("the form did not establish a protected draft")
	}
	submit := func(checkpoint *form.FormConcrete, resolver, password string, touched []string) *form.FormConcrete {
		t.Helper()
		meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Touched: touched})
		if err != nil {
			t.Fatal(err)
		}
		values := url.Values{form.StateFieldName: {checkpoint.StateTokenStr}, form.MetaFieldName: {string(meta)},
			"Username": {"new-user"}, "Password": {password}}
		request := httptest.NewRequest(http.MethodPost, "/password-validation/live", bytes.NewBufferString(values.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("X-Iridium-Field", "Username")
		for _, cookie := range cookies {
			request.AddCookie(cookie)
		}
		result, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[account], *form.FormConcrete, *ctxform.FormSubmit[account]](
			httptest.NewRecorder(), request, resolver, resolvable)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	passwordField := func(result *form.FormConcrete) field.IField {
		t.Helper()
		for _, item := range result.FieldsArr {
			if item.GetFormName() == "Password" {
				return item
			}
		}
		t.Fatal("password field is missing")
		return nil
	}
	live := submit(initial, resolvers.FormResolverLive, "", []string{"Username"})
	if messages := passwordField(live).GetValidationMessages(); len(messages) != 0 || slices.Contains(live.TouchedFields, "Password") {
		t.Fatalf("typing the username validated an untouched password: %v", messages)
	}
	live = submit(live, resolvers.FormResolverLive, "", []string{"Username", "Password"})
	if len(passwordField(live).GetValidationMessages()) == 0 {
		t.Fatal("an explicitly cleared password was not validated")
	}
	failed := submit(live, resolvers.FormResolverAction, "", []string{"Username"})
	if len(passwordField(failed).GetValidationMessages()) == 0 || saves != 0 {
		t.Fatal("submitting an empty password bypassed required validation")
	}
	success := submit(failed, resolvers.FormResolverAction, "test-password", []string{"Username", "Password"})
	if saves != 1 {
		t.Fatal("a corrected password could not be submitted")
	}
	for _, item := range success.FieldsArr {
		if item.GetFormName() == "Password" && len(item.GetValue()) != 0 {
			t.Fatal("the password entered the render projection")
		}
	}
	if _, retained := savedState.Get("Password"); retained {
		t.Fatal("the password was retained in the accepted draft")
	}
	for _, item := range savedState.SubmissionContract().Fields {
		if item.Path == "Password" {
			empty := formstate.BrowserFingerprint([]string{""})
			if item.Parameters["retain"] != "false" || item.BrowserFingerprint != empty || item.AcceptedBrowserFingerprint != empty {
				t.Fatal("the acknowledged password projection differs from the empty input")
			}
			return
		}
	}
	t.Fatal("the accepted password contract is missing")
}
