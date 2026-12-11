package iridium

import (
	"bytes"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
)

type centreTestUser struct{ id string }

func (u centreTestUser) GetID() string { return u.id }

// The persisted centre was one package variable, which the app that set one
// last replaced, so what one app persisted went to another's store. Each
// app's requests and Context carry its own centre.
func TestEachAppPersistsToItsOwnCentre(t *testing.T) {
	previousApp := App
	t.Cleanup(func() { App = previousApp })
	newApp := func(records *[]*notification.Record) *IridiumApp {
		app := NewApp(keyedConfig())
		t.Cleanup(app.Broker().Close)
		if records != nil {
			app.PersistedNotifications(notification.NewPersistedCentre(slicestore.New(records, nil), func() *notification.Record {
				return &notification.Record{}
			}))
		}
		return app
	}
	var northRecords, southRecords []*notification.Record
	north, south := newApp(&northRecords), newApp(&southRecords)
	recipient := centreTestUser{id: "7"}

	if err := notification.New("For north").Persist(north.Context(t.Context()), recipient); err != nil {
		t.Fatal(err)
	}
	if err := notification.New("For south").Persist(south.Context(t.Context()), recipient); err != nil {
		t.Fatal(err)
	}
	inRequest := north.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := notification.New("From a request").Persist(r.Context(), recipient); err != nil {
			t.Error(err)
		}
	}))
	inRequest.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	if len(northRecords) != 2 || northRecords[0].Title != "For north" || northRecords[1].Title != "From a request" {
		t.Fatalf("north's centre holds %d records, want its own two", len(northRecords))
	}
	if len(southRecords) != 1 || southRecords[0].Title != "For south" {
		t.Fatalf("south's centre holds %d records, want its own one", len(southRecords))
	}
	if err := notification.New("Nowhere").Persist(newApp(nil).Context(t.Context()), recipient); !errors.Is(err, notification.ErrPersistedNotificationsDisabled) {
		t.Fatalf("an app without a centre: %v, want ErrPersistedNotificationsDisabled", err)
	}
}

func keyedConfig() *config.IridiumConfig {
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 64))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	return cfg
}
