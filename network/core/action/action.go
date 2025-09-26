package action

import (
	"github.com/iridiumgo/iridium/core/action"
	"github.com/iridiumgo/iridium/network/wrapper"
)

func RegisterActionRoutes(mux wrapper.IMux, headerActionsArr []action.IResolvableAction) {
	for _, a := range headerActionsArr {
		mux.HandleFunc(a.GetSlug(), a.HandleRegisterFunc)
	}
}
