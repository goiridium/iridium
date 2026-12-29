package table_test

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/column/columns/config"
)

type listRow struct {
	ID      uint
	Tags    []string
	Visits  []time.Time
	Amounts []float64
	Photos  []string
	None    []string
}

type listCell = ctxdriver.TableCell[listRow]

var listRows = []listRow{{
	ID:      1,
	Tags:    []string{"lighting", "", "sale", "furniture"},
	Visits:  []time.Time{time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC), time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)},
	Amounts: []float64{1.5, 1200},
	Photos:  []string{"/a.png", "/b.png"},
}}

var tagLabels = []collections.Pair[string, string]{
	collections.Option("lighting", "Lamps"),
	collections.Option("sale", "On sale"),
}

func listTable(t *testing.T, column table.IColumnResolvable[listRow]) string {
	t.Helper()
	return localizedTable(t, "en", "/posts/table/data", listRows, func(definition *table.TableDefinition[listRow]) {
		definition.Columns(column)
	})
}

// A text column on a field that holds a list shows every item, each as the
// column formats a value, and Limit cuts the whole text.
func TestATextColumnShowsEveryItemOfAList(t *testing.T) {
	text := columns.NewText[listRow]
	for name, c := range map[string]struct {
		column *columns.TextColumnResolvable[listRow]
		want   []string
	}{
		"as stored": {text("Tags"), []string{">lighting, sale, furniture<"}},
		"labels":    {text("Tags").Options(tagLabels).ClickToCopy(), []string{">Lamps, On sale, furniture<", `data-copy-value="Lamps, On sale, furniture"`}},
		"prefix":    {text("Tags").Prefix("#").Suffix("!"), []string{">#lighting!, #sale!, #furniture!<"}},
		"limit": {text("Tags").Limit(15).ClickToCopy(), []string{
			">lighting, sale…<", `title="lighting, sale, furniture"`, `data-copy-value="lighting, sale, furniture"`,
		}},
		"dates":           {text("Visits").Date(), []string{">9 Mar 2026, 10 Mar 2026<"}},
		"money":           {text("Amounts").Money("USD"), []string{">$1.50, $1,200.00<"}},
		"numbers":         {text("Amounts").Numeric(), []string{">1.5, 1,200<"}},
		"none":            {text("None").Placeholder("no tags"), []string{">no tags<"}},
		"none, labelled":  {text("None").Options([]collections.Pair[string, string]{collections.Option("", "Untagged")}), []string{">Untagged<"}},
		"a mapped answer": {text("Tags").State("sale").Options(tagLabels), []string{">On sale<"}},
	} {
		t.Run(name, func(t *testing.T) {
			wantCell(t, listTable(t, c.column), c.column.GetKey(), c.want...)
		})
	}
}

// A badge column shows a badge for each item, and its callbacks are asked
// about each item on its own.
func TestABadgeColumnShowsABadgeForEachItemOfAList(t *testing.T) {
	asked := []string{}
	body := listTable(t, columns.NewBadge[listRow]("Tags").Options(tagLabels).ClickToCopy().
		VariantFn(func(ctx *listCell) (config.BadgeVariant, error) {
			asked = append(asked, ctx.Value)
			if ctx.Value == "sale" {
				return config.BadgeDestructive, nil
			}
			return config.BadgeOutline, nil
		}).
		CustomColorFn(func(ctx *listCell) (string, error) {
			return map[string]string{"furniture": "#123456"}[ctx.Value], nil
		}))
	cell := strings.Join(strings.Fields(cellMarkup(t, body, "Tags")), " ")
	badges := regexp.MustCompile(`<span class="(ir-badge-[a-z]+)"( style="[^"]*#123456[^"]*")? ?> ?<span dir="auto">([^<]*)</span>`).FindAllStringSubmatch(cell, -1)
	want := [][]string{{"ir-badge-outline", "Lamps"}, {"ir-badge-destructive", "On sale"}, {"ir-badge-outline", "furniture"}}
	if len(badges) != len(want) {
		t.Fatalf("the cell should have a badge for each of 3 tags, got %d: %s", len(badges), cell)
	}
	for i, badge := range badges {
		if badge[1] != want[i][0] || badge[3] != want[i][1] || (badge[2] != "") != (i == 2) {
			t.Errorf("badge %d is %q, want %q, the last one coloured", i, badge[1:], want[i])
		}
	}
	if strings.Join(asked, "|") != "lighting|sale|furniture" {
		t.Errorf("the badges' variants were asked for %q, want each tag", asked)
	}
	if !strings.Contains(cell, `data-copy-value="Lamps, On sale, furniture"`) {
		t.Errorf("a click should copy every badge's text, got %s", cell)
	}
	if cell := cellMarkup(t, listTable(t, columns.NewBadge[listRow]("None")), "None"); strings.Contains(cell, "ir-badge") {
		t.Errorf("an empty list shows a badge: %s", cell)
	}
}

// An image column shows one image, a list's first.
func TestAnImageColumnShowsTheFirstItemOfAList(t *testing.T) {
	wantCell(t, listTable(t, columns.NewImage[listRow]("Photos")), "Photos", `src="/a.png"`)
}

// A StateFn gets a list's items as one text, and one by one in ctx.Values.
// StateFnAs reads them as a slice. Its answer is one text, whatever the field
// holds.
func TestAColumnsStateFnGetsEveryItemOfAList(t *testing.T) {
	var gotValue string
	var gotValues []string
	body := listTable(t, columns.NewText[listRow]("Tags").StateFn(func(value string, ctx *listCell) (string, error) {
		gotValue, gotValues = value, ctx.Values
		return strings.ToUpper(value), nil
	}))
	wantCell(t, body, "Tags", ">LIGHTING, SALE, FURNITURE<")
	if gotValue != "lighting, sale, furniture" || strings.Join(gotValues, "|") != "lighting||sale|furniture" {
		t.Errorf("StateFn got %q with the items %q", gotValue, gotValues)
	}

	wantCell(t, listTable(t, columns.NewText[listRow]("Tags").StateFnAs(func(tags []string, _ *listCell) (string, error) {
		return tags[len(tags)-1], nil
	})), "Tags", ">furniture<")
	wantCell(t, listTable(t, columns.NewText[listRow]("Visits").StateFnAs(func(visits []time.Time, _ *listCell) (string, error) {
		return visits[1].Sub(visits[0]).String(), nil
	})), "Visits", ">24h0m0s<")
	wantCell(t, listTable(t, columns.NewBadge[listRow]("Tags").StateFn(func(_ string, ctx *listCell) (string, error) {
		return ctx.Values[0] + " and more", nil
	})), "Tags", ">lighting and more<")
}

// The callbacks of a list's cell get its items as one text; those about one
// badge or the image shown get that item.
func TestAListsCellCallbacksGetItsItems(t *testing.T) {
	path := func(ctx *listCell) (string, error) { return "/files" + ctx.Value, nil }
	wantCell(t, listTable(t, columns.NewImage[listRow]("Photos").PathFn(path)), "Photos", `src="/files/a.png"`)
	for name, column := range map[string]table.IColumnResolvable[listRow]{
		"text": columns.NewText[listRow]("Tags").CellAttributesFn(func(ctx *listCell) (templ.Attributes, error) {
			return templ.Attributes{"data-tags": ctx.Value}, nil
		}),
		"badge": columns.NewBadge[listRow]("Tags").CellAttributesFn(func(ctx *listCell) (templ.Attributes, error) {
			return templ.Attributes{"data-tags": ctx.Value}, nil
		}),
	} {
		t.Run(name, func(t *testing.T) {
			wantCell(t, listTable(t, column), "Tags", `data-tags="lighting, sale, furniture"`)
		})
	}
}

// An inline select edits one value: a list's cell keeps its first item chosen.
func TestAnInlineSelectShowsTheFirstItemOfAList(t *testing.T) {
	body := listTable(t, columns.NewSelect[listRow]("Tags").Options(tagLabels))
	wantCell(t, body, "Tags", `value="lighting"`)
}
