// E2E test server - serves the basic_app integration panel on port 18787, or
// on E2E_PORT when set. Each Playwright worker starts its own copy on its own
// port and E2E_FILES_ROOT, so workers never share a database or stored files.
// Used exclusively by Playwright tests. Not for production.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing/fstest"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views/defaults/hooks"
	iridiumconfig "github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/asset"
	"github.com/goiridium/iridium/core/auth/sessionguard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/network/sse"
	"github.com/goiridium/iridium/test/e2e/server/resources"
	"gorm.io/gorm"
)

const defaultPort = "18787"

const e2eFavicon = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><circle cx="8" cy="8" r="7" fill="#64748b"/></svg>`

func main() {
	// Silence debug logs so Playwright's webServer stdout check works cleanly
	logger.SetLevel(iridiumconfig.LogLevelError)

	mux := http.NewServeMux()

	db := resources.InitDB()

	cfg := iridiumconfig.New()
	cfg.AppName = "Iridium E2E"
	// Test-only keys - never use in production
	cfg.AppKey = "dGVzdC1hcHAta2V5LWZvci11bml0LXRlc3Rpbmctb25seS10ZXN0aW5n"
	cfg.AppEncryptionKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	cfg.AppEnv = iridiumconfig.EnvTest
	// E2E_CSP_MODE=off serves the regular Alpine build, without a policy, to
	// check something by hand; the specs expect CSPMode.
	cfg.CSPMode = os.Getenv("E2E_CSP_MODE") != "off"
	cfg.Guard = e2eGuard{members: sessionguard.New(newMembers())}
	testFilesRoot := os.Getenv("E2E_FILES_ROOT")
	if testFilesRoot == "" {
		testFilesRoot = filepath.Join(os.TempDir(), "iridium-e2e-files")
	}
	if err := os.RemoveAll(testFilesRoot); err != nil {
		log.Fatal(err)
	}
	cfg.RootFileStoragePath = filepath.Join(testFilesRoot, "storage")
	cfg.RootFileTempStoragePath = filepath.Join(testFilesRoot, "tmp")

	// Without a favicon the browser's /favicon.ico request answers 404 and
	// logs a console error, which the specs that collect console errors see.
	asset.Favicon(fstest.MapFS{"favicon.svg": &fstest.MapFile{Data: []byte(e2eFavicon)}}, "favicon.svg")

	if err := resources.SeedAlbums(testFilesRoot); err != nil {
		log.Fatal(err)
	}

	persistedRecords := make([]*notification.Record, 0)
	persistedCentre := notification.NewPersistedCentre(slicestore.New(&persistedRecords, nil), func() *notification.Record {
		return &notification.Record{}
	})

	app, err := iridium.NewApp(cfg)
	if err != nil {
		log.Fatal(err)
	}
	app.
		PersistedNotifications(persistedCentre).
		RegisterPanels(newTestPanel(mux, db), newModernPanel(mux, db), newMembersPanel(mux), newBarPanel(mux)).
		Initialize(mux)

	// Example: register custom view hooks.
	// NewApp registers all hooks with NopComponent (renders nothing),
	// so any RegisterStaticView call after it will override the default.
	//
	// In a real app these would be proper templ components defined in a .templ file.
	// Here we use templ.ComponentFunc so no code generation step is required.

	// Page-level header - spans the full body, outside the sidebar layout.
	bootstrap.RegisterStaticView(hooks.RootTop, templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<header style="background:#1e293b;color:#e2e8f0;padding:.75rem 1.5rem;font-size:.875rem;border-bottom:1px solid #334155;">Custom Page Header</header>`)
		return err
	}))

	// Page-level footer - spans the full body, outside the sidebar layout.
	bootstrap.RegisterStaticView(hooks.RootBottom, templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<footer style="background:#1e293b;color:#94a3b8;padding:.75rem 1.5rem;font-size:.75rem;border-top:1px solid #334155;text-align:center;">Custom Page Footer</footer>`)
		return err
	}))

	// Content-area header - sits at the top of the main content section, inside the sidebar layout.
	bootstrap.RegisterStaticView(hooks.ContentTop, templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<div style="padding:.5rem 1rem;background:#0f172a;color:#94a3b8;font-size:.75rem;border-bottom:1px solid #1e293b;">Content Area Header</div>`)
		return err
	}))

	// Content-area footer - sits at the bottom of the main content section, inside the sidebar layout.
	bootstrap.RegisterStaticView(hooks.ContentBottom, templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, `<div style="padding:.5rem 1rem;background:#0f172a;color:#94a3b8;font-size:.75rem;border-top:1px solid #1e293b;">Content Area Footer</div>`)
		return err
	}))

	// Test-only helper: POST /e2e/notify?type=success&title=Hello&description=World
	// Reads the ir-anon-id session cookie and dispatches an SSE notification to
	// that anonymous session so Playwright can verify the toast UI.
	mux.HandleFunc("POST /e2e/notify", handleTestNotify)
	// Test-only helper: POST /e2e/reset restores the seeded cities, album and
	// notes, and clears persisted notifications. The Playwright fixture calls
	// it before every test so no spec depends on what an earlier one changed.
	// ?logo=<file id> also points city 1's Logo at a stored file the test has
	// written, and ?founded= and ?inspected= (RFC 3339 times) set city 1's
	// Founded and Inspected.
	mux.HandleFunc("POST /e2e/reset", func(w http.ResponseWriter, r *http.Request) {
		if err := resources.SeedCities(db); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := resources.SeedAlbums(testFilesRoot); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := resources.ResetEntries(db); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if logo := r.URL.Query().Get("logo"); logo != "" {
			if err := db.Model(&resources.City{}).Where("id = ?", 1).Update("logo", logo).Error; err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		for _, column := range []string{"founded", "inspected"} {
			value := r.URL.Query().Get(column)
			if value == "" {
				continue
			}
			at, err := time.Parse(time.RFC3339Nano, value)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err := db.Model(&resources.City{}).Where("id = ?", 1).Update(column, at).Error; err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		if err := persistedCentre.DeleteAll(r.Context(), "1"); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		resources.ResetNotes()
		cfg.NotificationPosition = notification.TopRight
		e2eUserPosition.Store("")
		w.WriteHeader(http.StatusNoContent)
	})
	// Test-only helper: GET /e2e/city?id=1 answers the city as stored, so a
	// spec can check what a save wrote (times in UTC, RFC 3339).
	mux.HandleFunc("GET /e2e/city", func(w http.ResponseWriter, r *http.Request) {
		var city resources.City
		if err := db.First(&city, r.URL.Query().Get("id")).Error; err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"name":      city.Name,
			"founded":   city.Founded.UTC().Format(time.RFC3339Nano),
			"inspected": city.Inspected.UTC().Format(time.RFC3339Nano),
		})
	})
	// Test-only helper: GET /e2e/album answers the album as stored.
	mux.HandleFunc("GET /e2e/album", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resources.StoredAlbum())
	})
	// Test-only helper: POST /e2e/notification-position?position=bottom sets
	// the app's default toast position until the next /e2e/reset, as an
	// app's config would at boot.
	mux.HandleFunc("POST /e2e/notification-position", func(w http.ResponseWriter, r *http.Request) {
		cfg.NotificationPosition = notification.NotificationPosition(r.URL.Query().Get("position"))
		w.WriteHeader(http.StatusNoContent)
	})
	// Test-only helper: POST /e2e/user-notification-position?position=bottom
	// stores where the signed-in user wants toasts until the next /e2e/reset,
	// as an app's settings page would; &sync=true also tells their open pages.
	mux.HandleFunc("POST /e2e/user-notification-position", func(w http.ResponseWriter, r *http.Request) {
		e2eUserPosition.Store(r.URL.Query().Get("position"))
		if r.URL.Query().Get("sync") == "true" {
			notification.SyncDefaultPosition(r.Context(), e2eUser{id: "1"})
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("GET /e2e/bad-request", middleware.ErrorPages(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	})))
	mux.HandleFunc("POST /e2e/persisted-notifications", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("reset") == "true" {
			if err := persistedCentre.DeleteAll(r.Context(), "1"); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		title := r.URL.Query().Get("title")
		if title == "" {
			title = "Persisted notification"
		}
		if err := notification.New(title).Description(r.URL.Query().Get("description")).Persist(r.Context(), e2eUser{id: "1"}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// Test-only helper: POST /e2e/city-region?id=1&region=X&feid=<table>
	// moves a city to another region, as another user's edit would, and
	// tells the live table over SSE, as an app does when its data changes.
	mux.HandleFunc("POST /e2e/city-region", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if err := db.Model(&resources.City{}).Where("id = ?", query.Get("id")).Update("region", query.Get("region")).Error; err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if feID := query.Get("feid"); feID != "" {
			sse.From(r.Context()).UpdateByFEID(feID)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// Test-only helper: POST /e2e/entries?remove=11-15&feid=<table> removes
	// the entries ranked 11 to 15, and ?insert-after=10&count=3 adds three
	// after the tenth, as another user's edits would. It tells the live table
	// over SSE; /e2e/reset seeds the entries again.
	mux.HandleFunc("POST /e2e/entries", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		var err error
		if span := query.Get("remove"); span != "" {
			from, through, found := strings.Cut(span, "-")
			if !found {
				through = from
			}
			first, errFrom := strconv.ParseFloat(from, 64)
			last, errThrough := strconv.ParseFloat(through, 64)
			if errFrom != nil || errThrough != nil {
				http.Error(w, "remove takes a rank or a span of ranks", http.StatusBadRequest)
				return
			}
			err = resources.RemoveEntries(db, first, last)
		}
		if after := query.Get("insert-after"); after != "" && err == nil {
			rank, errRank := strconv.ParseFloat(after, 64)
			count, errCount := strconv.Atoi(query.Get("count"))
			if errRank != nil || errCount != nil || count < 1 {
				http.Error(w, "insert-after takes a rank, and count a number", http.StatusBadRequest)
				return
			}
			err = resources.InsertEntries(db, rank, count)
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if feID := query.Get("feid"); feID != "" {
			sse.From(r.Context()).UpdateByFEID(feID)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /e2e/download", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="iridium-download.txt"`)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "Iridium HTMX download")
	})
	// Test-only helper: an HTML fragment carrying a script from another
	// origin, as if raw HTML had reached a response. htmx re-creates the
	// script when it swaps the fragment in; the page's policy must stop it.
	mux.HandleFunc("GET /e2e/script-fragment", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, `<p id="script-fragment">fragment</p><script src="http://127.0.0.2:18799/injected.js"></script>`)
	})

	// Every request is signed in as user 1 and the /e2e helpers take no
	// credentials, so the server must not be reachable from the network.
	port := os.Getenv("E2E_PORT")
	if port == "" {
		port = defaultPort
	}
	listeners, err := loopbackListeners(port)
	if err != nil {
		log.Fatal(err)
	}
	// Serving the mux itself, the program gives each request the app, as
	// Serve would, so its own /e2e handlers render and notify with the app's
	// settings.
	server := &http.Server{Handler: app.Middleware(mux)}
	fmt.Printf("E2E test server listening on http://localhost:%s\n", port)
	for _, listener := range listeners[1:] {
		go func() { log.Fatal(server.Serve(listener)) }()
	}
	log.Fatal(server.Serve(listeners[0]))
}

// loopbackListeners listens on port on the IPv4 loopback address and, when
// the machine has one, on the IPv6 loopback, which "localhost" may resolve to.
func loopbackListeners(port string) ([]net.Listener, error) {
	v4, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", port))
	if err != nil {
		return nil, err
	}
	listeners := []net.Listener{v4}
	if v6, err := net.Listen("tcp", net.JoinHostPort("::1", port)); err == nil {
		listeners = append(listeners, v6)
	}
	return listeners, nil
}

// handleTestNotify sends a notification directly to the anonymous SSE session
// identified by the ir-anon-id cookie.  Query params:
//
//	type        - success | danger | warning | info  (default: info)
//	title       - notification title (default: "Test Notification")
//	description - optional description
//	timeout     - timeout in ms (default: 30000 so Playwright has time to assert)
//	action      - "mark" adds a button that posts to the e2e-mark action
//	expired     - "1" makes that button one that can't be used any more
//	user        - sends it to this user's pages instead, whichever browser
func handleTestNotify(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	send := func(cmd notification.NotifySSE) { sse.From(r.Context()).SendToUser(q.Get("user"), "notify", cmd) }
	if q.Get("user") == "" {
		cookie, err := r.Cookie("ir-anon-id")
		if err != nil || cookie.Value == "" {
			http.Error(w, "ir-anon-id cookie not found", http.StatusBadRequest)
			return
		}
		send = func(cmd notification.NotifySSE) { sse.From(r.Context()).SendToSession(cookie.Value, "notify", cmd) }
	}

	title := q.Get("title")
	if title == "" {
		title = "Test Notification"
	}
	description := q.Get("description")
	timeoutMs := 30_000 // long timeout so Playwright can assert before it vanishes

	n := notification.New(title).Description(description).Timeout(time.Duration(timeoutMs) * time.Millisecond)
	if position := q.Get("position"); position != "" {
		n.Position(notification.NotificationPosition(position))
	}

	switch q.Get("type") {
	case "success":
		n.Success()
	case "danger":
		n.Danger()
	case "warning":
		n.Warning()
	default:
		n.Info()
	}

	cmd := notification.GenerateNotifyCmd(r.Context(), n)
	if action, ok := map[string]notification.IAction{"mark": e2eMarkAction, "hint": e2eHintAction}[q.Get("action")]; ok {
		// Resolve the button for user 1, whom every panel request is signed
		// in as, so its token is valid when the toast's button is clicked.
		invocation := notification.Invoke(action)
		if q.Get("expired") == "1" {
			invocation = invocation.ValidFor(time.Nanosecond)
		}
		n.Actions(invocation)
		signedIn := r.WithContext(context.WithValue(r.Context(), ctxkeys.User, user.IUser(e2eUser{id: "1"})))
		ctx := ctxbase.NewContext(signedIn, w)
		cmd = notification.GenerateNotifyCmdWithContext(&ctx, n)
	}
	if html := q.Get("html"); html != "" {
		// What an app's own toast view renders, with {nonce} where it would
		// write csp.HTMXNonce(ctx).
		cmd.HTML = strings.ReplaceAll(html, "{nonce}", cmd.Nonce)
	}
	send(cmd)
	w.WriteHeader(http.StatusNoContent)
}

// e2eMarkAction is the button /e2e/notify?action=mark puts on its toast. It
// names itself in a response header.
var e2eMarkAction = notification.Register(notification.NewAction[struct{}]("e2e-mark", func(ctx *ctxnotification.Action[struct{}]) error {
	ctx.GetWriter().Header().Set("X-Iridium-E2E-Action", "mark")
	return nil
}).Label("Mark"))

// e2eHintAction is a button with a tooltip, which is an Alpine component.
var e2eHintAction = notification.Register(notification.NewAction[struct{}]("e2e-hint", func(*ctxnotification.Action[struct{}]) error {
	return nil
}).Label("Hint").Tooltip("What this does"))

func newTestPanel(mux *http.ServeMux, db *gorm.DB) *panel.Panel {
	return panel.New(mux).
		ID("test").
		Path("test").
		NavStyle(panel.NavLeft).
		// The specs drive the traditional layout's top bar (collapser, theme and
		// position switchers, bell); the modern style is covered by test/js.
		SidebarStyle(panel.SidebarTraditional).
		// ?reveal gives top_bar_reveal.spec.ts a page whose top bar is collapsed.
		RevealTopBarFn(func(ctx *ctxbase.Context) (bool, error) {
			return ctx.GetRequest().URL.Query().Has("reveal"), nil
		}).
		PanelItems(resources.NewCityResource(db), resources.NewVenueResource(), resources.NewAlbumResource(), resources.NewRegionPage(), resources.NewEntryResource(db)).
		StandalonePages(resources.NewStandaloneContactPage(), resources.NewStandaloneNotesPage(), resources.NewStandaloneNotePage(), example.UserLoginPage()).
		Middleware(
			middleware.SecurityHeadersCSP,
			// Match production panels so concurrent and queued requests are
			// exercised against real CSRF enforcement.
			middleware.CSRF,
		).
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		)
}

// newModernPanel serves the cities at /modern with the default, modern
// sidebar, for modern_sidebar.spec.ts.
func newModernPanel(mux *http.ServeMux, db *gorm.DB) *panel.Panel {
	return panel.New(mux).
		ID("modern").
		Path("modern").
		NavStyle(panel.NavLeft).
		PanelItems(resources.NewCityResource(db), resources.NewRegionPage()).
		UserMenu(panel.NewUserMenu().Actions(
			panel.NewMenuAction("profile").
				Label("Profile").
				Shortcut("Alt+P").
				HideShortcut().
				Callback(func(ctx *ctxpanel.PanelMenu) error {
					ctx.GetWriter().Header().Set("X-Iridium-E2E-Shortcut", "profile")
					return nil
				}),
			panel.NewMenuAction("feedback").
				Label("Send feedback").
				ModalTitle("Send feedback").
				ModalForm(resources.NewFeedbackForm()),
		)).
		// One header action in the bottom row, one kept in sight above the
		// user menu.
		HeaderActions(
			panel.NewHeaderAction("modern-about").Ghost().Label("").Icon(icons.Info).Tooltip("About"),
			panel.NewHeaderAction("modern-guide").Ghost().Label("").Icon(icons.BookOpenText).Tooltip("Guide").Priority(),
		).
		Middleware(
			middleware.SecurityHeadersCSP,
			middleware.CSRF,
		).
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		)
}

// newBarPanel serves the regions at /bar under a top bar whose controls don't
// fit on a phone, for top_bar_layout.spec.ts. Each action answers with an
// X-Iridium-E2E-Bar header naming itself.
func newBarPanel(mux *http.ServeMux) *panel.Panel {
	action := func(name string) *actions.ActionResolvable[*ctxaction.Action, *ctxaction.Action, any] {
		return panel.NewHeaderAction(name).Callback(func(ctx *ctxaction.Action) error {
			ctx.GetWriter().Header().Set("X-Iridium-E2E-Bar", name)
			return nil
		})
	}
	return panel.New(mux).
		ID("bar").
		Path("bar").
		NavStyle(panel.NavLeft).
		SidebarStyle(panel.SidebarTraditional).
		// ?reveal collapses the bar until it's wanted.
		RevealTopBarFn(func(ctx *ctxbase.Context) (bool, error) {
			return ctx.GetRequest().URL.Query().Has("reveal"), nil
		}).
		PanelItems(resources.NewRegionPage()).
		HeaderActions(
			action("order").Label("New order").Icon(icons.Plus).Primary().Priority(),
			action("invite").Label("Invite").Icon(icons.UserPlus).Outline().Shortcut("I"),
			action("export").Label("Export everything").Icon(icons.Download).Outline().
				RequiresConfirmation().ConfirmationMessage("Export every region?"),
			action("reset").Label("Reset").Icon(icons.RotateCcw).Destructive(),
			action("help").Ghost().Label("").Icon(icons.Info).Tooltip("Help"),
		).
		Middleware(
			middleware.SecurityHeadersCSP,
			middleware.CSRF,
		).
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		)
}

type e2eUser struct{ id string }

func (u e2eUser) GetID() string { return u.id }

// e2eUserPosition is where the signed-in user wants toasts; empty means the
// app's default.
var e2eUserPosition atomic.Value

func (u e2eUser) GetNotificationPosition() notification.NotificationPosition {
	position, _ := e2eUserPosition.Load().(string)
	return notification.NotificationPosition(position)
}
