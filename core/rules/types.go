package rules

import (
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
)
import "github.com/iridiumgo/iridium/core"

// ValidationCallback represents the function signature for field validation
type ValidationCallback func(ctx ctxRules.ICtxRule, value []string) (bool, string)
type CustomValidationCallback[M core.Model] func(ctx *ctxPage.Field[M], value string) (bool, string)
type CustomArrValidationCallback[M core.Model] func(ctx *ctxPage.Field[M], value []string) (bool, string)

type Rule struct {
	ValidationCallback      ValidationCallback
	DeterminesRequiredState bool
}

type CustomRule[M core.Model] struct {
	ValidationCallback      CustomArrValidationCallback[M]
	DeterminesRequiredState bool
}
