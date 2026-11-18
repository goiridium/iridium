package filters_test

import (
	"testing"

	"github.com/goiridium/iridium/core/table/filters"
)

// Filter keys were written into Alpine expressions by hand: filters.<key>
// read the wrong value for a dotted key (a nested Owner.Name filter), and
// '<key>' ended early at a quote. Keys are now quoted as JSON strings.
func TestFilterKeysStayWholeInExpressions(t *testing.T) {
	sw := filters.NewSwitchFilterConcrete[FilterModel]("Owner.Name")
	sw.Component()
	if got := sw.AttributesMap[":checked"]; got != `filters["Owner.Name"] || false` {
		t.Errorf(":checked = %v", got)
	}
	if got := sw.AttributesMap["@change"]; got != `setFilter("Owner.Name", $event.target.checked == true ? 'true' : '')` {
		t.Errorf("@change = %v", got)
	}

	tf := filters.NewTextFilterConcrete[FilterModel]("O'Brien")
	tf.Component()
	if got := tf.AttributesMap[":value"]; got != `filters["O'Brien"] || ''` {
		t.Errorf(":value = %v", got)
	}

	sf := filters.NewSelectFilterConcrete[FilterModel]("Owner.Name")
	sf.Component()
	if got := sf.AttributesMap["@change"]; got != `setFilter("Owner.Name", $event.target.value)` {
		t.Errorf("@change = %v", got)
	}
}
