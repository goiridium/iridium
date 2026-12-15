package config

import (
	"sync"

	"github.com/gorilla/sessions"
)

// cookieStores keeps the cookie store of each pair of keys (CookieStore).
var cookieStores sync.Map

// CookieStore is the store Iridium keeps its cookies in (the session, the
// CSRF token, the form binding): signed with AppKey and encrypted with
// AppEncryptionKey. Configs with the same keys share one, so leave its
// options alone: each cookie's are CookieOptions. Without keys it keeps no
// cookie.
func (c *IridiumConfig) CookieStore() *sessions.CookieStore {
	keys := [2]string{c.AppKey, c.AppEncryptionKey}
	if store, ok := cookieStores.Load(keys); ok {
		return store.(*sessions.CookieStore)
	}
	appKey, encryptKey := c.GetBase64Keys()
	store, _ := cookieStores.LoadOrStore(keys, sessions.NewCookieStore(appKey, encryptKey))
	return store.(*sessions.CookieStore)
}
