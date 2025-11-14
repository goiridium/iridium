package routes

import (
	"net/http"
	"strings"
)

type SlugResolverConfig = func(formSlug string) SlugResolver
type SlugResolver = func(r *http.Request) (string, error)

// IdSlugResolver For when the slug has a single ID path
func IdSlugResolver(slug string) SlugResolver {
	return func(r *http.Request) (string, error) {
		id := r.PathValue("id")
		fullSlugWithId := strings.Replace(slug, "{id}", id, 1)
		return fullSlugWithId, nil
	}
}

// DefaultSlugResolver returns the slug. It does not insert values
func DefaultSlugResolver(slug string) SlugResolver {
	return func(r *http.Request) (string, error) {
		return slug, nil
	}
}
