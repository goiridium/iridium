package context

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap/auth"
)

type CustomContext interface {
	GetWriter() http.ResponseWriter
	GetRequest() *http.Request
	GetPanelPath() string
	User() (auth.IUser, bool)
	UserPtr() auth.IUser
	GetOrSetSessionID() string
}

type CustomSlugContext interface {
	CustomContext
	GetSlugId() string
}
