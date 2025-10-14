package actions

import (
	"net/http"

	"github.com/iridiumgo/iridium/core/context"
)

type IActionResolvable[Context context.CustomContext] interface {
	IAction[Context]
	ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) IActionConcrete
}

type IActionConcrete interface {
	GetName() string
}
