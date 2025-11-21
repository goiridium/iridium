package collections_test

import (
	"sync"
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
)

func TestCowMap_Operations(t *testing.T) {
	m := collections.NewCowMap[string, int]()

	// Test Initial State
	if len(m.Load()) != 0 {
		t.Errorf("expected empty map, got len %d", len(m.Load()))
	}

	// Test Store and LoadByKey
	m.Store("foo", 100)
	val, found := m.LoadByKey("foo")
	if !found || val != 100 {
		t.Errorf("expected 100/true, got %v/%v", val, found)
	}

	// Test Overwrite
	m.Store("foo", 200)
	val, found = m.LoadByKey("foo")
	if val != 200 {
		t.Errorf("expected 200 after overwrite, got %v", val)
	}

	// Test New Key
	m.Store("bar", 300)
	val, found = m.LoadByKey("bar")
	if val != 300 {
		t.Errorf("expected 300, got %v", val)
	}

	// Ensure old key still exists
	val, _ = m.LoadByKey("foo")
	if val != 200 {
		t.Errorf("expected foo to remain 200, got %v", val)
	}
}

func TestCowMap_Concurrent(t *testing.T) {
	// This test is designed to run with `go test -race`
	m := collections.NewCowMap[int, int]()
	var wg sync.WaitGroup
	const workers = 100
	const writesPerWorker = 100

	// Concurrent Writers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < writesPerWorker; j++ {
				key := (id * writesPerWorker) + j
				m.Store(key, j)
			}
		}(i)
	}

	// Concurrent Readers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < writesPerWorker; j++ {
				// Just ensure we can read without panicking
				_ = m.Load()
			}
		}()
	}

	wg.Wait()

	// Verify final count
	finalMap := m.Load()
	expectedLen := workers * writesPerWorker
	if len(finalMap) != expectedLen {
		t.Errorf("expected map len %d, got %d", expectedLen, len(finalMap))
	}
}
