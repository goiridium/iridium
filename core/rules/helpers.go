package rules

import (
	"regexp"
	"strconv"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

func regexAll[M core.Model](rx *regexp.Regexp, msg string) *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], value []string) (bool, string) {
			for _, v := range value {
				if v == "" {
					continue
				}
				if !rx.MatchString(v) {
					return false, msg
				}
			}
			return true, ""
		},
	}
}

func cmpFloatAll[M core.Model](cmp func(float64) bool, msg string) *Rule[M] {
	return &Rule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], v []string) (bool, string) {
			for _, s := range v {
				if s == "" {
					continue
				}
				n, err := strconv.ParseFloat(s, 64)
				if err != nil || !cmp(n) {
					return false, msg
				}
			}
			return true, ""
		},
	}
}

func fmtFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
