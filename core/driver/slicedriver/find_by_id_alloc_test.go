package slicedriver_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/goiridium/iridium/core/driver/slicedriver"
)

type lookupRow struct {
	ID    string
	Title string
}

func lookupRows(n int) []lookupRow {
	rows := make([]lookupRow, n)
	for i := range rows {
		rows[i] = lookupRow{ID: strconv.Itoa(i + 1), Title: "row"}
	}
	return rows
}

// A lookup by ID first listed the index of every row in the store, a slice as
// long as the store, for each record looked up: 80 kB to find one row among
// ten thousand. With no global query it walks the store.
func TestFindByIDDoesNotListTheWholeStore(t *testing.T) {
	rows := lookupRows(10_000)
	d := slicedriver.NewSliceDriver(&rows, nil)
	ctx := context.Background()

	result := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			found, err := d.FindByID(ctx, "9000")
			if err != nil || found.ID != "9000" {
				b.Fatalf("FindByID = %v, %v", found, err)
			}
		}
	})
	if perLookup := result.AllocedBytesPerOp(); perLookup > 4096 {
		t.Fatalf("a lookup among 10000 rows allocated %d bytes, want under 4096", perLookup)
	}
}

func BenchmarkFindByID(b *testing.B) {
	rows := lookupRows(10_000)
	d := slicedriver.NewSliceDriver(&rows, nil)
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := d.FindByID(ctx, "9000"); err != nil {
			b.Fatal(err)
		}
	}
}
