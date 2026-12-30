package driver

import "context"

type zerosKey struct{}

// WithZeros returns a context naming the zero values someone chose for a new
// record, by pointers to the fields that hold them: &product.Active, or a
// field of a related row. A zero can also be a field nobody filled in, and the
// GORM driver, as GORM does, then stores the column's default. A form passes
// Create and Update the zeros it shows, a switch that is off or a 0 that was
// typed, so the driver stores those as they are. A driver that keeps whole
// records needs nothing.
func WithZeros(ctx context.Context, fields ...any) context.Context {
	if len(fields) == 0 {
		return ctx
	}
	return context.WithValue(ctx, zerosKey{}, append([]any(nil), fields...))
}

// ZerosOf returns the pointers WithZeros put on ctx.
func ZerosOf(ctx context.Context) []any {
	fields, _ := ctx.Value(zerosKey{}).([]any)
	return fields
}
