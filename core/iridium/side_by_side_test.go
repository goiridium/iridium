package iridium

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/sessionguard"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/goiridium/iridium/network/sse"
)

// Two apps in one process keep their state apart: the requests and jobs of
// each see its own config, locale, sessions, broker and notification centre.
// They are built and serve at once here, so the race detector sees any state
// they share; NewApp kept the app it built in a package variable.
func TestTwoAppsServeSideBySide(t *testing.T) {
	const rounds = 10
	member := officeUser{id: "7"}
	type site struct {
		name, locale string
		app          *IridiumApp
		mux          *http.ServeMux
		records      []*notification.Record
	}
	build := func(name, locale string, keys byte) *site {
		s := &site{name: name, locale: locale, mux: http.NewServeMux()}
		cfg := config.New()
		cfg.AppName = name
		cfg.AppEnv = config.EnvTest
		cfg.AppLocale = locale
		cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{keys}, 32))
		cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{keys + 1}, 32))
		cfg.Guard = sessionguard.New(testauth.Users{member})
		centre := notification.NewPersistedCentre(slicestore.New(&s.records, nil), func() *notification.Record {
			return &notification.Record{}
		})
		// build runs on its own goroutine, where a test can't stop itself:
		// it reports and the test stops once both are built.
		app, err := NewApp(cfg)
		if err != nil {
			t.Errorf("NewApp: %v", err)
			return nil
		}
		s.app = app.
			PersistedNotifications(centre).
			RegisterPanels(panel.New(s.mux).ID("admin").Path("admin").PanelItems(
				resource.New[struct{}]("Docs").Pages(pages.NewCustomPanelPage("Guide", "/guide")),
			)).
			Initialize(s.mux)
		return s
	}
	sites := make([]*site, 2)
	var built sync.WaitGroup
	for i, spec := range []struct {
		name, locale string
		keys         byte
	}{{"North office", "fr", 0x31}, {"South office", "de", 0x51}} {
		built.Go(func() { sites[i] = build(spec.name, spec.locale, spec.keys) })
	}
	built.Wait()
	if t.Failed() {
		t.FailNow()
	}
	for _, s := range sites {
		t.Cleanup(s.app.Broker().Close)
	}

	t.Run("at once", func(t *testing.T) {
		for i, s := range sites {
			other := sites[1-i]
			t.Run(s.name, func(t *testing.T) {
				t.Parallel()
				for range rounds {
					response := httptest.NewRecorder()
					s.mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/admin/docs/guide", nil))
					if body := response.Body.String(); response.Code != http.StatusOK || !strings.Contains(body, s.name) || strings.Contains(body, other.name) {
						t.Fatalf("a page of %s: %d, want one named for its own app", s.name, response.Code)
					}

					cookie := signIn(t, s.app, member)
					if got := whoIs(s.app, cookie); got != member.id {
						t.Fatalf("%s's own session signs in %q", s.name, got)
					}
					if got := whoIs(other.app, cookie); got != "" {
						t.Fatalf("%s's session signs %q in to %s", s.name, got, other.name)
					}

					ctx := s.app.Context(context.Background())
					if config.From(ctx) != s.app.Config || sse.From(ctx) != s.app.Broker() {
						t.Fatalf("%s's Context carries another app", s.name)
					}
					if got := i18n.DefaultLocale(ctx); got != s.locale {
						t.Fatalf("%s's default locale is %q, want %q", s.name, got, s.locale)
					}
					if err := notification.New("Shift swapped").Persist(ctx, member); err != nil {
						t.Fatal(err)
					}
				}
			})
		}
	})

	for _, s := range sites {
		if len(s.records) != rounds {
			t.Errorf("%s's centre holds %d notifications, want its own %d", s.name, len(s.records), rounds)
		}
	}
}
