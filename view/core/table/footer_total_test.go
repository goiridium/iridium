package table

import (
	"context"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

// The footer's record count reads "1 record", not "1 records".
func TestFooterRecordTotalIsSingularForOneRecord(t *testing.T) {
	en := context.Background()
	fr := context.WithValue(context.Background(), ctxkeys.Locale, "fr")
	cases := []struct {
		ctx   context.Context
		total string
		want  string
	}{
		{en, "1", "Total: 1 record"},
		{en, "0", "Total: 0 records"},
		{en, "15", "Total: 15 records"},
		{fr, "1", "Total : 1 enregistrement"},
	}
	for _, c := range cases {
		if got := totalRecordsLabel(c.ctx, c.total); got != c.want {
			t.Errorf("totalRecordsLabel(%q) = %q, want %q", c.total, got, c.want)
		}
	}
}
