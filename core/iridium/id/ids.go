package id

import (
	"math/rand"
	"strconv"
	"strings"

	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/tools"
	"github.com/google/uuid"
)

const idPrefix = "iridium-"

// shortTailLen is how many characters of randomness PrefixedCmpID appends after
// the caller's prefix. Short enough to stay readable in the DOM, long enough to
// make collisions between sibling components vanishingly unlikely.
const shortTailLen = 8

// GetRandCmpID Generates unique identifier required in particular scenarios for Iridium's components.
//
//	For example, it allows for sse events to target specific components with update requests, or to enable alpine's persist
//	plugin, we need some way to identify different form components.
//	This is rudimentary, but it gets the job done
func GetRandCmpID() string {
	// Use a random (v4) UUID rather than a time-based (v1) one: the result is
	// truncated, and a v1 UUID's leading characters are the slowly-advancing
	// timestamp, so rapidly-generated ids would collide once truncated. v4 is
	// random throughout, so any prefix stays unique. Not for security — this
	// only needs to disambiguate DOM elements.
	uid, err := uuid.NewRandom()
	var uuidStr string
	if err != nil {
		uuidStr = strconv.FormatUint(rand.Uint64(), 16)
	} else {
		uuidStr = strings.ReplaceAll(uid.String(), "-", "")
	}
	return idPrefix + uuidStr[0:min(len(uuidStr), shortTailLen)]
}

// shortRandTail returns a short, lowercase, alphanumeric random string used to
// disambiguate component ids that intentionally share a common prefix. Like
// GetRandCmpID it is NOT cryptographically secure — it only needs to be unique
// enough to keep sibling DOM ids from colliding.
func shortRandTail() string {
	uid, err := uuid.NewRandom()
	if err != nil {
		// Fall back to a math/rand value; randomness quality is irrelevant here.
		return strconv.FormatUint(rand.Uint64(), 16)
	}
	s := strings.ReplaceAll(uid.String(), "-", "")
	return s[0:min(len(s), shortTailLen)]
}

// PrefixedCmpID builds a component id from a caller-supplied prefix plus a short
// random tail, e.g. PrefixedCmpID("events") -> "events-1a2b3c4d". Many
// components can share the same prefix yet remain individually addressable in
// the DOM, while a single SSE UpdateByFEIDPrefix("events") refreshes them all at
// once — without sibling components tripping over each other's ids (e.g. when
// the same table is rendered many times under the layout manager). An empty
// prefix falls back to a fully random GetRandCmpID.
func PrefixedCmpID(prefix string) string {
	if prefix == "" {
		return GetRandCmpID()
	}
	return prefix + "-" + shortRandTail()
}

type IFEIDable interface {
	GetFEID() string
}

// FEIDable carries a component's front-end id (see GetRandCmpID). Both tables
// and forms embed it. The id is used as a DOM id, a URL state namespace, and an
// SSE target, so it must be unique per rendered instance — which is a problem
// when one definition is rendered many times (e.g. the layout manager). Making
// FEID a tools.Resolvable lets a developer compute it per request from the bare
// context, mirroring how the rest of the framework resolves fields. ResolveFEID
// layers the framework's request-scoped overrides on top of that resolution.
type FEIDable struct {
	// FEID resolves the component's front-end id. The common case is a static
	// value; a resolver lets the id be computed per request from the bare
	// context (e.g. derived from a path/query value so one definition renders as
	// several independently-scoped instances). A resolver returning "" falls
	// through to the rest of the precedence chain (see ResolveFEID).
	FEID tools.Resolvable[*ctxbase.Context, string]

	// Prefix, when set (via IDPrefix), is the shared grouping prefix for this
	// component. It is kept separate from FEID so a per-instance host override
	// (the layout manager's block id) can be COMBINED with it as
	// "<prefix>-<override>" instead of replacing it — otherwise the override
	// would discard the prefix and SSE UpdateByFEIDPrefix("events") could no
	// longer target every instance. See ResolveFEID.
	Prefix string
}

func NewFEIDable() *FEIDable {
	return StaticFEIDable(GetRandCmpID())
}

// StaticFEIDable builds a FEIDable with a fixed front-end id. Use it when
// baking an already-resolved id into a concrete (post-resolution) instance.
func StaticFEIDable(feID string) *FEIDable {
	return &FEIDable{FEID: tools.Resolvable[*ctxbase.Context, string]{StaticValue: feID, IsStatic: true}}
}

// SetFEID sets a static front-end id.
func (f *FEIDable) SetFEID(feID string) {
	f.FEID = tools.Resolvable[*ctxbase.Context, string]{StaticValue: feID, IsStatic: true}
}

// SetFEIDFn sets a resolver that computes the front-end id per request from the
// bare context. Returning "" falls through to the rest of the precedence chain;
// an error fails the request (see callbackerr). Forms' and tables' IDFn pass
// their callback on to it.
func (f *FEIDable) SetFEIDFn(fn func(ctx *ctxbase.Context) (string, error)) {
	tools.SetFieldCallback(&f.FEID, "IDFn", fn)
}

// SetFEIDPrefix records the shared grouping prefix and seeds a static fallback
// of "<prefix>-<rand>" (so a single, un-overridden render still gets a unique,
// prefixed id). When a host override is present, ResolveFEID combines the
// prefix with it instead.
func (f *FEIDable) SetFEIDPrefix(prefix string) {
	f.Prefix = prefix
	f.SetFEID(PrefixedCmpID(prefix))
}

// GetFEID returns the static front-end id. Prefer ResolveFEID in request-scoped
// render paths so per-request overrides (the resolver, the echoed "feid" param,
// or a host context override) are honoured.
func (f *FEIDable) GetFEID() string {
	return f.FEID.GetStatic()
}

// ResolveFEID determines the effective front-end id for a single render.
// Precedence, highest first:
//
//  1. the "feid" request param — echoed back by the client (table.js / form
//     self-sync) so an overridden id stays stable across data-route refreshes;
//  2. the FEID resolver — the developer hook, when set and non-empty;
//  3. a ctxkeys.FEIDOverride value on the request context — placed by a host
//     that renders one definition many times (the layout manager). When a
//     grouping Prefix is set (IDPrefix), the override is combined with it as
//     "<prefix>-<override>" so the prefix is preserved (keeping SSE
//     UpdateByFEIDPrefix working) while each instance stays unique; otherwise
//     the override is used as-is;
//  4. the static FEID.
//
// The "feid" param wins so that a refresh always re-renders with the id the
// client already holds in the DOM. All client/host-supplied values are
// sanitized because they land in a DOM id and URL namespace.
func (f *FEIDable) ResolveFEID(ctx *ctxbase.Context) string {
	if ctx != nil {
		if r := ctx.GetRequest(); r != nil {
			if q := SanitizeFEID(r.URL.Query().Get("feid")); q != "" {
				return q
			}
		}
		if !f.FEID.IsStatic && f.FEID.Resolver != nil {
			if s := SanitizeFEID(f.FEID.Get(ctx)); s != "" {
				return s
			}
		}
		if r := ctx.GetRequest(); r != nil {
			if v, ok := r.Context().Value(ctxkeys.FEIDOverride).(string); ok {
				if s := SanitizeFEID(v); s != "" {
					if f.Prefix != "" {
						return f.Prefix + "-" + s
					}
					return s
				}
			}
		}
	}
	return f.FEID.GetStatic()
}

// SanitizeFEID keeps only characters safe for a DOM id / URL query namespace
// ([A-Za-z0-9_-]) and caps the length, so a client- or host-supplied feid can't
// inject markup or oversized keys.
func SanitizeFEID(s string) string {
	const maxLen = 128
	if len(s) > maxLen {
		s = s[:maxLen]
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		}
	}
	return b.String()
}
