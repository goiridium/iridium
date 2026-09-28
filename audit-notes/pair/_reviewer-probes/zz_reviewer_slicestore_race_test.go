package slicestore_test

import (
	"sync"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/notification/slicestore"
)

// Only the concurrent half of TestListedRecordsDoNotChangeUnderTheReader, so
// the race detector gets to run on the old store (the first half fails first).
func TestReviewerSliceStoreRaceOnly(t *testing.T) {
	records := []*notification.Record{
		{ID: "2", UserID: 7, Title: "Invoice due", CreatedAt: time.Now()},
	}
	store := slicestore.New(&records, nil)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 200 {
			_ = store.MarkRead(7, "2", time.Now())
		}
	}()
	for range 200 {
		page, _ := store.List(7, 10)
		for _, record := range page {
			_ = record.GetNotificationReadAt()
		}
	}
	wg.Wait()
}
