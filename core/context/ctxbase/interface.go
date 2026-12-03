package ctxbase

import (
	"net/http"

	"github.com/goiridium/iridium/core/auth/user"
)

type CustomContext interface {
	GetWriter() http.ResponseWriter
	GetRequest() *http.Request
	PanelPath() string
	User() (user.IUser, bool)
	AnonSession() string
	Param(name string) string
	IntParam(name string, minValue, maxValue int) (int, error)
}
