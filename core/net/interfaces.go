package net

import (
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type NetRegisterable interface {
	RegisterRoutes(mux wrapper.IMux)
	SetSlug(slug string)
	GetActionable() *traits.Actionable
}
