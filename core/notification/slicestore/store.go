package slicestore

import (
	"context"
	"reflect"
	"sort"
	"sync"
	"time"

	"github.com/goiridium/iridium/core/notification"
)

// Store is a concurrency-safe persisted notification store backed by a slice.
// Mutations update the caller-owned slice in place.
type Store[T notification.PersistedModel] struct {
	records *[]T
	mu      *sync.RWMutex
}

func New[T notification.PersistedModel](records *[]T, mu *sync.RWMutex) *Store[T] {
	if records == nil {
		panic("persisted notification slice cannot be nil")
	}
	if mu == nil {
		mu = &sync.RWMutex{}
	}
	return &Store[T]{records: records, mu: mu}
}

func (s *Store[T]) Create(_ context.Context, record T) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	*s.records = append(*s.records, record)
	return nil
}

func (s *Store[T]) CreateMany(_ context.Context, records []T) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	*s.records = append(*s.records, records...)
	return nil
}

func (s *Store[T]) List(_ context.Context, userID string, limit int) ([]T, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]T, 0, len(*s.records))
	for _, record := range *s.records {
		if record.GetNotificationUserID() == userID {
			result = append(result, snapshot(record))
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].GetNotificationCreatedAt().After(result[j].GetNotificationCreatedAt())
	})
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (s *Store[T]) Get(_ context.Context, userID string, id string) (T, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, record := range *s.records {
		if record.GetNotificationUserID() == userID && record.GetNotificationID() == id {
			return snapshot(record), nil
		}
	}
	var zero T
	return zero, notification.ErrPersistedNotificationNotFound
}

// snapshot copies a stored record for a reader. Records are pointers the
// store keeps mutating under its lock (MarkRead sets ReadAt), while a caller
// reads what List or Get returned after the lock is released, so handing out
// the stored pointer is a data race. The copy is shallow: the store replaces
// the fields it changes instead of writing through them.
func snapshot[T notification.PersistedModel](record T) T {
	value := reflect.ValueOf(record)
	if value.Kind() != reflect.Pointer || value.IsNil() || value.Elem().Kind() != reflect.Struct {
		return record
	}
	copied := reflect.New(value.Elem().Type())
	copied.Elem().Set(value.Elem())
	return copied.Interface().(T)
}

func (s *Store[T]) UnreadCount(_ context.Context, userID string) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var count int64
	for _, record := range *s.records {
		if record.GetNotificationUserID() == userID && record.GetNotificationReadAt() == nil {
			count++
		}
	}
	return count, nil
}

func (s *Store[T]) Count(_ context.Context, userID string) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var count int64
	for _, record := range *s.records {
		if record.GetNotificationUserID() == userID {
			count++
		}
	}
	return count, nil
}

func (s *Store[T]) MarkRead(_ context.Context, userID string, id string, readAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, record := range *s.records {
		if record.GetNotificationUserID() == userID && record.GetNotificationID() == id {
			record.SetNotificationReadAt(&readAt)
			return nil
		}
	}
	return notification.ErrPersistedNotificationNotFound
}

func (s *Store[T]) MarkAllRead(_ context.Context, userID string, readAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, record := range *s.records {
		if record.GetNotificationUserID() == userID && record.GetNotificationReadAt() == nil {
			value := readAt
			record.SetNotificationReadAt(&value)
		}
	}
	return nil
}

func (s *Store[T]) Delete(_ context.Context, userID string, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, record := range *s.records {
		if record.GetNotificationUserID() == userID && record.GetNotificationID() == id {
			copy((*s.records)[i:], (*s.records)[i+1:])
			var zero T
			(*s.records)[len(*s.records)-1] = zero
			*s.records = (*s.records)[:len(*s.records)-1]
			return nil
		}
	}
	return notification.ErrPersistedNotificationNotFound
}

func (s *Store[T]) DeleteAll(_ context.Context, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := (*s.records)[:0]
	for _, record := range *s.records {
		if record.GetNotificationUserID() != userID {
			kept = append(kept, record)
		}
	}
	clear((*s.records)[len(kept):])
	*s.records = kept
	return nil
}
