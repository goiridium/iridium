package table_test

import (
	stdcontext "context"
	"database/sql"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/column/columns/config"
	"github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/network/wrapper"
)

type boolRow struct {
	ID        uint
	Published bool
	Reviewed  *bool
	Archived  sql.NullBool
	Unset     *bool
	Note      string
}

// boolTable renders one row's table in locale.
func boolTable(t *testing.T, locale, path string, build func(*table.TableDefinition[boolRow])) string {
	t.Helper()
	reviewed := false
	row := boolRow{ID: 1, Published: true, Reviewed: &reviewed, Archived: sql.NullBool{Bool: true, Valid: true}, Note: "true"}
	return localizedTable(t, locale, path, []boolRow{row}, build)
}

// localizedTable answers path of a table of rows, at /posts, in locale.
func localizedTable[T core.Model](t *testing.T, locale, path string, rows []T, build func(*table.TableDefinition[T])) string {
	t.Helper()
	defaults.RegisterDefaultViews()
	definition := table.New[T](slicedriver.New(&rows, nil)).ID("posts")
	build(definition)
	mux := http.NewServeMux()
	table.NewTableResolvable("/posts", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.Locale, locale))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	return responseBody(t, recorder)
}

// A bool read "true" or "false" in a text or badge column, whatever the
// reader's language. It is the word in that language now, while a callback
// still gets the stored value, and a column whose State maps the value shows
// what State returns.
func TestABoolReadsAsAWordInTheReadersLanguage(t *testing.T) {
	build := func(definition *table.TableDefinition[boolRow]) {
		definition.Columns(
			columns.NewText[boolRow]("Published").ClickToCopy(),
			columns.NewText[boolRow]("Reviewed").Prefix("(").Suffix(")"),
			columns.NewBadge[boolRow]("Archived").ClickToCopy().
				VariantFn(func(ctx *ctxdriver.TableCell[boolRow]) (config.BadgeVariant, error) {
					if ctx.Value == "true" {
						return config.BadgeSuccess, nil
					}
					return config.BadgeDestructive, nil
				}),
			columns.NewText[boolRow]("Unset").Placeholder("not set"),
			columns.NewText[boolRow]("Note"),
		)
	}
	for locale, want := range map[string]map[string][]string{
		"fr": {
			"Published": {">vrai<", `data-copy-value="vrai"`},
			"Reviewed":  {">(faux)<"},
			"Archived":  {">vrai<", `data-copy-value="vrai"`, "ir-badge-success"},
			"Unset":     {">not set<"},
			"Note":      {">true<"},
		},
		"en": {
			"Published": {">true<", `data-copy-value="true"`},
			"Reviewed":  {">(false)<"},
			"Archived":  {">true<", "ir-badge-success"},
		},
	} {
		body := boolTable(t, locale, "/posts/table/data", build)
		for key, texts := range want {
			cell := strings.Join(strings.Fields(cellMarkup(t, body, key)), " ")
			for _, text := range texts {
				if !strings.Contains(strings.ReplaceAll(strings.ReplaceAll(cell, "> ", ">"), " <", "<"), text) {
					t.Errorf("%s: the %s cell should have %s, got %s", locale, key, text, cell)
				}
			}
		}
	}

	body := boolTable(t, "fr", "/posts/table/data", func(definition *table.TableDefinition[boolRow]) {
		definition.Columns(
			columns.NewText[boolRow]("Published").StateFn(func(value string, _ *ctxdriver.TableCell[boolRow]) (string, error) {
				return "state " + value, nil
			}),
			columns.NewBadge[boolRow]("Archived").StateFn(func(value string, _ *ctxdriver.TableCell[boolRow]) (string, error) {
				return value, nil
			}),
		)
	})
	if cell := cellMarkup(t, body, "Published"); !strings.Contains(cell, "state true") {
		t.Errorf("a State callback should get the stored value and decide the text, got %s", cell)
	}
	if cell := cellMarkup(t, body, "Archived"); !strings.Contains(cell, ">true<") {
		t.Errorf("a badge should show what its State returns, got %s", cell)
	}
}

// The chip of a switch filter, "Published: true", is in the reader's language
// too. The filter still applies the stored value.
func TestASwitchFiltersChipReadsAsAWordInTheReadersLanguage(t *testing.T) {
	body := boolTable(t, "fr", "/posts/table?filter[Published]=true", func(definition *table.TableDefinition[boolRow]) {
		definition.
			Columns(columns.NewText[boolRow]("Note")).
			Filters(filters.NewSwitch[boolRow]("Published"))
	})
	match := regexp.MustCompile(`data-table-config="([^"]*)"`).FindStringSubmatch(body)
	if match == nil {
		t.Fatal("the table rendered no config")
	}
	var tableConfig struct {
		FilterLabels map[string]map[string]string `json:"filterLabels"`
	}
	if err := json.Unmarshal([]byte(html.UnescapeString(match[1])), &tableConfig); err != nil {
		t.Fatal(err)
	}
	labels := tableConfig.FilterLabels["Published"]
	for value, want := range map[string]string{"true": "vrai", "1": "vrai", "false": "faux"} {
		if labels[value] != want {
			t.Errorf("the chip shows %q as %q, want %q", value, labels[value], want)
		}
	}
}
