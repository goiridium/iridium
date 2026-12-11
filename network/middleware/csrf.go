package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/google/uuid"
	"github.com/gorilla/sessions"
)

// csrfOwnerKey names the CSRF cookie's record of whom its token was issued
// to: the owner mark (ownerMark) of the user the guard named then.
const csrfOwnerKey = "ir-owner"

// configureCSRFCookie gives the CSRF cookie the options every Iridium cookie
// uses (config.CookieOptions), keeping the store's lifetime, so that
// DestroyCSRFToken deletes the same cookie.
func configureCSRFCookie(cfg *config.IridiumConfig, session *sessions.Session, request *http.Request) {
	maxAge := 0
	if session.Options != nil {
		maxAge = session.Options.MaxAge
	}
	session.Options = cfg.CookieOptions(request, maxAge)
}

// CSRF issues each browser a CSRF token and refuses a state-changing request
// that doesn't send it back.
//
// The token, and the form binding kept with it (ctxbase.GetFormBindingID),
// belong to the user the app's guard named when they were issued. When the
// guard names someone else (a user signed in or out, through Iridium or
// elsewhere, or a session ended), both are issued again, the anonymous ID is
// dropped and the page is asked to clear the tables' saved state. A
// state-changing request made for the last user and arriving for another
// signed-in one is refused; its response carries the new token. A guard that
// fails leaves the token as it is.
func CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg := config.From(r.Context())
		key := cfg.CSRFCookieName()
		// The guard is asked once for the request, here and after.
		r = r.WithContext(guard.WithMemo(r.Context()))

		session, err := auth.Store.Get(r, key)
		if err != nil {
			logger.Warn("CSRF: session decode error: %v", err)
		}
		if session == nil {
			report.Errorf(r, "CSRF: the token's cookie can't be read: %w", err)
			i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
			return
		}
		configureCSRFCookie(cfg, session, r)

		u, guardErr := guard.Resolve(cfg.Guard, r)
		owner := ownerMark(cfg, guard.ID(u))

		// pageToken is the token the browser's pages hold, which a request
		// is checked against even when a new one is issued.
		pageToken, _ := session.Values[key].(string)
		issuedTo, recorded := session.Values[csrfOwnerKey].(string)
		token := pageToken
		renewed, dirty := false, false
		switch {
		case pageToken == "":
			token = uuid.NewString()
			session.Values[key] = token
			session.Values[ctxkeys.FormBindingID] = uuid.NewString()
			if guardErr == nil {
				session.Values[csrfOwnerKey] = owner
			} else {
				delete(session.Values, csrfOwnerKey)
			}
			dirty = true
		case guardErr != nil:
			// Whose request this is isn't known.
		case !recorded:
			// A token issued before its owner was recorded is its user's.
			session.Values[csrfOwnerKey] = owner
			dirty = true
		case issuedTo != owner:
			// Requests that arrive together for the new user derive the same
			// token and binding, so none of them leaves the browser holding
			// a token another one replaced.
			token = renewedValue(cfg, "token", pageToken, owner)
			session.Values[key] = token
			session.Values[ctxkeys.FormBindingID] = renewedValue(cfg, "form-binding", pageToken, owner)
			session.Values[csrfOwnerKey] = owner
			renewed, dirty = true, true
		}
		if binding, _ := session.Values[ctxkeys.FormBindingID].(string); binding == "" {
			session.Values[ctxkeys.FormBindingID] = uuid.NewString()
			dirty = true
		}
		if dirty {
			if err := session.Save(r, w); err != nil {
				report.Errorf(r, "CSRF: saving the token failed: %w", err)
				i18n.Error(r.Context(), w, "errors.internal", http.StatusInternalServerError)
				return
			}
		}
		if renewed {
			r = startBrowserOver(cfg, w, r)
		}
		w.Header().Set("X-CSRF-Token", token)

		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
			// skip CSRF check
		default:
			requestToken := r.Header.Get("X-CSRF-Token")
			valid := requestToken != "" && pageToken != "" &&
				subtle.ConstantTimeCompare([]byte(requestToken), []byte(pageToken)) == 1
			// A page made for the last user must not act for the one signed
			// in now; a request that now has no user is let through, to be
			// refused or sent to sign in as a guest's would be.
			if !valid || (renewed && u != nil) {
				i18n.Error(r.Context(), w, "errors.csrf_invalid", http.StatusForbidden)
				return
			}
			// The token lives as long as its user, and is replaced when the
			// user changes. Rotating it on every request would make
			// concurrent requests from one page reject each other, and an
			// aborted request would leave the browser holding a token the
			// server discarded.
		}

		ctx := context.WithValue(r.Context(), ctxkeys.CSRF, token)
		if guardErr == nil {
			ctx = context.WithValue(ctx, ctxkeys.BrowserOwner, owner)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// startBrowserOver drops what Iridium kept in the browser for its last user
// beside the CSRF cookie: the anonymous ID, which the rest of the request no
// longer sees, and, through ClearHTMXSession, the tables' saved state.
func startBrowserOver(cfg *config.IridiumConfig, w http.ResponseWriter, r *http.Request) *http.Request {
	ctxbase.AddTrigger(w.Header(), "ClearHTMXSession", nil)
	name := cfg.AnonCookieName()
	if _, err := r.Cookie(name); err != nil {
		return r
	}
	http.SetCookie(w, sessions.NewCookie(name, "", cfg.CookieOptions(r, -1)))
	r = r.Clone(r.Context())
	kept := make([]string, 0, len(r.Cookies()))
	for _, c := range r.Cookies() {
		if c.Name != name {
			kept = append(kept, c.String())
		}
	}
	r.Header.Del("Cookie")
	if len(kept) > 0 {
		r.Header.Set("Cookie", strings.Join(kept, "; "))
	}
	return r
}

// ownerMark names a user in the browser's state without showing their ID: a
// hash of it keyed with the app's key, "" for a guest.
func ownerMark(cfg *config.IridiumConfig, id string) string {
	if id == "" {
		return ""
	}
	return keyedHash(cfg, "iridium-browser-owner", id)
}

// renewedValue is what replaces a browser's value for purpose once its user
// becomes owner: derived from the token it had, so it is the same for every
// request that renews it, and unguessable without the app's key.
func renewedValue(cfg *config.IridiumConfig, purpose, token, owner string) string {
	return keyedHash(cfg, "iridium-csrf-renewal", purpose, token, owner)
}

func keyedHash(cfg *config.IridiumConfig, parts ...string) string {
	key, _ := cfg.GetBase64Keys()
	mac := hmac.New(sha256.New, key)
	for _, part := range parts {
		mac.Write([]byte(part))
		mac.Write([]byte{0})
	}
	return hex.EncodeToString(mac.Sum(nil)[:16])
}
