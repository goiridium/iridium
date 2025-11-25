package auth

import (
	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/config"
)

var Store = sessions.NewCookieStore([]byte(config.Config.AppKey))
