package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/guard"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
	"github.com/gorilla/sessions"
)

// What the CSRF cookie records beside its token and the form binding.
const (
	// csrfOwnerKey names whom the token was issued to: the owner mark
	// (ownerMark) of the user the guard named then.
	csrfOwnerKey = "ir-owner"
	// csrfLastUserKey names, while nobody is signed in, the last user's owner
	// mark, token and form binding: theirs again if they sign in again.
	csrfLastUserKey = "ir-last-user"
	// csrfChangesKey names the count of the browser's changes of user, so
	// that two guests who follow the same user don't get the same token.
	csrfChangesKey = "ir-user-changes"
	// csrfWrittenKey names when the cookie was written, in Unix seconds.
	csrfWrittenKey = "ir-written"
)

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

// csrfCookieAging reports whether the CSRF cookie has reached half its life,
// and is to be written again. The browser drops it at the end of that life
// however much it is used, and the pages still open would be left with a token
// and a form binding that no longer work. A cookie that doesn't say when it
// was written counts as aging.
func csrfCookieAging(session *sessions.Session, now time.Time) bool {
	maxAge := int64(session.Options.MaxAge)
	written, _ := session.Values[csrfWrittenKey].(int64)
	return maxAge > 0 && now.Unix()-written >= maxAge/2
}

// CSRF issues each browser a CSRF token and refuses a state-changing request
// that doesn't send it back.
//
// The token, and the form binding kept with it (ctxbase.GetFormBindingID),
// belong to the user the app's guard named when they were issued. When the
// guard names someone else (a user signed in or out, through Iridium or
// elsewhere, or a session ended), both are issued again, the anonymous ID is
// dropped, the browser's event streams are asked to reconnect, as whoever is
// there now, and the page is asked to clear the tables' saved state. A user
// who signs in again after nobody else did gets their token and binding back,
// so what they left open in other tabs still saves. A state-changing request
// made for the last user and arriving for another signed-in one is refused;
// its response carries the new token. A guard that fails leaves the token as
// it is. While the browser keeps making requests, its cookie is written again
// before it ends, so that the pages left open keep a token that works.
func CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg := config.From(r.Context())
		key := cfg.CSRFCookieName()
		// The guard is asked once for the request, here and after.
		r = guard.WithMemo(cfg.Guard, r)

		session, err := cfg.CookieStore().Get(r, key)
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
			token = uuid.New().String()
			session.Values[key] = token
			session.Values[ctxkeys.FormBindingID] = uuid.New().String()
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
			token = changeUser(cfg, session, owner)
			renewed, dirty = true, true
		}
		if owner != "" && session.Values[ctxkeys.SignedOut] != nil {
			delete(session.Values, ctxkeys.SignedOut)
			dirty = true
		}
		if binding, _ := session.Values[ctxkeys.FormBindingID].(string); binding == "" {
			session.Values[ctxkeys.FormBindingID] = uuid.New().String()
			dirty = true
		}
		if now := time.Now(); dirty || csrfCookieAging(session, now) {
			session.Values[csrfWrittenKey] = now.Unix()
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
			// A page made for the last user must not act for the one signed
			// in now; a request that now has no user is let through, to be
			// refused or sent to sign in as a guest's would be.
			requestToken := r.Header.Get("X-CSRF-Token")
			valid := sameToken(requestToken, token)
			if !valid && u == nil {
				// The other tabs of someone who has signed out still hold the
				// token kept for them. What such a page asks for by itself is
				// refused: signing in would take the place of what was typed.
				valid = sameToken(requestToken, pageToken) ||
					guardErr == nil && r.Header.Get(routes.BackgroundHeader) == "" && sameToken(requestToken, lastUsersToken(session))
			}
			if !valid {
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
		binding, _ := session.Values[ctxkeys.FormBindingID].(string)
		ctx = context.WithValue(ctx, ctxkeys.AnonymousID, keyedHash(cfg, "iridium-anonymous-id", binding))
		if guardErr == nil {
			ctx = context.WithValue(ctx, ctxkeys.BrowserOwner, owner)
			ended := session.Values[csrfLastUserKey] != nil && session.Values[ctxkeys.SignedOut] == nil
			ctx = context.WithValue(ctx, ctxkeys.SessionEnded, ended)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// changeUser makes the CSRF cookie's token and form binding those of owner,
// its browser's new user, and returns the token. Requests that arrive together
// for the new user find the same ones, so none of them leaves the browser
// holding a token another one replaced.
func changeUser(cfg *config.IridiumConfig, session *sessions.Session, owner string) string {
	key := cfg.CSRFCookieName()
	token, _ := session.Values[key].(string)
	binding, _ := session.Values[ctxkeys.FormBindingID].(string)
	issuedTo, _ := session.Values[csrfOwnerKey].(string)
	last, _ := session.Values[csrfLastUserKey].([]string)
	changes, _ := session.Values[csrfChangesKey].(int)

	if owner == "" {
		session.Values[csrfLastUserKey] = []string{issuedTo, token, binding}
	} else {
		delete(session.Values, csrfLastUserKey)
	}
	if owner != "" && len(last) == 3 && last[0] == owner {
		token, binding = last[1], last[2]
	} else {
		count := strconv.Itoa(changes)
		token, binding = renewedValue(cfg, "token", token, owner, count), renewedValue(cfg, "form-binding", token, owner, count)
	}
	session.Values[key] = token
	session.Values[ctxkeys.FormBindingID] = binding
	session.Values[csrfOwnerKey] = owner
	session.Values[csrfChangesKey] = changes + 1
	return token
}

// lastUsersToken returns the token kept for the browser's last user while
// nobody is signed in, or "".
func lastUsersToken(session *sessions.Session) string {
	if last, _ := session.Values[csrfLastUserKey].([]string); len(last) == 3 {
		return last[1]
	}
	return ""
}

// streamsEndAfter is how long the last user's streams outlast the request that
// finds a new user: by then the browser has the cookies its answer sets, and
// the pages open their next streams with those.
const streamsEndAfter = time.Second

// startBrowserOver drops what Iridium kept in the browser for its last user
// beside the CSRF cookie: the anonymous ID, which the rest of the request no
// longer sees; the streams opened with it, which would go on receiving that
// user's messages; and, through ClearHTMXSession, the tables' saved state.
func startBrowserOver(cfg *config.IridiumConfig, w http.ResponseWriter, r *http.Request) *http.Request {
	ctxbase.AddTrigger(w.Header(), "ClearHTMXSession", nil)
	name := cfg.AnonCookieName()
	last, err := r.Cookie(name)
	if err != nil {
		return r
	}
	broker := sse.From(r.Context())
	time.AfterFunc(streamsEndAfter, func() { broker.SendToSession(last.Value, sse.ReconnectEvent, nil) })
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

// sameToken reports whether a request sent the token.
func sameToken(sent, token string) bool {
	return sent != "" && subtle.ConstantTimeCompare([]byte(sent), []byte(token)) == 1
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
// becomes owner, at the browser's count'th change of user: derived from the
// token it had, so it is the same for every request that renews it, and
// unguessable without the app's key.
func renewedValue(cfg *config.IridiumConfig, purpose, token, owner, count string) string {
	return keyedHash(cfg, "iridium-csrf-renewal", purpose, token, owner, count)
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
