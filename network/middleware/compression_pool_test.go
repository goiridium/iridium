package middleware

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func compressedPage(tb testing.TB, handler http.Handler) string {
	tb.Helper()
	r := httptest.NewRequest(http.MethodGet, "/admin", nil)
	r.Header.Set("Accept-Encoding", "gzip")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if got := w.Header().Get("Content-Encoding"); got != "gzip" {
		tb.Fatalf("Content-Encoding = %q, want gzip", got)
	}
	reader, err := gzip.NewReader(w.Body)
	if err != nil {
		tb.Fatalf("gzip reader: %v", err)
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		tb.Fatalf("read gzip body: %v", err)
	}
	return string(body)
}

func pageHandler(body string) http.Handler {
	return Compression(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, body)
	}))
}

// Compression made a new gzip writer for every compressed response, and a
// gzip writer allocates its whole compression state: over 800 kB for a 4 kB
// page. The writers are kept between responses.
func TestCompressionReusesItsGzipWriters(t *testing.T) {
	if raceDetector {
		t.Skip("the race detector makes sync.Pool drop a share of what is put back, so reuse can't be measured")
	}
	handler := pageHandler(strings.Repeat("<p>row</p>", 400))
	result := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			compressedPage(b, handler)
		}
	})
	if perResponse := result.AllocedBytesPerOp(); perResponse > 200_000 {
		t.Fatalf("a compressed response allocated %d bytes, want under 200000", perResponse)
	}
}

// A writer taken from the pool must carry nothing of the response it last
// compressed, also when responses overlap.
func TestCompressionKeepsResponsesApartWhenWritersAreReused(t *testing.T) {
	var wg sync.WaitGroup
	for worker := range 8 {
		wg.Go(func() {
			for i := range 50 {
				want := strings.Repeat(fmt.Sprintf("<p>worker %d page %d</p>", worker, i), 60)
				if got := compressedPage(t, pageHandler(want)); got != want {
					t.Errorf("worker %d page %d: the body came back changed", worker, i)
					return
				}
			}
		})
	}
	wg.Wait()
}

// A write after the response is closed must not reach a writer that is back
// in the pool, where it would land in another response.
func TestCompressionRefusesAWriteAfterTheResponseIsClosed(t *testing.T) {
	var kept http.ResponseWriter
	handler := Compression(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		kept = w
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, strings.Repeat("<p>row</p>", 400))
	}))
	compressedPage(t, handler)
	if _, err := kept.Write([]byte("late")); err == nil {
		t.Fatal("a write after the response closed was accepted")
	}
}

func BenchmarkCompressedResponse(b *testing.B) {
	handler := pageHandler(strings.Repeat("<p>row</p>", 400))
	b.ReportAllocs()
	for b.Loop() {
		compressedPage(b, handler)
	}
}
