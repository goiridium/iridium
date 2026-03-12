package context

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/auth/user"
)

type CustomContext interface {
	GetWriter() http.ResponseWriter
	GetRequest() *http.Request
	GetPanelPath() string
	User() (user.IUser, bool)
	UserPtr() user.IUser
	GetAnonSession() string
}

type CustomSlugContext interface {
	CustomContext
	GetSlugId() string
}
