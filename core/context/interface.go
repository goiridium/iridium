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
	GetRouteValue(name string) string
	Param(name string) string
	IntParam(name string, minValue, maxValue int) (int, error)
}
