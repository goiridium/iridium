package routes

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/iridiumgo/iridium/core/context"
)

// SlugResolverConfig configures request-time URL generation for a registered
// route pattern. The registered pattern remains unchanged; only URLs emitted
// into the rendered response are expanded.
type SlugResolverConfig = func(pattern string) SlugResolver

// SlugResolver resolves a registered route pattern for the active request.
type SlugResolver = func(ctx context.CustomContext) (string, error)

// Value overrides one named route parameter while generating a URL. Values
// inherited from the active request fill every parameter without an override.
type Value struct {
	Name  string
	Value string
}

// URLTarget resolves a route using the active request and optional overrides.
// Pages satisfy this contract without introducing a dependency on page types.
type URLTarget interface {
	URL(r *http.Request, values ...Value) (string, error)
}

// RecordURLTarget is a URL target whose primary record parameter is known.
// It allows relationship tables to link rows to record pages without repeating
// route parameter names.
type RecordURLTarget interface {
	URLTarget
	GetRecordParam() string
}

// Set creates a named route value suitable for Resolve and page URL helpers.
func Set(name string, value any) Value {
	return Value{Name: name, Value: fmt.Sprint(value)}
}

// ParameterError reports a missing, malformed, or out-of-range route value.
// It intentionally contains no user data beyond the parameter name.
type ParameterError struct {
	Name string
	Err  error
}

func (e *ParameterError) Error() string {
	return fmt.Sprintf("invalid route parameter %q: %v", e.Name, e.Err)
}

func (e *ParameterError) Unwrap() error { return e.Err }

// HTTPStatus treats malformed relationship scopes as unavailable resources.
func (e *ParameterError) HTTPStatus() int { return http.StatusNotFound }

// IntParam reads and validates an integer route parameter.
func IntParam(r *http.Request, name string, minValue, maxValue int) (int, error) {
	if r == nil {
		return 0, &ParameterError{Name: name, Err: errors.New("request is nil")}
	}
	raw := r.PathValue(name)
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, &ParameterError{Name: name, Err: errors.New("must be an integer")}
	}
	if value < minValue || value > maxValue {
		return 0, &ParameterError{Name: name, Err: fmt.Errorf("must be between %d and %d", minValue, maxValue)}
	}
	return value, nil
}

// Resolve expands every named parameter in pattern. Explicit values take
// precedence; remaining values are inherited from r.PathValue. Each segment is
// escaped before insertion so route generation cannot change the path shape.
func Resolve(pattern string, r *http.Request, values ...Value) (string, error) {
	return resolve(pattern, func(name string) string {
		if r == nil {
			return ""
		}
		return r.PathValue(name)
	}, false, values...)
}

// ResolvePartial expands available values and preserves unresolved parameters.
// It is intended for URL templates that still require row-specific values.
func ResolvePartial(pattern string, r *http.Request, values ...Value) (string, error) {
	return resolve(pattern, func(name string) string {
		if r == nil {
			return ""
		}
		return r.PathValue(name)
	}, true, values...)
}

// ResolveContext expands route values from a framework request context.
func ResolveContext(pattern string, ctx context.CustomContext, values ...Value) (string, error) {
	return resolve(pattern, ctx.GetRouteValue, false, values...)
}

func resolve(pattern string, routeValue func(string) string, allowMissing bool, values ...Value) (string, error) {
	overrides := make(map[string]string, len(values))
	for _, value := range values {
		if !validParameterName(value.Name) {
			return "", &ParameterError{Name: value.Name, Err: errors.New("name is invalid")}
		}
		overrides[value.Name] = value.Value
	}

	var out strings.Builder
	for offset := 0; offset < len(pattern); {
		open := strings.IndexByte(pattern[offset:], '{')
		if open < 0 {
			out.WriteString(pattern[offset:])
			break
		}
		open += offset
		out.WriteString(pattern[offset:open])
		close := strings.IndexByte(pattern[open+1:], '}')
		if close < 0 {
			return "", errors.New("route pattern contains an unclosed parameter")
		}
		close += open + 1
		name := pattern[open+1 : close]
		catchAll := strings.HasSuffix(name, "...")
		name = strings.TrimSuffix(name, "...")
		if !validParameterName(name) {
			return "", &ParameterError{Name: name, Err: errors.New("name is invalid")}
		}

		value, ok := overrides[name]
		if !ok && routeValue != nil {
			value = routeValue(name)
			ok = value != ""
		}
		if !ok || value == "" {
			if allowMissing {
				out.WriteString(pattern[open : close+1])
				offset = close + 1
				continue
			}
			return "", &ParameterError{Name: name, Err: errors.New("value is missing")}
		}
		if catchAll {
			out.WriteString(escapePath(value))
		} else {
			out.WriteString(url.PathEscape(value))
		}
		offset = close + 1
	}
	return out.String(), nil
}

func escapePath(value string) string {
	segments := strings.Split(strings.Trim(value, "/"), "/")
	for i := range segments {
		segments[i] = url.PathEscape(segments[i])
	}
	return strings.Join(segments, "/")
}

// Join combines route patterns without losing named parameters.
func Join(parts ...string) string {
	var joined string
	for _, part := range parts {
		if part == "" {
			continue
		}
		if joined == "" {
			joined = "/" + strings.Trim(part, "/")
			continue
		}
		joined = strings.TrimRight(joined, "/") + "/" + strings.Trim(part, "/")
	}
	if joined == "" {
		return ""
	}
	return joined
}

func validParameterName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		if r == '_' || unicode.IsLetter(r) || i > 0 && unicode.IsDigit(r) {
			continue
		}
		return false
	}
	return true
}

// RequestSlugResolver expands every named parameter from the active request.
func RequestSlugResolver(pattern string) SlugResolver {
	return func(ctx context.CustomContext) (string, error) {
		return ResolveContext(pattern, ctx)
	}
}

// DefaultSlugResolver uses request-aware expansion for conventional and
// parameterized routes alike.
func DefaultSlugResolver(pattern string) SlugResolver {
	return RequestSlugResolver(pattern)
}
