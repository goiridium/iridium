package filters_test

import (
	"maps"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

type sharedAttrsModel struct{ ID uint }

// A filter configured with static Attributes(...) handed that same map to
// every request's concrete filter, and Component() wrote its Alpine bindings
// into it. Two concurrent first renders of a table could therefore hit Go's
// fatal "concurrent map writes" and take down the whole process (not a
// recoverable panic). Rendering must leave the configured map untouched.
func TestFilterRenderDoesNotMutateConfiguredAttributes(t *testing.T) {
	cases := map[string]func(map[string]any) filters.ITableFilterResolvable[sharedAttrsModel]{
		"select": func(a map[string]any) filters.ITableFilterResolvable[sharedAttrsModel] {
			return filters.NewSelectFilterResolvable[sharedAttrsModel]("status").Attributes(a)
		},
		"switch": func(a map[string]any) filters.ITableFilterResolvable[sharedAttrsModel] {
			return filters.NewSwitchFilterResolvable[sharedAttrsModel]("active").Attributes(a)
		},
		"text": func(a map[string]any) filters.ITableFilterResolvable[sharedAttrsModel] {
			return filters.NewTextFilterResolvable[sharedAttrsModel]("name").Attributes(a)
		},
		"time": func(a map[string]any) filters.ITableFilterResolvable[sharedAttrsModel] {
			return filters.NewTimeFilterResolvable[sharedAttrsModel]("at").Attributes(a)
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			configured := map[string]any{"data-owner": "app"}
			want := maps.Clone(configured)
			resolvable := build(configured)

			var wg sync.WaitGroup
			for range 8 {
				wg.Go(func() {
					ctx := ctxDriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
					_ = resolvable.Resolve(ctx).Component()
				})
			}
			wg.Wait()

			if !maps.Equal(configured, want) {
				t.Fatalf("configured attributes were mutated by rendering: %v", configured)
			}
		})
	}
}
