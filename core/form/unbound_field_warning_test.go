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
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/logger"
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

// A field whose name matched no model field (the wrong case, an unexported
// field, a field with another form tag) saved without a word and its value
// never reached the model. Development now warns about each one; production
// stays quiet.
func TestUnboundFieldNamesAreWarnedAboutInDevelopment(t *testing.T) {
	recorder := &warningRecorder{}
	previousLogger, previousEnabled, previousLevel := logger.Log, logger.Enabled(), logger.GetLevel()
	logger.SetLogger(recorder)
	logger.SetEnabled(true)
	logger.SetLevel(logger.LevelWarn)
	t.Cleanup(func() {
		logger.SetLogger(previousLogger)
		logger.SetEnabled(previousEnabled)
		logger.SetLevel(previousLevel)
	})

	save := func(t *testing.T, env string) {
		t.Helper()
		configureStatefulForms(t)
		config.Config.AppEnv = env
		batch.RegisterUserType[unboundFieldModel]()
		viewdefaults.RegisterDefaultViews()
		rows := []unboundFieldModel{{ID: 1, Name: "stored"}}
		definition := form.NewForm[unboundFieldModel](slicedriver.NewSliceDriver(&rows, nil)).
			FEID("unbound").Operation("edit").
			Schema(
				components.NewInputResolvable[unboundFieldModel, string]("Name"),
				components.NewInputResolvable[unboundFieldModel, string]("name"),
				components.NewInputResolvable[unboundFieldModel, string]("nickname"),
				components.NewInputResolvable[unboundFieldModel, string]("Email"),
			).
			Action(func(ctx *ctxForm.FormSubmit[unboundFieldModel]) error {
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

	t.Run("production", func(t *testing.T) {
		save(t, "")
		if warnings := recorder.all(); warnings != "" {
			t.Fatalf("production warned: %s", warnings)
		}
	})

	t.Run("development", func(t *testing.T) {
		save(t, "development")
		warnings := recorder.all()
		for _, name := range []string{`"name"`, `"nickname"`, `"Email"`} {
			if !strings.Contains(warnings, name) {
				t.Errorf("no warning for field %s; got %q", name, warnings)
			}
		}
		if strings.Contains(warnings, `"Name"`) {
			t.Errorf("warned about the bound field Name: %q", warnings)
		}
	})
}
