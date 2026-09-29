package asset

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"testing/fstest"
)

// FileAsset.ContentType and Header changed the asset the registry holds
// without its lock, while the file's handler read the same fields and ranged
// over the header map: calling them after the server started was a data race
// (and a concurrent map read and write the runtime can end the process for).
// Run it with -race; the rounds make the detector see the overlap reliably.
func TestFileAssetOptionsCanChangeWhileItIsServed(t *testing.T) {
	file := File("/zz-options.txt", fstest.MapFS{"options.txt": &fstest.MapFile{Data: []byte("x")}}, "options.txt")
	t.Cleanup(func() {
		reg.mu.Lock()
		delete(reg.files, "/zz-options.txt")
		reg.mu.Unlock()
	})
	file.Header("X-Initial", "1")
	mux := http.NewServeMux()
	RegisterRoutes(mux)

	for range 10 {
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 2000 {
				file.Header("X-Count", strconv.Itoa(i)).ContentType("text/plain")
			}
		}()
		for range 2000 {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/zz-options.txt", nil))
			if rec.Code != http.StatusOK || rec.Header().Get("X-Initial") != "1" {
				t.Fatalf("status %d, headers %v", rec.Code, rec.Header())
			}
		}
		wg.Wait()
	}
}
