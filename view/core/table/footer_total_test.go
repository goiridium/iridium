package table

import (
	"context"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/count"
)

// The footer's record count reads "1 record", not "1 records", in a language
// that writes 1 with a digit of its own too.
func TestFooterRecordTotalIsSingularForOneRecord(t *testing.T) {
	cases := []struct {
		locale string
		total  int64
		want   string
	}{
		{"en", 1, "Total: 1 record"},
		{"en", 0, "Total: 0 records"},
		{"en", 15, "Total: 15 records"},
		{"fr", 1, "Total : 1 enregistrement"},
		{"ar", 1, i18n.T(inLocale("ar"), "ui.table.total_records_one")},
	}
	for _, c := range cases {
		ctx := inLocale(c.locale)
		if got := totalRecordsLabel(ctx, c.total, count.Text(ctx, c.total)); got != c.want {
			t.Errorf("%s: totalRecordsLabel(%d) = %q, want %q", c.locale, c.total, got, c.want)
		}
	}
}

func inLocale(locale string) context.Context {
	return context.WithValue(context.Background(), ctxkeys.Locale, locale)
}
