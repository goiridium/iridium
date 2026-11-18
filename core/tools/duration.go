package tools

import (
	"runtime"
	"time"

	"github.com/goiridium/iridium/core/logger"
)

// Milliseconds returns d in whole milliseconds, for a builder that takes a
// time.Duration and sends the browser milliseconds.
//
// It refuses a positive d under a millisecond. No builder has a use for one,
// and it is what a bare number is: Debounce(300) compiles, as 300 nanoseconds,
// and would round to no debounce at all, as Timeout(5000) would round to a
// toast that never closes. That is an assert: a panic where internal asserts
// are on, which is where an app is built, and a logged error elsewhere.
func Milliseconds(d time.Duration) int64 {
	if d > 0 && d < time.Millisecond {
		builder := "a builder"
		if pc, _, _, ok := runtime.Caller(1); ok {
			if fn := runtime.FuncForPC(pc); fn != nil {
				builder = fn.Name()
			}
		}
		logger.Assert("%s was given a duration of %s, which rounds to no time at all. A bare number is nanoseconds: write %d*time.Millisecond, not %d.", builder, d, int64(d), int64(d))
	}
	return d.Milliseconds()
}
