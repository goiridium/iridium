package rules

import (
	"math"
	"regexp"
	"strconv"
	"unicode/utf8"

	"github.com/asosick/iridium/core/context"
)

// Go
func regexAll[Context context.CustomContext](rx *regexp.Regexp, msg string) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
func printableSet[Context context.CustomContext](fn func(r rune), asciiOnly, printableOnly bool) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
func cmpFloatAll[Context context.CustomContext](okFn func(float64) bool, msg string) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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

type set[T comparable] map[T]struct{}

func setOf[T comparable](xs ...T) set[T] {
	m := set[T]{}
	for _, x := range xs {
		m[x] = struct{}{}
	}
	return m
}

func MinLength[Context context.CustomContext](min int) ValidationCallback[Context] {
	return func(ctx Context, value []string) (bool, string) {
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

func MaxLength[Context context.CustomContext](max int) ValidationCallback[Context] {
	return func(ctx Context, value []string) (bool, string) {
		for _, v := range value {
			if utf8.RuneCountInString(v) > max {
				return false, "All values must be no more than " + strconv.Itoa(max) + " characters long"
			}
		}
		return true, ""
	}
}

func Length[Context context.CustomContext](exact int) ValidationCallback[Context] {
	return func(ctx Context, value []string) (bool, string) {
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
