package form

import (
	"testing"
	"time"
)

// A draft's uploads take turns, other drafts' do not wait for them, and the
// lock is dropped once the last upload releases it.
func TestDraftUploadLocksAreHeldPerDraftAndDropped(t *testing.T) {
	unlockA := lockDraftUploads("draft-a")

	otherDraft := make(chan struct{})
	go func() {
		lockDraftUploads("draft-b")()
		close(otherDraft)
	}()
	select {
	case <-otherDraft:
	case <-time.After(time.Second):
		t.Fatal("another draft waited for this draft's upload")
	}

	sameDraft := make(chan struct{})
	go func() {
		lockDraftUploads("draft-a")()
		close(sameDraft)
	}()
	select {
	case <-sameDraft:
		t.Fatal("a second upload of the draft did not wait for the first")
	case <-time.After(50 * time.Millisecond):
	}
	unlockA()
	<-sameDraft

	draftUploads.Lock()
	defer draftUploads.Unlock()
	if len(draftUploads.locks) != 0 {
		t.Fatalf("locks left after every upload finished: %v", draftUploads.locks)
	}
}
