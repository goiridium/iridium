package table

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/internal/registry"
)

type keyedOrder struct {
	ID     string
	Number int
}

// A record whose key is empty, as a uuid key saved before anything filled it
// in, failed the whole table: its row's link to its record page can't be
// built. That row is now shown without a link, and the others keep theirs. So
// is a row whose key is "..", which a URL can't hold as a segment.
func TestRowWithoutKeyIsShownWithoutLink(t *testing.T) {
	rows := []keyedOrder{{ID: "", Number: 1001}, {ID: "7d3f7a52", Number: 1002}, {ID: "..", Number: 1003}}
	definition := New[keyedOrder](slicedriver.New(&rows, nil)).
		ID("orders").
		ClickRecordPage(tableRecordPageTarget{pattern: "/orders/{id}", recordParam: "id"})
	request := httptest.NewRequest(http.MethodGet, "/orders", nil)
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))

	instance, err := registry.ResolveConcreteWithRequest[*TableResolvable[keyedOrder], *TableInstance, *ctxdriver.Column](
		httptest.NewRecorder(),
		request,
		resolvers.TableResolverList,
		NewTableResolvable("/orders", definition),
	)
	if err != nil {
		t.Fatalf("resolve table: %v", err)
	}
	links := map[int]string{}
	for _, row := range instance.TableRowInstances {
		links[row.Model.(keyedOrder).Number] = row.ClickURL
	}
	if len(links) != 3 || links[1001] != "" || links[1002] != "/admin/orders/7d3f7a52" || links[1003] != "" {
		t.Fatalf("row links = %v, want every row, and only the one with a key a URL can hold linked", links)
	}
}

// codedCountry has the methods that read and write its key, in a field that
// isn't named ID.
type codedCountry struct{ Code string }

func (c codedCountry) GetID() string    { return c.Code }
func (c *codedCountry) SetID(id string) { c.Code = id }

// A table refuses a model without an ID field as the app starts. The message
// says that the methods don't stand in for the field, and how the key keeps
// its name in the database.
func TestATableSaysHowToGiveItsModelAnID(t *testing.T) {
	defer func() {
		message := fmt.Sprint(recover())
		for _, want := range []string{`"codedCountry" has no exported ID field`, "ID string `gorm:\"primaryKey;column:code\"`", "core.IDAware"} {
			if !strings.Contains(message, want) {
				t.Errorf("the message should have %q, got %q", want, message)
			}
		}
	}()
	NewTableResolvable("/countries", New[codedCountry](slicedriver.New(&[]codedCountry{}, nil)))
}
