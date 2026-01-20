package rules

import (
	"regexp"
	"strconv"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
)

func regexAll(rx *regexp.Regexp, msg string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, v := range value {
				if v == "" {
					continue
				}
				if !rx.MatchString(v) {
					return false, w(msg)
				}
			}
			return true, []string{}
		},
	}
}

func cmpFloatAll(cmp func(float64) bool, msg string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, []string) {
			for _, s := range value {
				if s == "" {
					continue
				}
				n, err := strconv.ParseFloat(s, 64)
				if err != nil || !cmp(n) {
					return false, w(msg)
				}
			}
			return true, []string{}
		},
	}
}

func fmtFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
