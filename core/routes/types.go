package routes

import (
	"strings"

	"github.com/iridiumgo/iridium/core/context"
)

type SlugResolverConfig = func(formSlug string) SlugResolver
type SlugResolver = func(ctx context.CustomSlugContext) (string, error)

// IDSlugResolver For when the slug has a single ID path
func IDSlugResolver(slug string) SlugResolver {
	return func(ctx context.CustomSlugContext) (string, error) {
		id := ctx.GetSlugID()
		fullSlugWithId := strings.Replace(slug, "{id}", id, 1)
		return fullSlugWithId, nil
	}
}

// DefaultSlugResolver returns the slug. It does not insert values
func DefaultSlugResolver(slug string) SlugResolver {
	return func(ctx context.CustomSlugContext) (string, error) {
		return slug, nil
	}
}
