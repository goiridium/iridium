package fieldUtil

import (
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

func TestLiftFirstString(t *testing.T) {
	type Model struct{}
	ctx := &ctxForm.Field[Model]{}

	fn := func(state string, _ *ctxForm.Field[Model]) (string, error) {
		return state + "-x", nil
	}

	wrapped := LiftFirstString(fn)

	tests := []struct {
		name  string
		input []string
		want  []string
	}{
		{
			name:  "empty slice",
			input: []string{},
			want:  []string{"-x"},
		},
		{
			name:  "single value",
			input: []string{"a"},
			want:  []string{"a-x"},
		},
		{
			name:  "multiple values uses first",
			input: []string{"a", "b", "c"},
			want:  []string{"a-x"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := wrapped(tt.input, ctx)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
