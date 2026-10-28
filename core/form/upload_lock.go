package form

import "sync"

// draftUploads serialises each draft's uploads. An upload checks the draft's
// limits against the files it has already uploaded and then stores its own,
// so uploads sent together (FilePond sends several at once) would all pass
// the check before any was stored. Drafts do not wait for one another, and a
// draft's lock is dropped once no upload holds or waits for it.
var draftUploads = struct {
	sync.Mutex
	locks map[string]*draftUploadLock
}{locks: map[string]*draftUploadLock{}}

type draftUploadLock struct {
	sync.Mutex
	// users counts the uploads holding or waiting for the lock.
	users int
}

// lockDraftUploads waits for the draft's other uploads and returns the unlock.
func lockDraftUploads(owner string) func() {
	draftUploads.Lock()
	lock := draftUploads.locks[owner]
	if lock == nil {
		lock = &draftUploadLock{}
		draftUploads.locks[owner] = lock
	}
	lock.users++
	draftUploads.Unlock()

	lock.Lock()
	return func() {
		lock.Unlock()
		draftUploads.Lock()
		lock.users--
		if lock.users == 0 {
			delete(draftUploads.locks, owner)
		}
		draftUploads.Unlock()
	}
}
