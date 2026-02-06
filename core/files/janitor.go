package files

import (
	"os"
	"path/filepath"
	"time"

	"github.com/iridiumgo/iridium/core/logger"
)

const DEFAULT_INTERVAL = 30 * time.Minute
const DEFAULT_MAX_AGE = 24 * time.Hour

func (l *LocalFileUploader[T]) StartJanitor(path string, intervals ...time.Duration) *LocalFileUploader[T] {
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

	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			l.cleanupOldFiles(path, maxAge)
		}
	}()
	return l
}

func (l *LocalFileUploader[T]) cleanupOldFiles(root string, maxAge time.Duration) {
	now := time.Now()

	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		if now.Sub(info.ModTime()) > maxAge {
			os.Remove(path)
			logger.Info("Janitor: Cleaned up expired temp file: %s", path)
		}
		return nil
	})
}
