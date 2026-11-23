//go:build !race

package middleware

// raceDetector reports whether the tests run under the race detector, which
// changes what allocation measurements see.
const raceDetector = false
