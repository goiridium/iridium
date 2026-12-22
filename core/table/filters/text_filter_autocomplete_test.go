package filters_test

import (
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/request"
)

func TestATextFiltersAutocompleteTakesTokens(t *testing.T) {
	ctx := ctxdriver.NewColumnContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(), request.TableRequest{})
	for want, filter := range map[string]*filters.TextFilterResolvable[FilterModel]{
		"off":   filters.NewText[FilterModel]("Email"),
		"on":    filters.NewText[FilterModel]("Email").Autocomplete(),
		"email": filters.NewText[FilterModel]("Email").Autocomplete("email"),
	} {
		if got := filter.Resolve(ctx).(*filters.TextFilterConcrete[FilterModel]).GetAutocomplete(); got != want {
			t.Errorf("the filter's autocomplete is %q, want %q", got, want)
		}
	}
	if got := filters.NewTextFilterConcrete[FilterModel]("Email").Autocomplete("email").GetAutocomplete(); got != "email" {
		t.Errorf("the concrete filter's autocomplete is %q, want email", got)
	}
}
