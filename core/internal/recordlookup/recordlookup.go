// Package recordlookup logs failed lookups of the record an action runs on.
package recordlookup

import (
	"errors"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
)

// Log records a failed lookup. Callers answer both cases with 404, but only a
// record that no longer exists (deleted by someone else, or out of the
// driver's scope) is routine; any other error is a driver failure and is
// logged as an error so it is not mistaken for a stale row.
func Log(action string, err error) {
	if Missing(err) {
		logger.Debug("%s: record no longer exists: %v", action, err)
		return
	}
	// RecordLookupError keeps the driver's error out of its message (it can
	// reach the client); the server log needs it.
	cause := err
	var lookup *driver.RecordLookupError
	if errors.As(err, &lookup) && lookup.Err != nil {
		cause = lookup.Err
	}
	logger.Error("%s: record lookup failed: %v", action, cause)
}

// Missing reports whether err means the record does not exist: the driver
// returned driver.ErrNotFound, or it returned no record and no error.
func Missing(err error) bool {
	if errors.Is(err, driver.ErrNotFound) {
		return true
	}
	var lookup *driver.RecordLookupError
	return errors.As(err, &lookup) && lookup.Err == nil
}
