package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// executeMakeResource runs make:resource through cobra, as the CLI does, so
// argument checks apply. A panic fails the test instead of the binary.
func executeMakeResource(t *testing.T, args ...string) (err error) {
	t.Helper()
	t.Cleanup(func() {
		if err := CreateResourceCmd.Flags().Set("force", "false"); err != nil {
			t.Error(err)
		}
		if err := CreateResourceCmd.Flags().Set("dir", "./iridium"); err != nil {
			t.Error(err)
		}
		if err := CreateResourceCmd.Flags().Set("driver", "slice"); err != nil {
			t.Error(err)
		}
	})
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("make:resource %v panicked: %v", args, r)
		}
	}()
	CreateResourceCmd.SetArgs(args)
	CreateResourceCmd.SetOut(io.Discard)
	CreateResourceCmd.SetErr(io.Discard)
	return CreateResourceCmd.Execute()
}

func TestMakeResourceWithoutArgumentsIsAUsageError(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := executeMakeResource(t); err == nil {
		t.Fatal("make:resource without a model name succeeded")
	}
}

// The resource name becomes a directory under ./iridium/resources and a Go
// package name, so it can't climb out of that directory or break the package
// clause; neither can the model name it defaults from.
func TestMakeResourceRefusesNamesThatAreNotPackageNames(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "app")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	for _, args := range [][]string{
		{"User", "models/user.go", "../../../escaped"},
		{"User", "models/user.go", "../../escaped"},
		{"User", "models/user.go", "nested/name"},
		{"User", "models/user.go", "Blog-Post"},
		{"User", "models/user.go", ""},
		{"../../../Escaped"},
		{"user"},
	} {
		if err := executeMakeResource(t, args...); err == nil {
			t.Errorf("make:resource %q succeeded", args)
		}
	}
	for _, path := range []string{
		filepath.Join(root, "escaped_resource"),
		filepath.Join(dir, "escaped_resource"),
		filepath.Join(dir, "iridium", "resources", "nested"),
		filepath.Join(dir, "iridium", "resources", "Blog-Post_resource"),
		filepath.Join(dir, "iridium", "resources", "_resource"),
		filepath.Join(dir, "iridium", "resources", "user_resource"),
	} {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("make:resource wrote %s", path)
		}
	}
}

// userModel is the model file the make:resource tests generate a resource for.
const userModel = `package models

type User struct {
	ID    uint
	Name  string
	Email string
}
`

// The scaffold's own text has the model's name in words, with initialisms kept
// whole, and so has the resource's title when it's given no name.
func TestMakeResourceNamesTheModelInWords(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n")
	writeFile(t, filepath.Join(dir, "models", "api_key.go"), "package models\n\ntype APIKey struct{ ID uint }\n")
	if err := executeMakeResource(t, "APIKey", filepath.Join("models", "api_key.go")); err != nil {
		t.Fatal(err)
	}
	generated, err := os.ReadFile(filepath.Join(dir, "iridium", "resources", "apikey_resource", "resource.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		`Resource("API Key")`,
		`Title("API Key")`, `Description("Every API key.")`, `Description("View API key details.")`,
		`Title("Create API Key")`, `Description("Add a new API key.")`, `notification.New("API key created")`,
		`Title("Edit API Key")`, `Description("Edit this API key.")`,
	} {
		if !strings.Contains(string(generated), line) {
			t.Errorf("resource.go has no %s:\n%s", line, generated)
		}
	}
}

// --driver takes the drivers make:resource can write, and an error for any
// other names them.
func TestMakeResourceRefusesAnUnknownDriver(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n")
	writeFile(t, filepath.Join(dir, "models", "user.go"), userModel)
	err := executeMakeResource(t, "User", "--driver", "postgres")
	if err == nil {
		t.Fatal("make:resource --driver postgres succeeded")
	}
	for _, choice := range []string{"postgres", "slice", "gorm"} {
		if !strings.Contains(err.Error(), choice) {
			t.Errorf("the error does not name %s: %v", choice, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "iridium")); err == nil {
		t.Error("make:resource --driver postgres wrote files")
	}
}

// Running make:resource again for the same model must not wipe the files the
// first run wrote, which the developer has usually edited since.
func TestMakeResourceDoesNotOverwriteWithoutForce(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n")
	writeFile(t, filepath.Join(dir, "models", "user.go"), userModel)
	if err := executeMakeResource(t, "User"); err != nil {
		t.Fatal(err)
	}
	edited := filepath.Join(dir, "iridium", "resources", "user_resource", "resource.go")
	original, err := os.ReadFile(edited)
	if err != nil {
		t.Fatal(err)
	}
	handEdit := string(original) + "\n// A field added by hand.\n"
	writeFile(t, edited, handEdit)

	if err := executeMakeResource(t, "User"); err == nil {
		t.Error("a second make:resource for the same model succeeded without --force")
	}
	if got, _ := os.ReadFile(edited); string(got) != handEdit {
		t.Fatal("a second make:resource overwrote the hand-edited resource.go")
	}

	if err := executeMakeResource(t, "User", "--force"); err != nil {
		t.Fatalf("make:resource --force: %v", err)
	}
	if got, _ := os.ReadFile(edited); string(got) != string(original) {
		t.Fatal("make:resource --force did not rewrite resource.go")
	}
}

// A harness for generated resources: it mounts them in a panel, each over the
// driver its driver.go writes (the blog posts' is GORM's), loads each of their
// pages, clicks the buttons between them and saves their forms.
const resourceHarness = `package harness_test

import (
	"bufio"
	"context"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"example.com/app/iridium/resources/blog_posts_resource"
	"example.com/app/iridium/resources/order_resource"
	"example.com/app/iridium/resources/user_resource"
	"example.com/app/models"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/network/routes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newApp(t *testing.T) (*iridium.IridiumApp, *http.ServeMux) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "app.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.BlogPost{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.BlogPost{Title: "Hello"}).Error; err != nil {
		t.Fatal(err)
	}
	cfg := config.New()
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = config.EnvTest
	mux := http.NewServeMux()
	admin := panel.New(mux).ID("admin").Path("admin").PanelItems(
		user_resource.New(),
		order_resource.New(),
		blog_posts_resource.New(db),
	).PanelMiddleware(middleware.Spa) // puts the sidebar around each page
	app, err := iridium.NewApp(cfg)
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterPanels(admin).Initialize(mux)
	return app, mux
}

func TestGeneratedPages(t *testing.T) {
	_, mux := newApp(t)
	send := func(method, path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		return rec
	}
	pages := map[string]string{}
	for _, path := range []string{
		"/admin/user", "/admin/user/create", "/admin/user/1/view", "/admin/user/1/edit",
		"/admin/order", "/admin/order/create", "/admin/order/1/view", "/admin/order/1/edit",
		"/admin/blog-posts", "/admin/blog-posts/create", "/admin/blog-posts/1/view", "/admin/blog-posts/1/edit",
	} {
		rec := send(http.MethodGet, path)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200:\n%s", path, rec.Code, rec.Body.String())
		}
		pages[path] = rec.Body.String()
	}

	// The test added a display field for Name to the user's Details: the
	// view page shows the value, with no input or submit button.
	view := pages["/admin/user/1/view"]
	if !strings.Contains(view, "ir-display") || !strings.Contains(view, "Ada") {
		t.Errorf("the view page does not show the Name display field:\n%s", view)
	}
	if strings.Contains(view, "name=\"Name\"") || strings.Contains(view, "type=\"submit\"") {
		t.Errorf("the view page renders an input or a submit button:\n%s", view)
	}

	// The pages' titles and descriptions are in words. They had the type's
	// name as the code has it: "Create BlogPost".
	for path, title := range map[string]string{
		"/admin/blog-posts": "Blog Posts", "/admin/blog-posts/create": "Create Blog Post",
		"/admin/blog-posts/1/view": "Blog Post", "/admin/blog-posts/1/edit": "Edit Blog Post",
	} {
		header := regexp.MustCompile("(?s)<header class=\"ir-panel-page-header\".*?</header>").FindString(pages[path])
		if !strings.Contains(header, ">"+title+"<") || strings.Contains(header, "BlogPost") {
			t.Errorf("%s is not titled %q, in words:\n%s", path, title, header)
		}
	}

	// The resource is one entry in the sidebar, with an icon: its list. Its
	// List and Create pages were entries beneath it, which the collapsed
	// sidebar hides, and nothing else led to the create page.
	list := pages["/admin/user"]
	if !regexp.MustCompile("aria-label=\"User\"[^>]*>\\s*<svg").MatchString(list) {
		t.Errorf("the resource has no icon in the sidebar:\n%s", list)
	}
	if strings.Contains(list, "href=\"/admin/user/create\"") || strings.Contains(list, "data-has-chevron") {
		t.Errorf("the sidebar lists the resource's pages beneath it:\n%s", list)
	}

	// The other pages are a click away: on a row, or on a button.
	if !strings.Contains(list, "hx-get=\"/admin/user/1/edit\"") {
		t.Errorf("a row does not open its edit page:\n%s", list)
	}
	for _, button := range []struct{ page, action, opens string }{
		{"/admin/user", "/admin/user/header-actions/create", "/admin/user/create"},
		{"/admin/user", "/admin/user/actions/table/actions/1/view", "/admin/user/1/view"},
		{"/admin/user", "/admin/user/actions/table/actions/1/edit", "/admin/user/1/edit"},
		{"/admin/user/1/view", "/admin/user/1/view/header-actions/edit", "/admin/user/1/edit"},
	} {
		if !strings.Contains(pages[button.page], button.action) {
			t.Errorf("%s has no button for %s:\n%s", button.page, button.action, pages[button.page])
		}
		rec := send(http.MethodPost, button.action)
		if !strings.Contains(rec.Header().Get("HX-Location"), strconv.Quote(button.opens)) {
			t.Errorf("%s does not open %s: %d %v\n%s", button.action, button.opens, rec.Code, rec.Header(), rec.Body.String())
		}
	}

	// A table with nothing to show says how to add a record.
	if empty := send(http.MethodGet, "/admin/user?search=nobody").Body.String(); !strings.Contains(empty, "Use Create to add one.") {
		t.Errorf("the empty table does not say how to add a record:\n%s", empty)
	}
}

// Saving a create form said nothing and left it there, empty. A save says so in
// a toast, once, and a new record's goes back to the list, which shows it; an
// edit's stays on its page. A refused save does neither.
func TestSaves(t *testing.T) {
	app, mux := newApp(t)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	browser := &http.Client{Jar: jar}
	toasts := openStream(t, app, browser, server.URL)

	for _, save := range []struct{ page, field, name, toast, then string }{
		{page: "/admin/user/create", field: "Name"}, // a name is required
		{page: "/admin/user/create", field: "Name", name: "Grace", toast: "User created", then: "/admin/user"},
		{page: "/admin/user/1/edit", field: "Name", name: "Ada L.", toast: "Saved", then: "/admin/user/1/edit"},
		{page: "/admin/blog-posts/create", field: "Title"},
		{page: "/admin/blog-posts/create", field: "Title", name: "News", toast: "Blog post created", then: "/admin/blog-posts"},
		{page: "/admin/blog-posts/1/edit", field: "Title", name: "Hello again", toast: "Saved", then: "/admin/blog-posts/1/edit"},
	} {
		response, body := submit(t, browser, server.URL, save.page, save.field, save.name)
		location := response.Header.Get("HX-Location")
		if save.then == "" {
			if location != "" || !strings.Contains(body, "name=\""+save.field+"\" ") {
				t.Errorf("a refused save on %s does not stay on the form, but goes to %q:\n%s", save.page, location, body)
			}
			continue
		}
		if !strings.Contains(location, save.then+"\"") {
			t.Errorf("saving %q on %s goes to %q, want %q", save.name, save.page, location, save.then)
		}
		if _, page := load(t, browser, server.URL+save.then); !strings.Contains(page, save.name) {
			t.Errorf("%s does not show %q once it is saved:\n%s", save.then, save.name, page)
		}
		select {
		case toast := <-toasts:
			if !strings.Contains(toast, save.toast) {
				t.Errorf("saving %q on %s says %s, want %q", save.name, save.page, toast, save.toast)
			}
		case <-time.After(5 * time.Second):
			t.Errorf("saving %q on %s says nothing, want %q", save.name, save.page, save.toast)
		}
	}
	select {
	case toast := <-toasts:
		t.Errorf("a save says more than once that it was saved: %s", toast)
	case <-time.After(100 * time.Millisecond):
	}
}

// openStream opens the event stream a page listens on, and returns its toasts.
func openStream(t *testing.T, app *iridium.IridiumApp, browser *http.Client, server string) <-chan string {
	t.Helper()
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(stop)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server+"/admin"+routes.SSERoute, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Accept", "text/event-stream")
	response, err := browser.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	ready, toasts := make(chan struct{}, 100), make(chan string, 100)
	go func() {
		defer response.Body.Close()
		for lines := bufio.NewScanner(response.Body); lines.Scan(); {
			switch line := lines.Text(); {
			case strings.Contains(line, "\"notify\""):
				toasts <- line
			case strings.Contains(line, "harness-ready"):
				ready <- struct{}{}
			}
		}
	}()
	// The stream gets events once a broadcast has reached it.
	for {
		app.Broker().Broadcast("harness-ready", nil)
		select {
		case <-ready:
			return toasts
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// submit loads a page and posts its form with a value, as a browser does.
func submit(t *testing.T, browser *http.Client, server, page, field, value string) (*http.Response, string) {
	t.Helper()
	_, body := load(t, browser, server+page)
	action := regexp.MustCompile("hx-post=\"([^\"]*/form/action[^\"]*)\"").FindStringSubmatch(body)
	state := regexp.MustCompile("name=\"" + form.StateFieldName + "\" value=\"([^\"]*)\"").FindStringSubmatch(body)
	if action == nil || state == nil {
		t.Fatalf("%s has no form to submit:\n%s", page, body)
	}
	values := url.Values{form.StateFieldName: {state[1]}, field: {value}}
	request, err := http.NewRequest(http.MethodPost, server+html.UnescapeString(action[1]), strings.NewReader(values.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", server+page)
	return answer(t, browser, request)
}

func load(t *testing.T, browser *http.Client, address string) (*http.Response, string) {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	return answer(t, browser, request)
}

func answer(t *testing.T, browser *http.Client, request *http.Request) (*http.Response, string) {
	t.Helper()
	response, err := browser.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response, string(body)
}
`

// make:resource must write a resource that compiles against the current API
// and serves its list, view, create and edit pages, whatever the model's
// package is called (here also "form", like an Iridium package it imports).
func TestMakeResourceBuildsAndServesTheResource(t *testing.T) {
	dir := newAppModule(t)
	writeFile(t, filepath.Join(dir, "models", "user.go"), userModel)
	writeFile(t, filepath.Join(dir, "models", "blog_post.go"), "package models\n\ntype BlogPost struct {\n\tID    uint\n\tTitle string\n}\n")
	writeFile(t, filepath.Join(dir, "store", "form", "order.go"), "package form\n\ntype Order struct {\n\tID    uint\n\tTotal int\n}\n")
	t.Chdir(dir)
	if err := executeMakeResource(t, "User"); err != nil {
		t.Fatal(err)
	}
	if err := executeMakeResource(t, "Order", filepath.Join("store", "form", "order.go")); err != nil {
		t.Fatal(err)
	}
	if err := executeMakeResource(t, "BlogPost", filepath.Join("models", "blog_post.go"), "blog_posts", "--driver", "gorm"); err != nil {
		t.Fatal(err)
	}
	// Seed each resource's records and fill its table and forms, as a
	// developer would.
	fill(t, filepath.Join(dir, "iridium", "resources", "user_resource", "driver.go"),
		"var records []models.User", `var records = []models.User{{ID: 1, Name: "Ada", Email: "ada@example.com"}}`)
	fill(t, filepath.Join(dir, "iridium", "resources", "order_resource", "driver.go"),
		"var records []model.Order", "var records = []model.Order{{ID: 1, Total: 12}}")
	fill(t, filepath.Join(dir, "iridium", "resources", "user_resource", "resource.go"),
		"Columns()", "Columns(TextColumn(\"Name\").Searchable())")
	fill(t, filepath.Join(dir, "iridium", "resources", "user_resource", "resource.go"),
		"func RecordForm() *UserForm {\n\treturn Form(Driver()).\n\t\tSchema()",
		"func RecordForm() *UserForm {\n\treturn Form(Driver()).\n\t\tSchema(FormInput(\"Name\").Required())")
	fill(t, filepath.Join(dir, "iridium", "resources", "user_resource", "resource.go"),
		"func Details() *UserForm {\n\treturn Form(Driver()).\n\t\tSchema()",
		"func Details() *UserForm {\n\treturn Form(Driver()).\n\t\tSchema(DisplayText(\"Name\"))")
	fill(t, filepath.Join(dir, "iridium", "resources", "blog_posts_resource", "resource.go"),
		"Columns()", "Columns(TextColumn(\"Title\"))")
	fill(t, filepath.Join(dir, "iridium", "resources", "blog_posts_resource", "resource.go"),
		"func RecordForm(db *gorm.DB) *BlogPostForm {\n\treturn Form(Driver(db)).\n\t\tSchema()",
		"func RecordForm(db *gorm.DB) *BlogPostForm {\n\treturn Form(Driver(db)).\n\t\tSchema(FormInput(\"Title\").Required())")

	writeFile(t, filepath.Join(dir, "harness", "harness_test.go"), resourceHarness)
	// The resource writes its alias helpers on go generate; none of its own
	// names may clash with them (Form, Table, OrderResource, ...).
	runGo(t, dir, "generate", "./...")
	for _, resource := range []string{"user_resource", "order_resource", "blog_posts_resource"} {
		if _, err := os.Stat(filepath.Join(dir, "iridium", "resources", resource, "resource_iridium.go")); err != nil {
			t.Errorf("go generate wrote no aliases for %s: %v", resource, err)
		}
	}
	runGo(t, dir, "vet", "./...")
	runGo(t, dir, "test", "-count=1", "./...")
}

// fill replaces old with new in a generated file, failing if old isn't there.
func fill(t *testing.T, path, old, new string) {
	t.Helper()
	generated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), old) {
		t.Fatalf("%s has no %q to fill:\n%s", path, old, generated)
	}
	writeFile(t, path, strings.Replace(string(generated), old, new, 1))
}

// The model has to be an importable struct the command can find.
func TestMakeResourceChecksTheModel(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n")
	writeFile(t, filepath.Join(dir, "models", "user.go"), userModel)
	writeFile(t, filepath.Join(dir, "main.go"), "package main\n\ntype Account struct{ ID uint }\n\nfunc main() {}\n")
	for _, args := range [][]string{
		{"Customer"},                      // no models/customer.go
		{"Account", "models/user.go"},     // no such struct in the file
		{"Account", "main.go", "account"}, // package main can't be imported
	} {
		if err := executeMakeResource(t, args...); err == nil {
			t.Errorf("make:resource %q succeeded", args)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "iridium")); err == nil {
		t.Error("make:resource wrote files for a model it could not use")
	}
}

// make:resource wrote to ./iridium/resources even after init put the panel
// somewhere else; --dir names the directory init was given.
func TestMakeResourceWritesUnderTheGivenDir(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.27.2\n")
	writeFile(t, filepath.Join(dir, "models", "user.go"), userModel)
	if err := executeMakeResource(t, "User", "--dir", "internal/admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "internal", "admin", "resources", "user_resource", "resource.go")); err != nil {
		t.Errorf("make:resource --dir internal/admin wrote no resource there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "iridium")); err == nil {
		t.Error("make:resource --dir internal/admin still wrote under ./iridium")
	}
}
