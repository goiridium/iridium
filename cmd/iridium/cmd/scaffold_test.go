package cmd

import (
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot is the directory of the Iridium module these tests belong to.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("expected the Iridium module at %s: %v", root, err)
	}
	return root
}

// newAppModule creates an empty application module in a temporary directory
// that uses this checkout of Iridium, so generated code can be built against
// the current API without touching the network.
func newAppModule(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds generated code")
	}
	root := repoRoot(t)
	dir := t.TempDir()
	goMod := "module example.com/app\n\ngo 1.27.2\n\n" +
		"require github.com/goiridium/iridium v0.0.0\n\n" +
		"replace github.com/goiridium/iridium => " + root + "\n"
	writeFile(t, filepath.Join(dir, "go.mod"), goMod)
	sums, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "go.sum"), string(sums))
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// runGo runs the go command in dir, offline, and fails the test with its
// output when it fails. The generated code imports most of the framework, so
// the first run compiles its packages (core/form's among them, not its
// tests); later runs are build cache hits.
func runGo(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GOWORK=off",
		"GOFLAGS=-mod=mod",
		"GOPROXY=off",
		"GOSUMDB=off",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %s in %s: %v\n%s", strings.Join(args, " "), dir, err, out)
	}
}

// A harness for the panel `iridium init` writes: it registers the panel with
// an app and checks what a browser gets back.
const initHarness = `package panels_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/app/iridium/panels"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/iridium"
)

func TestScaffoldedPanel(t *testing.T) {
	cfg := config.NewIridiumConfig()
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = config.EnvTest
	mux := http.NewServeMux()
	iridium.NewIridiumApp(cfg).RegisterPanels(panels.NewAdminPanel(mux)).Initialize(mux)

	get := httptest.NewRecorder()
	mux.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if get.Code != http.StatusOK {
		t.Fatalf("GET /admin = %d, want 200:\n%s", get.Code, get.Body.String())
	}
	if got := get.Header().Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Errorf("GET /admin X-Frame-Options = %q, want SAMEORIGIN (security headers)", got)
	}
	if !strings.Contains(get.Header().Get("Set-Cookie"), "ir-csrf=") {
		t.Errorf("GET /admin set no CSRF cookie: %q", get.Header().Values("Set-Cookie"))
	}
}
`

// The same harness once the scaffold's authentication lines are enabled.
const initAuthHarness = `package panels_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/app/iridium/panels"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/iridium"
)

type account struct{}

func (account) GetID() uint                             { return 1 }
func (account) GetIdentifier() string                   { return "admin@example.com" }
func (account) GetPasswordHash() string                 { return "" }
func (account) GetByID(uint) (user.IUser, error)        { return nil, errors.New("no session user") }
func (account) GetByIdentifier(string) (user.IUser, error) { return nil, errors.New("unknown") }

func TestScaffoldedPanelWithAuthentication(t *testing.T) {
	user.RegisterType[account]()
	cfg := config.NewIridiumConfig()
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = config.EnvTest
	mux := http.NewServeMux()
	iridium.NewIridiumApp(cfg).RegisterPanels(panels.NewAdminPanel(mux)).Initialize(mux)

	get := httptest.NewRecorder()
	mux.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if get.Code != http.StatusSeeOther || get.Header().Get("Location") != "/admin/login" {
		t.Fatalf("GET /admin signed out = %d to %q, want 303 to /admin/login", get.Code, get.Header().Get("Location"))
	}

	login := httptest.NewRecorder()
	mux.ServeHTTP(login, httptest.NewRequest(http.MethodGet, "/admin/login", nil))
	if login.Code != http.StatusOK {
		t.Fatalf("GET /admin/login = %d, want 200:\n%s", login.Code, login.Body.String())
	}

	post := httptest.NewRecorder()
	mux.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/admin/login/form", nil))
	if post.Code != http.StatusForbidden {
		t.Fatalf("POST to the login form without a CSRF token = %d, want 403", post.Code)
	}
}
`

// `iridium init` must write a panel that compiles against the current API,
// serves its pages behind recovery, security headers and CSRF protection,
// and whose commented authentication lines work once enabled.
func TestInitScaffoldBuildsAndServesThePanel(t *testing.T) {
	dir := newAppModule(t)
	project := filepath.Join(dir, "iridium")
	if err := InitCmd.RunE(InitCmd, []string{project}); err != nil {
		t.Fatal(err)
	}
	panelFile := filepath.Join(project, "panels", "admin_panel.go")
	harness := filepath.Join(project, "panels", "scaffold_test.go")

	writeFile(t, harness, initHarness)
	runGo(t, dir, "vet", "./...")
	runGo(t, dir, "test", "-count=1", "./...")

	source, err := os.ReadFile(panelFile)
	if err != nil {
		t.Fatal(err)
	}
	if formatted, err := format.Source(source); err != nil || string(formatted) != string(source) {
		t.Errorf("the scaffold is not gofmt-formatted (%v):\n%s", err, source)
	}
	enabled := 0
	lines := strings.Split(string(source), "\n")
	for i, line := range lines {
		if code, ok := strings.CutPrefix(strings.TrimSpace(line), "// p."); ok {
			lines[i] = "\tp." + code
			enabled++
		}
	}
	if enabled == 0 {
		t.Fatalf("expected commented authentication lines (// p.…) in the scaffold:\n%s", source)
	}
	writeFile(t, panelFile, strings.Join(lines, "\n"))
	writeFile(t, harness, initAuthHarness)
	runGo(t, dir, "test", "-count=1", "./...")
}
