package rules

import (
	"math"
	"regexp"
	"strconv"
	"unicode/utf8"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
)

// Go
func regexAll[M core.Model](rx *regexp.Regexp, msg string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			if !rx.MatchString(s) {
				return false, msg
			}
		}
		return true, ""
	}
}
func printableSet[M core.Model](fn func(r rune), asciiOnly, printableOnly bool) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			for _, r := range s {
				if asciiOnly && r > 127 {
					return false, "Must be ASCII"
				}
				if printableOnly && (r < 32 || r == 127) {
					return false, "Must be printable"
				}
				fn(r)
			}
		}
		return true, ""
	}
}
func cmpFloatAll[M core.Model](okFn func(float64) bool, msg string) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if s == "" {
				continue
			}
			n, err := strconv.ParseFloat(s, 64)
			if err != nil || !okFn(n) {
				return false, msg
			}
		}
		return true, ""
	}
}
func fmtFloat(f float64) string {
	if math.Trunc(f) == f {
		return strconv.FormatInt(int64(f), 10)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func MinLength[M core.Model](min int) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], value []string) (bool, string) {
		for _, v := range value {
			if v == "" {
				continue
			}
			if utf8.RuneCountInString(v) < min {
				return false, "All values must be at least " + strconv.Itoa(min) + " characters long"
			}
		}
		return true, ""
	}
}

func MaxLength[M core.Model](max int) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], value []string) (bool, string) {
		for _, v := range value {
			if utf8.RuneCountInString(v) > max {
				return false, "All values must be no more than " + strconv.Itoa(max) + " characters long"
			}
		}
		return true, ""
	}
}

func Length[M core.Model](exact int) ValidationCallback[M] {
	return func(ctx *ctxPage.FieldContext[M], value []string) (bool, string) {
		for _, v := range value {
			if v == "" {
				continue
			}
			if utf8.RuneCountInString(v) != exact {
				return false, "All values must be exactly " + strconv.Itoa(exact) + " characters long"
			}
		}
		return true, ""
	}
}
