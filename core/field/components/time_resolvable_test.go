package components

import (
	"reflect"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

func TestTimeResolvableSupportsCanonicalNullableState(t *testing.T) {
	ctx := &ctxForm.Field[inputResolvableModel]{}
	field := NewTimeResolvable[inputResolvableModel, *time.Time]("StartsAt").ShowTime().Location(time.UTC)

	if !field.SupportsStateType(reflect.TypeFor[*time.Time]()) || !field.SupportsStateType(reflect.TypeFor[[]*time.Time]()) {
		t.Fatal("expected nullable time state types to be supported")
	}

	empty, err := field.ParseState([]string{""}, ctx, reflect.TypeFor[*time.Time]())
	if err != nil {
		t.Fatal(err)
	}
	if empty.(*time.Time) != nil {
		t.Fatalf("expected empty time state to parse as nil, got %#v", empty)
	}

	parsed, err := field.ParseState([]string{"2026-07-17T14:30:00Z", ""}, ctx, reflect.TypeFor[[]*time.Time]())
	if err != nil {
		t.Fatal(err)
	}
	times := parsed.([]*time.Time)
	if len(times) != 2 || times[0] == nil || times[1] != nil {
		t.Fatalf("expected positional nullable times, got %#v", times)
	}

	serialized, err := field.SerializeState(times, ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(serialized) != 2 || serialized[0] != "2026-07-17T14:30:00.000" || serialized[1] != "" {
		t.Fatalf("unexpected serialized nullable times: %#v", serialized)
	}
}
