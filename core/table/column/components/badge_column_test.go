package components_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/table/column/components/config"
)

type badgeStatusModel struct {
	ID     uint
	Status string
}

// statusBadgeColumn styles each badge from its row's status, the way an app's
// status column does. The settings are per-cell callbacks, so they only take
// effect if the cell resolvable is resolved for every row.
func statusBadgeColumn(prefix *icon.Icon) *tableComponents.BadgeColumnResolvable[badgeStatusModel] {
	return tableComponents.NewBadgeColumnResolvable[badgeStatusModel]("Status").
		CustomColorFn(func(ctx *ctxDriver.TableCell[badgeStatusModel]) string {
			if ctx.Model.Status == "cancelled" {
				return "#1e3a8a"
			}
			return ""
		}).
		VariantFn(func(ctx *ctxDriver.TableCell[badgeStatusModel]) config.BadgeVariant {
			if ctx.Model.Status == "cancelled" {
				return config.BadgeDestructive
			}
			return config.BadgeSecondary
		}).
		PrefixIcon(prefix)
}

func resolveBadgeCell(t *testing.T, column *tableComponents.BadgeColumnResolvable[badgeStatusModel], model badgeStatusModel) *tableComponents.BadgeColumnInstance[badgeStatusModel] {
	t.Helper()
	resolved := column.Resolve(&ctxDriver.Column{}).Resolve(&ctxDriver.TableCell[badgeStatusModel]{
		Model: &model,
		Value: model.Status,
	})
	instance, ok := resolved.(*tableComponents.BadgeColumnInstance[badgeStatusModel])
	if !ok {
		t.Fatalf("expected a badge column instance, got %T", resolved)
	}
	return instance
}

func TestBadgeColumnCellSettingsReachTheRenderedBadge(t *testing.T) {
	batch.RegisterTableViews[badgeStatusModel]()
	prefix := icons.BadgeCheck.Attributes(templ.Attributes{"data-badge-prefix": "true"})
	instance := resolveBadgeCell(t, statusBadgeColumn(prefix), badgeStatusModel{ID: 1, Status: "cancelled"})

	wantStyle := "background-color: #1e3a8a; border-color: #1e3a8a; color: #FFFFFF;"
	if got := instance.GetCustomStyle(); got != wantStyle {
		t.Errorf("GetCustomStyle() = %q, want %q", got, wantStyle)
	}
	if got := instance.GetBadgeClasses(); got != string(config.BadgeDestructive) {
		t.Errorf("GetBadgeClasses() = %q, want %q", got, config.BadgeDestructive)
	}
	if instance.PrefixIconObj != prefix {
		t.Errorf("PrefixIconObj = %v, want the configured prefix icon", instance.PrefixIconObj)
	}

	var rendered bytes.Buffer
	if err := instance.Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render badge cell: %v", err)
	}
	html := rendered.String()
	for _, want := range []string{
		`class="ir-badge-destructive"`,
		`style="` + wantStyle + `"`,
		`data-badge-prefix="true"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("expected the rendered badge to contain %s, got %s", want, html)
		}
	}
}

func TestBadgeColumnResolvesSettingsFromEachRow(t *testing.T) {
	instance := resolveBadgeCell(t, statusBadgeColumn(icons.BadgeCheck), badgeStatusModel{ID: 2, Status: "confirmed"})

	if got := instance.GetCustomStyle(); got != "" {
		t.Errorf("GetCustomStyle() = %q, want no inline style", got)
	}
	if got := instance.GetBadgeClasses(); got != string(config.BadgeSecondary) {
		t.Errorf("GetBadgeClasses() = %q, want %q", got, config.BadgeSecondary)
	}
}
