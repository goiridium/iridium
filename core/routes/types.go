package routes

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/internal/routeparam"
	netroutes "github.com/goiridium/iridium/network/routes"
)

// SlugResolverConfig configures request-time URL generation for a registered
// route pattern. The registered pattern remains unchanged; only URLs emitted
// into the rendered response are expanded.
type SlugResolverConfig = func(pattern string) SlugResolver

// SlugResolver resolves a registered route pattern for the active request.
type SlugResolver = func(ctx ctxbase.CustomContext) (string, error)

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
type ParameterError = routeparam.ParameterError

// IntParam reads and validates an integer route parameter.
func IntParam(r *http.Request, name string, minValue, maxValue int) (int, error) {
	return routeparam.Int(r, name, minValue, maxValue)
}

// Resolve expands every named parameter in pattern. Explicit values take
// precedence; remaining values are inherited from r.PathValue. Each segment is
// escaped before insertion so route generation cannot change the path shape.
//
// In a request for a table's row (a row action, its modal form, an inline
// edit), {id} is the row, also on a page with an {id} of its own.
func Resolve(pattern string, r *http.Request, values ...Value) (string, error) {
	return resolve(pattern, requestValue(pattern, r), false, values...)
}

// ResolvePartial expands available values and preserves unresolved parameters.
// It is intended for URL templates that still require row-specific values.
func ResolvePartial(pattern string, r *http.Request, values ...Value) (string, error) {
	return resolve(pattern, requestValue(pattern, r), true, values...)
}

// requestValue reads r's route values for a URL of pattern.
func requestValue(pattern string, r *http.Request) func(string) string {
	return func(name string) string {
		if r == nil {
			return ""
		}
		if name == "id" && !namesRow(pattern) {
			if row := r.PathValue(netroutes.TableRowParam); row != "" {
				return row
			}
		}
		return r.PathValue(name)
	}
}

// namesRow reports whether pattern is the route of a table's row. An {id} in
// it is the record of the page showing the table.
func namesRow(pattern string) bool {
	return strings.Contains(pattern, "{"+netroutes.TableRowParam+"}")
}

// ParameterNames lists the named parameters of a route pattern in order,
// without a catch-all's "...". The end marker {$} is not a parameter.
func ParameterNames(pattern string) []string {
	var names []string
	for offset := 0; offset < len(pattern); {
		open := strings.IndexByte(pattern[offset:], '{')
		if open < 0 {
			break
		}
		open += offset
		end := strings.IndexByte(pattern[open+1:], '}')
		if end < 0 {
			break
		}
		end += open + 1
		if name := strings.TrimSuffix(pattern[open+1:end], "..."); name != "" && name != "$" {
			names = append(names, name)
		}
		offset = end + 1
	}
	return names
}

// ResolveContext expands route values from a framework request context.
func ResolveContext(pattern string, ctx ctxbase.CustomContext, values ...Value) (string, error) {
	return resolve(pattern, func(name string) string {
		if name == "id" && namesRow(pattern) {
			// The row's own context answers to "id" with the row.
			return requestValue(pattern, ctx.GetRequest())(name)
		}
		return ctx.Param(name)
	}, false, values...)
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
			out.WriteString(netroutes.Segment(value))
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
	return func(ctx ctxbase.CustomContext) (string, error) {
		return ResolveContext(pattern, ctx)
	}
}

// DefaultSlugResolver uses request-aware expansion for conventional and
// parameterized routes alike.
func DefaultSlugResolver(pattern string) SlugResolver {
	return RequestSlugResolver(pattern)
}
