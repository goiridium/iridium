package panel

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	coreroutes "github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/network/routes"
)

// Sidebar links built from route values ({team}) are filled from the request
// the sidebar is built for. A page request has its values, but the
// nav-refresh fragment's request does not, and navigating swaps only the
// content. So a page response that passed the page's own checks carries a
// signed copy of its route values (the sidebar's refresh sends it back), and
// the fragment fills the values from it. The fragment never takes values from
// a URL the browser names: the page's checks never ran for them.

// navRouteLifetime is how long values from a page's checks are trusted: a
// user who has since lost access to them keeps them that long at most. Each
// navigation brings a new token; a sidebar refreshed later than this leaves
// the links out until the next one.
const navRouteLifetime = time.Hour

type navRouteClaims struct {
	Panel   string            `json:"p"`
	UserID  string            `json:"u,omitempty"`
	Values  map[string]string `json:"v,omitempty"`
	Expires int64             `json:"e"`
}

type navRouteTokenKey struct{}

// NavRouteToken signs the route values of r, a request whose page answered
// with its content, for this panel's sidebar. It is empty without an app key.
func (a *Panel) NavRouteToken(r *http.Request) string {
	if token, ok := r.Context().Value(navRouteTokenKey{}).(string); ok {
		// The fragment hands back the token it was sent: a refresh never
		// extends how long values from a page's checks are trusted.
		return token
	}
	claims := navRouteClaims{
		Panel:   a.path,
		UserID:  navRouteUserID(r),
		Values:  patternValues(r),
		Expires: time.Now().Add(navRouteLifetime).Unix(),
	}
	data, err := json.Marshal(claims)
	if err != nil {
		return ""
	}
	signature, ok := signNavRoute(config.From(r.Context()), data)
	if !ok {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(data) + "." + base64.RawURLEncoding.EncodeToString(signature)
}

// withNavRoute fills the route values of a nav-refresh request from the
// token it sent, when the token is this panel's, for this user and current.
func (a *Panel) withNavRoute(r *http.Request) *http.Request {
	token := r.Header.Get(routes.NavRouteHeader)
	payload, signaturePart, found := strings.Cut(token, ".")
	if !found {
		return r
	}
	data, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return r
	}
	signature, err := base64.RawURLEncoding.DecodeString(signaturePart)
	if err != nil {
		return r
	}
	expected, ok := signNavRoute(config.From(r.Context()), data)
	if !ok || !hmac.Equal(signature, expected) {
		return r
	}
	var claims navRouteClaims
	if err := json.Unmarshal(data, &claims); err != nil {
		return r
	}
	if claims.Panel != a.path || claims.UserID != navRouteUserID(r) || claims.Expires <= time.Now().Unix() {
		return r
	}

	filled := r.Clone(context.WithValue(r.Context(), navRouteTokenKey{}, token))
	for name, value := range claims.Values {
		filled.SetPathValue(name, value)
	}
	return filled
}

// navRouteUserID is the signed-in user's ID, found as the request context
// finds it: from the auth middleware, or else from the session.
func navRouteUserID(r *http.Request) string {
	if account, ok := r.Context().Value(ctxkeys.User).(user.IUser); ok && account != nil {
		return account.GetID()
	}
	if auth.Store == nil {
		return ""
	}
	ctx := ctxbase.NewContext(r, nil)
	if account, ok := ctx.User(); ok {
		return account.GetID()
	}
	return ""
}

// patternValues returns the values of the wildcards in the pattern that
// matched r.
func patternValues(r *http.Request) map[string]string {
	values := map[string]string{}
	for _, name := range coreroutes.ParameterNames(r.Pattern) {
		if value := r.PathValue(name); value != "" {
			values[name] = value
		}
	}
	return values
}

// signNavRoute signs a navigation token with a key derived from cfg's AppKey.
func signNavRoute(cfg *config.IridiumConfig, data []byte) ([]byte, bool) {
	if cfg.AppKey == "" {
		return nil, false
	}
	key, err := base64.StdEncoding.DecodeString(cfg.AppKey)
	if err != nil {
		return nil, false
	}
	// A key derived for this purpose keeps these signatures apart from the
	// session cookies' and every other token's.
	derive := hmac.New(sha256.New, key)
	_, _ = derive.Write([]byte("iridium navigation route values v1"))
	digest := hmac.New(sha256.New, derive.Sum(nil))
	_, _ = digest.Write(data)
	return digest.Sum(nil), true
}
