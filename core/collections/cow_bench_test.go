package collections_test

import (
	"strconv"
	"testing"

	"github.com/goiridium/iridium/core/collections"
)

func fillCowMap(keys []string) *collections.CowMap[string, any] {
	m := collections.NewCowMap[string, any]()
	for _, k := range keys {
		// A registration checks for the key before it stores.
		_, _ = m.LoadByKey(k)
		m.Store(k, k)
	}
	return m
}

func cowKeys(n int) []string {
	keys := make([]string, n)
	for i := range keys {
		keys[i] = "k" + strconv.Itoa(i)
	}
	return keys
}

// Every Store copied the whole map, so filling one was quadratic: the
// registry's 2,000 entries copied 134 MB at start-up. Writes wait until the
// next read of the whole map and are copied in once.
func TestCowMapFillDoesNotCopyTheMapPerWrite(t *testing.T) {
	keys := cowKeys(2000)
	result := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			if got := len(fillCowMap(keys).Load()); got != len(keys) {
				b.Fatalf("len = %d, want %d", got, len(keys))
			}
		}
	})
	if perFill := result.AllocedBytesPerOp(); perFill > 4_000_000 {
		t.Fatalf("filling 2000 entries allocated %d bytes, want under 4000000", perFill)
	}
}

func TestCowMapShowsAWriteAtOnceAndLeavesEarlierMapsAlone(t *testing.T) {
	m := collections.NewCowMap[string, int]()
	m.Store("a", 1)
	if v, ok := m.LoadByKey("a"); !ok || v != 1 {
		t.Fatalf("LoadByKey after Store = %d, %v", v, ok)
	}
	before := m.Load()
	if before["a"] != 1 {
		t.Fatalf("Load after Store = %v", before)
	}

	m.Store("a", 2)
	m.Store("b", 3)
	if v, _ := m.LoadByKey("a"); v != 2 {
		t.Fatalf("LoadByKey after overwrite = %d, want 2", v)
	}
	if v, ok := m.LoadByKey("missing"); ok {
		t.Fatalf("LoadByKey of a missing key = %d, true", v)
	}
	after := m.Load()
	if after["a"] != 2 || after["b"] != 3 || len(after) != 2 {
		t.Fatalf("Load after more writes = %v", after)
	}
	if before["a"] != 1 || len(before) != 1 {
		t.Fatalf("a map handed out earlier changed: %v", before)
	}
}

func BenchmarkCowMapFill(b *testing.B) {
	for _, n := range []int{500, 2000, 8000} {
		keys := cowKeys(n)
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				fillCowMap(keys).Load()
			}
		})
	}
}

func BenchmarkCowMapRead(b *testing.B) {
	m := fillCowMap(cowKeys(2000))
	m.Load()
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Load()["k1000"]
	}
}
