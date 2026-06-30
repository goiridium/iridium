package table

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/iridium/id"
	coretable "github.com/iridiumgo/iridium/core/table"
)

func renderTableComponent(t *testing.T, component templ.Component) string {
	t.Helper()
	var output bytes.Buffer
	if err := component.Render(context.Background(), &output); err != nil {
		t.Fatalf("render component: %v", err)
	}
	return output.String()
}

func TestLiveRefreshMarkupKeepsStableTargets(t *testing.T) {
	instance := &coretable.TableInstance[struct{}]{
		FEIdable:              id.StaticFEIdable("events"),
		IsInfinitelyScrolling: true,
	}
	table := NewTable(instance)

	body := renderTableComponent(t, table.TableBody())
	if !strings.Contains(body, `id="table-body-events"`) {
		t.Fatalf("expected stable tbody target, got %s", body)
	}
	content := renderTableComponent(t, table.TableContent())
	if !strings.Contains(content, `hx-ext="alpine-morph"`) {
		t.Fatalf("expected table morph extension to be enabled, got %s", content)
	}

	instance.IsLiveRefresh = true
	response := renderTableComponent(t, table.RowsResponse())
	if !strings.HasPrefix(response, `<tbody id="table-body-events"`) {
		t.Fatalf("expected live response to morph the tbody root, got %s", response)
	}

	footer := renderTableComponent(t, table.InfiniteScrollingBottomBar(true))
	if !strings.Contains(footer, `id="table-footer-events"`) || !strings.Contains(footer, `hx-swap-oob="outerHTML"`) {
		t.Fatalf("expected OOB footer target, got %s", footer)
	}
}

func TestTopBarRendersLiveUpdateToggle(t *testing.T) {
	instance := &coretable.TableInstance[struct{}]{FEIdable: id.StaticFEIdable("events"), IsLive: true}
	markup := renderTableComponent(t, NewTable(instance).TopBar())

	if !strings.Contains(markup, `class="ir-table-live-update-toggle"`) {
		t.Fatalf("expected live update toggle, got %s", markup)
	}
	if !strings.Contains(markup, `@click="toggleLiveUpdates"`) {
		t.Fatalf("expected toggle click handler, got %s", markup)
	}
}

func TestTopBarOmitsLiveUpdateToggleByDefault(t *testing.T) {
	instance := &coretable.TableInstance[struct{}]{FEIdable: id.StaticFEIdable("events")}
	markup := renderTableComponent(t, NewTable(instance).TopBar())

	if strings.Contains(markup, `class="ir-table-live-update-toggle"`) {
		t.Fatalf("expected live update toggle to be opt-in, got %s", markup)
	}
}

func TestTableRowsExposeStableMorphKeys(t *testing.T) {
	row := &coretable.TableRowInstance[struct{}]{ID: "event-42"}
	markup := renderTableComponent(t, NewTableRow(row).Component())

	if !strings.Contains(markup, `key="event-42"`) {
		t.Fatalf("expected stable row morph key, got %s", markup)
	}
}

func TestTableRowsKeepEmptyActionColumnPlaceholders(t *testing.T) {
	row := &coretable.TableRowInstance[struct{}]{
		ID:                      "event-42",
		RenderLeftActionColumn:  true,
		RenderRightActionColumn: true,
	}
	markup := renderTableComponent(t, NewTableRow(row).Component())

	if !strings.Contains(markup, `class="ir-table-row-grouped-actions-cell"`) {
		t.Fatalf("expected empty left action placeholder, got %s", markup)
	}
	if !strings.Contains(markup, `class="ir-table-row-actions-cell"`) {
		t.Fatalf("expected empty right action placeholder, got %s", markup)
	}
}

func TestLiveRefreshCanRenderAnEmptyStateWithoutAffectingRowAppends(t *testing.T) {
	instance := &coretable.TableInstance[struct{}]{
		FEIdable:                      id.StaticFEIdable("events"),
		IsInfinitelyScrolling:         true,
		IsRowsOnlyRefresh:             true,
		IsLiveRefresh:                 true,
		EmptyMessage:                  "No events",
		TableRowInstances:             nil,
		HiddenColumnKeys:              nil,
		HasInfiniteScrollingBottomBar: false,
	}
	table := NewTable(instance)

	liveMarkup := renderTableComponent(t, table.TableRows())
	if !strings.Contains(liveMarkup, "No events") {
		t.Fatalf("expected live refresh empty state, got %s", liveMarkup)
	}

	instance.IsLiveRefresh = false
	appendMarkup := renderTableComponent(t, table.TableRows())
	if strings.Contains(appendMarkup, "No events") {
		t.Fatalf("row append should not render the empty state, got %s", appendMarkup)
	}
}
