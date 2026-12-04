package driver

import "context"

type relationsKey struct{}

// WithRelations returns a context naming the relationships a write owns, as
// FindByID names those to load ("Customer", "Lines", "Lines.Product"). An
// edit form passes the relationships its fields read to Update, so a driver
// that stores relationships apart from the record (the GORM driver) saves the
// form's edits to them. A driver that keeps whole records needs nothing.
func WithRelations(ctx context.Context, relations ...string) context.Context {
	if len(relations) == 0 {
		return ctx
	}
	return context.WithValue(ctx, relationsKey{}, append([]string(nil), relations...))
}

// RelationsOf returns the relationships WithRelations put on ctx.
func RelationsOf(ctx context.Context) []string {
	relations, _ := ctx.Value(relationsKey{}).([]string)
	return relations
}
