package form_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type remoteOwnerModel struct {
	ID    uint
	Owner string
}

type remoteOwnerSelect = components.SelectResolvable[remoteOwnerModel, string]

// The current tenant's users: the search shows the first page, "7" is further
// down, "99" belongs to another tenant.
var tenantUsers = map[string]string{"1": "Alice", "7": "Grace"}

func tenantLookup(_ *ctxForm.Field[remoteOwnerModel], key string) (string, error) {
	if label, ok := tenantUsers[key]; ok {
		return label, nil
	}
	return "", errors.New("no such user")
}

// A remote-search select saved whatever key the request carried: its only
// options are the first search results, so no option rule applied, and a
// forged key (another tenant's user) was stored. A key is now accepted when
// it is among the first results, when OptionLabelFromValue knows it, or when
// ValidateKey accepts it.
func TestRemoteSearchSelectRejectsUnknownKeys(t *testing.T) {
	for name, tc := range map[string]struct {
		configure func(*remoteOwnerSelect) *remoteOwnerSelect
		key       string
		saved     bool
	}{
		"key among the first results": {
			configure: func(s *remoteOwnerSelect) *remoteOwnerSelect { return s },
			key:       "1", saved: true,
		},
		"key the lookup knows": {
			configure: func(s *remoteOwnerSelect) *remoteOwnerSelect { return s.OptionLabelFromValue(tenantLookup) },
			key:       "7", saved: true,
		},
		"key the lookup rejects": {
			configure: func(s *remoteOwnerSelect) *remoteOwnerSelect { return s.OptionLabelFromValue(tenantLookup) },
			key:       "99", saved: false,
		},
		"key outside the results without a lookup": {
			configure: func(s *remoteOwnerSelect) *remoteOwnerSelect { return s },
			key:       "99", saved: false,
		},
		"key ValidateKey accepts": {
			configure: func(s *remoteOwnerSelect) *remoteOwnerSelect {
				return s.ValidateKey(func(_ *ctxForm.Field[remoteOwnerModel], key string) bool { return tenantUsers[key] != "" })
			},
			key: "7", saved: true,
		},
		"key ValidateKey rejects": {
			configure: func(s *remoteOwnerSelect) *remoteOwnerSelect {
				return s.ValidateKey(func(_ *ctxForm.Field[remoteOwnerModel], key string) bool { return tenantUsers[key] != "" })
			},
			key: "99", saved: false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[remoteOwnerModel]()
			viewdefaults.RegisterDefaultViews()

			owner := components.NewSelectResolvable[remoteOwnerModel, string]("Owner").
				SearchResultsUsing(func(*ctxForm.SelectSearch) ([]collections.Pair[string, string], error) {
					return []collections.Pair[string, string]{{Key: "1", Value: "Alice"}}, nil
				})
			rows := []remoteOwnerModel{}
			definition := form.NewForm[remoteOwnerModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("remote-owner").
				Operation("create").
				Schema(tc.configure(owner))
			resolvable := form.NewFormResolvable("remote-owner", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/remote-owner/form", nil))
			request := statefulFormRequest[remoteOwnerModel](t, http.MethodPost, "/remote-owner/form/action?feid=remote-owner", checkpoint, cookies, "",
				url.Values{"Owner": {tc.key}}, []string{"Owner"}, nil)
			request.Header.Set("HX-Request", "true")
			request.Header.Set("HX-Current-URL", "/remote-owner/create")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)

			if tc.saved {
				if response.Code != http.StatusOK || len(rows) != 1 || rows[0].Owner != tc.key {
					t.Fatalf("key %q: status %d, rows %+v, want it saved", tc.key, response.Code, rows)
				}
				return
			}
			if len(rows) != 0 || response.Code != http.StatusUnprocessableEntity {
				t.Fatalf("key %q: status %d, rows %+v, want a validation failure and nothing saved", tc.key, response.Code, rows)
			}
		})
	}
}
