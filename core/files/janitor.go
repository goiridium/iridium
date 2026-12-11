package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/goiridium/iridium/core/logger"
)

const DEFAULT_INTERVAL = 30 * time.Minute
const DEFAULT_MAX_AGE = 24 * time.Hour

// StartJanitor launches a background goroutine that walks `path` every
// `intervals[0]` (default 30 minutes) and deletes files older than
// `intervals[1]` (default 24 hours). Calling StartJanitor again on the same
// uploader stops its previous janitor first; another uploader's (another
// app's) keeps running.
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

	l.janitorMu.Lock()
	if l.janitorStop != nil {
		close(l.janitorStop)
	}
	stop := make(chan struct{})
	l.janitorStop = stop
	l.janitorMu.Unlock()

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

// StopJanitor halts the background cleanup goroutine the uploader's
// StartJanitor started, if one is running. Safe to call when no janitor is
// active.
func (l *LocalFileUploader) StopJanitor() {
	l.janitorMu.Lock()
	defer l.janitorMu.Unlock()
	if l.janitorStop != nil {
		close(l.janitorStop)
		l.janitorStop = nil
	}
}

func (l *LocalFileUploader) cleanupOldFiles(root string, maxAge time.Duration) {
	if err := SweepTemp(root, maxAge); err != nil {
		logger.Error("janitor: %s", err.Error())
	}
}

// SweepTemp deletes the files under root, the temp-upload directory, last
// changed more than olderThan ago, and the emptied directories below root:
// uploads abandoned before their form was saved. It is the janitor's sweep,
// run once, for an app that schedules it itself (one sweep per server, as
// each server keeps its own uploads). A missing root has nothing to sweep.
// Do not point it at a directory holding files you want to keep.
func SweepTemp(root string, olderThan time.Duration) error {
	if _, err := os.Stat(root); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	cutoff := time.Now().Add(-olderThan)
	var directories []string
	var failed []error
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			failed = append(failed, err)
			return nil
		}
		if entry.IsDir() {
			if path != root {
				directories = append(directories, path)
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil || !info.ModTime().Before(cutoff) {
			return nil
		}
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			failed = append(failed, err)
			return nil
		}
		logger.Debug("janitor: removed expired temp file %s", path)
		return nil
	})
	if err != nil {
		failed = append(failed, err)
	}
	// Deepest first, so a directory emptied of its directories goes too. A
	// directory made since the cutoff may be about to receive an upload.
	for i := len(directories) - 1; i >= 0; i-- {
		info, err := os.Stat(directories[i])
		if err != nil || !info.ModTime().Before(cutoff) {
			continue
		}
		_ = os.Remove(directories[i]) // fails, harmlessly, when not empty
	}
	return errors.Join(failed...)
}
