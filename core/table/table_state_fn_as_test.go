package table_test

import (
	"strings"
	"testing"
	"time"

	tableComponents "github.com/goiridium/iridium/core/table/column/components"
)

// A column's StateFn took its value as a string, whatever the model field
// held. StateFnAs reads it as the type its callback names.
func TestColumnStateFnAsReadsTheValueAsItsType(t *testing.T) {
	body := formattedTable(t,
		tableComponents.NewTextColumnResolvable[formattedRow]("Paid").
			StateFnAs(func(paid time.Time, _ *formattedCell) string { return paid.Weekday().String() }),
		tableComponents.NewTextColumnResolvable[formattedRow]("Quantity").
			StateFnAs(func(quantity int, _ *formattedCell) string { return strings.Repeat("*", quantity) }),
		tableComponents.NewTextColumnResolvable[formattedRow]("Note").
			StateFnAs(func(count int, _ *formattedCell) string { return "never called" }),
	)
	for key, want := range map[string]string{
		"Paid":     "Monday",
		"Quantity": "***",
		"Note":     "a note that runs on for a while",
	} {
		if cell := cellMarkup(t, body, key); !strings.Contains(cell, want) {
			t.Errorf("the %s cell should show %q, got %s", key, want, cell)
		}
	}
}
