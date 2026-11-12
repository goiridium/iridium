package driver

import (
	"context"
	"net/http"
	"reflect"
	"strings"
	"sync"
)

// A record page looked its record up once for the page and again for the
// form on it, the same query twice in one request. recordMemo remembers what
// GetModelFromRequest found during one request so the second lookup is
// answered from the first.

type recordMemoContextKey struct{}

type recordMemoKey struct {
	driver        any
	param         string
	id            string
	relationships string
}

type recordMemo struct {
	mu      sync.Mutex
	records map[recordMemoKey]any
}

// WithRecordMemo returns a context in which GetModelFromRequest looks a
// record up once per request. Only requests that read (GET and HEAD) use it,
// and only for the same driver value, route parameter, ID and relationships,
// so a driver resolved anew for each request, or one scoped differently, is
// asked again. Each caller gets its own copy of the record; what the record
// points at (loaded relationships) is shared between the copies.
//
// A record changed through the driver later in the same GET request is not
// seen by a later lookup in that request.
func WithRecordMemo(ctx context.Context) context.Context {
	if ctx.Value(recordMemoContextKey{}) != nil {
		return ctx
	}
	return context.WithValue(ctx, recordMemoContextKey{}, &recordMemo{})
}

// requestRecordMemo returns the request's memo and the key for this lookup,
// or a nil memo when the lookup must go to the driver.
func requestRecordMemo(r *http.Request, param, id string, driver any, relationships []string) (*recordMemo, recordMemoKey) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return nil, recordMemoKey{}
	}
	memo, _ := r.Context().Value(recordMemoContextKey{}).(*recordMemo)
	if memo == nil {
		return nil, recordMemoKey{}
	}
	// A driver that is not comparable (a struct holding a slice or a func)
	// can't be a map key.
	if t := reflect.TypeOf(driver); t == nil || !t.Comparable() {
		return nil, recordMemoKey{}
	}
	return memo, recordMemoKey{
		driver:        driver,
		param:         param,
		id:            id,
		relationships: strings.Join(relationships, "\x00"),
	}
}

func loadMemoRecord[T any](memo *recordMemo, key recordMemoKey) (*T, bool) {
	memo.mu.Lock()
	defer memo.mu.Unlock()
	stored, ok := memo.records[key].(*T)
	if !ok || stored == nil {
		return nil, false
	}
	cpy := *stored
	return &cpy, true
}

func storeMemoRecord[T any](memo *recordMemo, key recordMemoKey, record *T) {
	// A copy, so what the first caller does to its record stays its own.
	cpy := *record
	memo.mu.Lock()
	defer memo.mu.Unlock()
	if memo.records == nil {
		memo.records = make(map[recordMemoKey]any)
	}
	memo.records[key] = &cpy
}
