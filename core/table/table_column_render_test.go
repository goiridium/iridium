package table_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	badgeconfig "github.com/goiridium/iridium/core/table/column/columns/config"
	"github.com/goiridium/iridium/network/wrapper"
)

type renderedTableModel struct {
	ID     uint
	Status string
}

// serveTable registers the table's routes on a fresh mux and returns the
// response to a GET of url.
func serveTable(t *testing.T, definition *table.TableDefinition[renderedTableModel], url string) *httptest.ResponseRecorder {
	t.Helper()
	defaults.RegisterDefaultViews()
	mux := http.NewServeMux()
	table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, url, nil))
	return recorder
}

func responseBody(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	body, err := io.ReadAll(recorder.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body %s", recorder.Code, body)
	}
	return string(body)
}

// cellMarkup returns the <td> rendered for the column key in the first row.
func cellMarkup(t *testing.T, body, key string) string {
	t.Helper()
	cell := regexp.MustCompile(`<td [^>]*data-col-key="` + regexp.QuoteMeta(key) + `"`).FindStringIndex(body)
	if cell == nil {
		t.Fatalf("no %s cell in %s", key, body)
	}
	start := cell[0]
	end := strings.Index(body[start:], "</td>")
	if end < 0 {
		t.Fatalf("unterminated %s cell in %s", key, body)
	}
	return body[start : start+end]
}

// Badge columns resolve their variant, colour and icons per cell. They used
// to be dropped on the way to the rendered cell, so every badge rendered with
// the default primary style whatever the column configured.
func TestBadgeColumnRendersConfiguredVariantColourAndIcons(t *testing.T) {
	rows := []renderedTableModel{{ID: 1, Status: "failed"}, {ID: 2, Status: "ok"}}
	definition := table.New[renderedTableModel](slicedriver.New(&rows, nil)).
		ID("events").
		Columns(columns.NewBadge[renderedTableModel]("Status").
			VariantFn(func(ctx *ctxdriver.TableCell[renderedTableModel]) (badgeconfig.BadgeVariant, error) {
				if ctx.Model.Status == "failed" {
					return badgeconfig.BadgeDestructive, nil
				}
				return badgeconfig.BadgeSecondary, nil
			}).
			CustomColorFn(func(ctx *ctxdriver.TableCell[renderedTableModel]) (string, error) {
				if ctx.Model.Status == "failed" {
					return "#1e3a8a", nil
				}
				return "", nil
			}).
			PrefixIcon(icons.Circle))

	body := responseBody(t, serveTable(t, definition, "/events/table/data"))

	rowsMarkup := strings.Split(body, `data-row-id="`)
	if len(rowsMarkup) < 3 {
		t.Fatalf("expected two rows, got %s", body)
	}
	failed := cellMarkup(t, rowsMarkup[1], "Status")
	ok := cellMarkup(t, rowsMarkup[2], "Status")

	if !strings.Contains(failed, `class="ir-badge-destructive"`) {
		t.Fatalf("failed badge lost its variant: %s", failed)
	}
	if !strings.Contains(failed, `style="background-color: #1e3a8a; border-color: #1e3a8a; color: #FFFFFF;"`) {
		t.Fatalf("failed badge lost its custom colour: %s", failed)
	}
	if !strings.Contains(failed, "<svg") {
		t.Fatalf("failed badge lost its prefix icon: %s", failed)
	}
	if !strings.Contains(ok, `class="ir-badge-secondary"`) || strings.Contains(ok, "style=") {
		t.Fatalf("ok badge should use the secondary variant without a custom colour: %s", ok)
	}
}
