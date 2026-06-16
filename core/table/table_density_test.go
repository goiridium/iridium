package table

import (
	"testing"

	"github.com/iridiumgo/iridium/core/table/config"
)

func TestMiniDensitySetsMiniTableDensity(t *testing.T) {
	table := NewTable[groupedActionTestModel](nil).Mini()

	if got := table.DensityStr.Get(nil); got != config.TableDensityMini {
		t.Fatalf("expected mini density, got %q", got)
	}
}
