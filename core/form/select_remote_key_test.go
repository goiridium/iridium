package form_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

type remoteOwnerModel struct {
	ID    uint
	Owner string
}

type remoteOwnerSelect = fields.SelectResolvable[remoteOwnerModel]

// The current tenant's users: the search shows the first page, "7" is further
// down, "99" belongs to another tenant.
var tenantUsers = map[string]string{"1": "Alice", "7": "Grace"}

func tenantLookup(_ *ctxform.Field[remoteOwnerModel], key string) (string, error) {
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
				return s.ValidateKey(func(_ *ctxform.Field[remoteOwnerModel], key string) bool { return tenantUsers[key] != "" })
			},
			key: "7", saved: true,
		},
		"key ValidateKey rejects": {
			configure: func(s *remoteOwnerSelect) *remoteOwnerSelect {
				return s.ValidateKey(func(_ *ctxform.Field[remoteOwnerModel], key string) bool { return tenantUsers[key] != "" })
			},
			key: "99", saved: false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[remoteOwnerModel]()
			viewdefaults.RegisterDefaultViews()

			owner := fields.NewSelect[remoteOwnerModel]("Owner").
				SearchResultsUsing(func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
					return []collections.Pair[string, string]{{Key: "1", Value: "Alice"}}, nil
				})
			rows := []remoteOwnerModel{}
			definition := form.New[remoteOwnerModel](slicedriver.New(&rows, nil)).
				ID("remote-owner").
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

// A remote select whose first options can't be looked up renders with its
// current value, and the failure was only logged: the app's ErrorReporter
// gets it.
func TestAFailedLookupOfTheFirstOptionsIsReported(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[remoteOwnerModel]()
	viewdefaults.RegisterDefaultViews()
	var reported []error
	apptest.Config().ErrorReporter = func(_ *http.Request, err error) { reported = append(reported, err) }

	down := errors.New("directory unavailable")
	definition := form.New[remoteOwnerModel](nil).
		ID("directory").
		Operation("create").
		Schema(fields.NewSelect[remoteOwnerModel]("Owner").
			SearchResultsUsing(func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error) { return nil, down }))
	renderStatefulFormRequest(t, form.NewFormResolvable("directory", definition), httptest.NewRequest(http.MethodGet, "/directory/form", nil))
	if len(reported) == 0 || !errors.Is(reported[0], down) || !strings.Contains(reported[0].Error(), "Owner") {
		t.Errorf("reported %v, want the lookup's failure and the select's name", reported)
	}
}
