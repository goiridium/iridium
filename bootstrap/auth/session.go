package auth

import "github.com/gorilla/sessions"

var Store = sessions.NewCookieStore([]byte("LMAOO"))
