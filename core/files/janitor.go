package files

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/goiridium/iridium/core/logger"
)

const DEFAULT_INTERVAL = 30 * time.Minute
const DEFAULT_MAX_AGE = 24 * time.Hour

// janitorMu guards janitorStop so StartJanitor can be called repeatedly
// (e.g. on hot reload or from tests) without leaking tickers/goroutines.
var (
	janitorMu   sync.Mutex
	janitorStop chan struct{}
)

// StartJanitor launches a background goroutine that walks `path` every
// `intervals[0]` (default 30 minutes) and deletes files older than
// `intervals[1]` (default 24 hours). Calling StartJanitor a second time
// stops the previous janitor before starting the new one.
//
// Intended for sweeping the temp-upload directory of abandoned pending
// files. Do not point it at a directory containing files you want to keep.
func (l *LocalFileUploader) StartJanitor(path string, intervals ...time.Duration) *LocalFileUploader {
	var interval, maxAge time.Duration
	if len(intervals) > 0 {
		interval = intervals[0]
	} else {
		interval = DEFAULT_INTERVAL
	}
	if len(intervals) > 1 {
		maxAge = intervals[1]
	} else {
		maxAge = DEFAULT_MAX_AGE
	}

	janitorMu.Lock()
	if janitorStop != nil {
		close(janitorStop)
	}
	stop := make(chan struct{})
	janitorStop = stop
	janitorMu.Unlock()

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				l.cleanupOldFiles(path, maxAge)
			}
		}
	}()
	return l
}

// StopJanitor halts the background cleanup goroutine started by
// StartJanitor, if one is running. Safe to call when no janitor is active.
func StopJanitor() {
	janitorMu.Lock()
	defer janitorMu.Unlock()
	if janitorStop != nil {
		close(janitorStop)
		janitorStop = nil
	}
}

func (l *LocalFileUploader) cleanupOldFiles(root string, maxAge time.Duration) {
	now := time.Now()

	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		if now.Sub(info.ModTime()) > maxAge {
			if err := os.Remove(path); err != nil {
				logger.Error("janitor: failed to remove %s: %s", path, err.Error())
				return nil
			}
			logger.Debug("Janitor: Cleaned up expired temp file: %s", path)
		}
		return nil
	})
}
