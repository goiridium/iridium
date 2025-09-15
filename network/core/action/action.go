package action

import (
	"github.com/asosick/iridium/core/action"
	"github.com/asosick/iridium/network/wrapper"
)

func RegisterActionRoutes(mux wrapper.IMux, headerActionsArr []action.IResolvableAction) {
	for _, a := range headerActionsArr {
		mux.HandleFunc(a.GetSlug(), a.HandleRegisterFunc)
	}
}
