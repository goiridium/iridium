package ctxTable

import (
	"reflect"
	"testing"
)

func TestFilterQueryValueAccessors(t *testing.T) {
	query := &FilterQuery{Values: []string{"draft", "published"}}

	if query.Get() != "draft" {
		t.Errorf("expected first value, got %q", query.Get())
	}
	all := query.GetAll()
	if !reflect.DeepEqual(all, []string{"draft", "published"}) {
		t.Errorf("expected all values, got %v", all)
	}

	all[0] = "changed"
	if query.Get() != "draft" {
		t.Fatal("expected GetAll to return a defensive copy")
	}
}
