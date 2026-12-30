package routes

import (
	"net/url"
	"path"
	"strings"
)

// Route is a thin typed wrapper around a URL path string. Its job is to
// replace the framework's scattered `prefix + "/" + slug + "/suffix"` string
// concatenation with a single idiomatic type.
//
// The heavy lifting (slash normalization, empty-segment handling) is done by
// path.Join from the standard library; this type exists mainly to:
//
//  1. give route construction a named type instead of stringly-typed paths,
//     so "passing the wrong string" becomes harder;
//  2. provide Sub(), which stdlib has no equivalent for - substituting
//     "{name}" placeholders positionally with values. This replaces the
//     hand-rolled index-walking in ActionRoute.GetPostPath.
//
// Route is a string alias, so it is comparable and usable as a map key with
// zero allocation. Anywhere a path string is expected, pass r.String().
//
// Examples:
//
//	R("/admin", "appointment")        // "/admin/appointment"
//	R("admin").Join("appointment")    // "/admin/appointment"
//	R("users/{id}").Sub("42")         // "/users/42"
//	R("", "", "/").String()           // "/"
type Route string

// R constructs a Route by path.Join-ing all parts. Empty parts are ignored.
// The result always starts with "/" (Route is absolute by convention).
func R(parts ...string) Route {
	if len(parts) == 0 {
		return "/"
	}
	joined := path.Join(parts...)
	if !strings.HasPrefix(joined, "/") {
		joined = "/" + joined
	}
	return Route(joined)
}

// Join returns a new Route with the given parts appended.
func (r Route) Join(parts ...string) Route {
	return R(append([]string{string(r)}, parts...)...)
}

// WithPrefix returns a new Route with the given prefix prepended.
func (r Route) WithPrefix(prefix string) Route {
	return R(prefix, string(r))
}

// Sub substitutes "{name}" placeholders positionally with the provided vars.
// Extra vars are ignored; unfilled placeholders are left intact. Mirrors the
// existing GetPostPath semantics but replaces hand-rolled index arithmetic.
func (r Route) Sub(vars ...string) string {
	out := string(r)
	for _, v := range vars {
		i := strings.Index(out, "{")
		if i < 0 {
			break
		}
		j := strings.Index(out[i:], "}")
		if j < 0 {
			break
		}
		out = out[:i] + v + out[i+j+1:]
	}
	return out
}

// String renders the Route as an absolute URL path. Always at least "/".
func (r Route) String() string {
	if r == "" {
		return "/"
	}
	return string(r)
}

// Segment writes a value, such as a record's key, as one segment of a URL's
// path. A browser takes "." and ".." out of a path, percent-encoded or not, so
// those go behind a "~", which SegmentValue takes off again.
func Segment(value string) string {
	if isDots(value) {
		return "~" + value
	}
	return url.PathEscape(value)
}

// SegmentValue returns the value Segment wrote as a segment, which is decoded
// already, as http.Request.PathValue is.
func SegmentValue(segment string) string {
	if isDots(segment) {
		return strings.TrimPrefix(segment, "~")
	}
	return segment
}

// isDots reports whether a value is "." or "..", behind any number of "~".
func isDots(value string) bool {
	dots := strings.TrimLeft(value, "~")
	return dots == "." || dots == ".."
}
