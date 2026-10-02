package table

import (
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/core/table/filter"
)

type labelledFilterStub struct {
	modalFilterStub
	key, label string
}

func (f labelledFilterStub) GetKey() string   { return f.key }
func (f labelledFilterStub) GetLabel() string { return f.label }

// Active filter chips showed the filter's key ("status_id: Active"), not its
// label; sort chips already used column labels.
func TestFilterChipsAreNamedByTheFilterLabel(t *testing.T) {
	names := filterNames([]filter.ITableFilter[struct{}]{
		labelledFilterStub{key: "status_id", label: "Status"},
		labelledFilterStub{key: "region", label: ""},
		modalFilterStub{},
	})
	if want := map[string]string{"status_id": "Status"}; !reflect.DeepEqual(names, want) {
		t.Errorf("filterNames = %v, want %v", names, want)
	}
}
