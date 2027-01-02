package config

import (
	"sync"

	"github.com/gorilla/sessions"
)

// cookieStores keeps the cookie store of each cookieStoreKey (CookieStore).
var cookieStores sync.Map

// cookieStoreKey is what two configs that share a store have in common.
type cookieStoreKey struct {
	appKey, appEncryptionKey string
	maxAge                   int
}

// defaultCookieMaxAge is how old a cookie of the store may be, in seconds,
// before it is refused, unless sessions last longer.
const defaultCookieMaxAge = 30 * 24 * 60 * 60

// CookieStore is the store Iridium keeps its cookies in (the session, the
// CSRF token, the form binding): signed with AppKey and encrypted with
// AppEncryptionKey. It refuses a cookie written more than 30 days ago, or
// more than SessionMaxAge where that is longer. Configs with the same keys
// and SessionMaxAge share one, so leave its options alone: each cookie's are
// CookieOptions. Without keys it keeps no cookie.
func (c *IridiumConfig) CookieStore() *sessions.CookieStore {
	key := cookieStoreKey{c.AppKey, c.AppEncryptionKey, max(defaultCookieMaxAge, c.GetSessionMaxAge())}
	if store, ok := cookieStores.Load(key); ok {
		return store.(*sessions.CookieStore)
	}
	appKey, encryptKey := c.GetBase64Keys()
	store := sessions.NewCookieStore(appKey, encryptKey)
	store.MaxAge(key.maxAge)
	shared, _ := cookieStores.LoadOrStore(key, store)
	return shared.(*sessions.CookieStore)
}
