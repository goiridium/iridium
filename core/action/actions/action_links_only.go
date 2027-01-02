package actions

import "context"

type linksOnlyKey struct{}

// LinksOnly returns ctx for showing actions whose routes its user can't reach,
// such as the panel's own to a guest: a button that runs one is hidden, and one
// that is a link stays.
func LinksOnly(ctx context.Context) context.Context {
	return context.WithValue(ctx, linksOnlyKey{}, true)
}

func linksOnly(ctx context.Context) bool {
	only, _ := ctx.Value(linksOnlyKey{}).(bool)
	return only
}
