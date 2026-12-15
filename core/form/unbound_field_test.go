package form_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

type unboundFieldModel struct {
	ID       uint
	Name     string
	nickname string
	Email    string `form:"email_address"`
}

type warningRecorder struct {
	mu       sync.Mutex
	warnings []string
}

func (r *warningRecorder) Debug(string, ...any) {}
func (r *warningRecorder) Info(string, ...any)  {}
func (r *warningRecorder) Error(string, ...any) {}
func (r *warningRecorder) Warn(msg string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.warnings = append(r.warnings, fmt.Sprintf(msg, args...))
}

func (r *warningRecorder) all() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.warnings, "\n")
}

// A field whose name matches no model field (an unexported field, a name the
// model doesn't have, a field with another form tag) is a form-only field: its
// value is the form's to read, and a save leaves it out. That's a feature, so
// it's never warned about, in development or production, and the bound fields
// still save.
func TestFormOnlyFieldNamesAreNotWarnedAbout(t *testing.T) {
	recorder := &warningRecorder{}
	previousLogger, previousEnabled, previousLevel := logger.Log, logger.Enabled(), logger.GetLevel()
	logger.SetLogger(recorder)
	logger.SetEnabled(true)
	logger.SetLevel(config.LogLevelWarn)
	t.Cleanup(func() {
		logger.SetLogger(previousLogger)
		logger.SetEnabled(previousEnabled)
		logger.SetLevel(previousLevel)
	})

	save := func(t *testing.T, env string) {
		t.Helper()
		configureStatefulForms(t)
		apptest.Config().AppEnv, _ = config.ParseEnv(env)
		batch.RegisterUserType[unboundFieldModel]()
		viewdefaults.RegisterDefaultViews()
		rows := []unboundFieldModel{{ID: 1, Name: "stored"}}
		definition := form.New[unboundFieldModel](slicedriver.New(&rows, nil)).
			ID("unbound").Operation("edit").
			Schema(
				fields.NewInput[unboundFieldModel]("Name"),
				fields.NewInput[unboundFieldModel]("name"),
				fields.NewInput[unboundFieldModel]("nickname"),
				fields.NewInput[unboundFieldModel]("Email"),
			).
			Action(func(ctx *ctxform.FormSubmit[unboundFieldModel]) error {
				_, err := ctx.Save()
				return err
			})
		resolvable := form.NewFormResolvable("unbound/{id}", definition)
		mux := http.NewServeMux()
		form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
		initial := httptest.NewRequest(http.MethodGet, "/unbound/1/form", nil)
		initial.SetPathValue("id", "1")
		checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
		request := statefulFormRequest[unboundFieldModel](t, http.MethodPost, "/unbound/1/form/action?feid=unbound", checkpoint, cookies, "",
			url.Values{"Name": {"saved"}, "name": {"lost"}, "nickname": {"lost"}, "Email": {"lost@example.com"}},
			[]string{"Name", "name", "nickname", "Email"}, nil)
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/unbound/1/edit")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		if rows[0].Name != "saved" {
			t.Fatalf("the bound field didn't save: %q (status %d %s)", rows[0].Name, response.Code, firstBodyLine(response.Body.String()))
		}
	}

	for _, env := range []string{"", "development"} {
		save(t, env)
		if warnings := recorder.all(); warnings != "" {
			t.Fatalf("AppEnv %q warned about form-only fields: %s", env, warnings)
		}
	}
}
