package gormstore

import (
	"reflect"
	"time"

	"github.com/iridiumgo/iridium/core/notification"
	"gorm.io/gorm"
)

// Store persists notification models that embed notification.Record. Models
// with different column mappings should provide their own PersistedStore.
type Store[T notification.PersistedModel] struct {
	db *gorm.DB
}

func New[T notification.PersistedModel](db *gorm.DB) *Store[T] {
	if db == nil {
		panic("persisted notification gorm database cannot be nil")
	}
	return &Store[T]{db: db}
}

func (s *Store[T]) AutoMigrate() error {
	return s.db.AutoMigrate(modelValue[T]())
}

func (s *Store[T]) Create(record T) error {
	return s.db.Create(record).Error
}

func (s *Store[T]) CreateMany(records []T) error {
	if len(records) == 0 {
		return nil
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(&records).Error
	})
}

func (s *Store[T]) List(userID uint, limit int) ([]T, error) {
	records := make([]T, 0, limit)
	err := s.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

func (s *Store[T]) Get(userID uint, id string) (T, error) {
	record := modelValue[T]().(T)
	result := s.db.Where("id = ? AND user_id = ?", id, userID).First(record)
	if result.Error != nil {
		var zero T
		if result.Error == gorm.ErrRecordNotFound {
			return zero, notification.ErrPersistedNotificationNotFound
		}
		return zero, result.Error
	}
	return record, nil
}

func (s *Store[T]) UnreadCount(userID uint) (int64, error) {
	var count int64
	err := s.db.Model(modelValue[T]()).
		Where("user_id = ? AND read_at IS NULL", userID).
		Count(&count).Error
	return count, err
}

func (s *Store[T]) Count(userID uint) (int64, error) {
	var count int64
	err := s.db.Model(modelValue[T]()).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}

func (s *Store[T]) MarkRead(userID uint, id string, readAt time.Time) error {
	result := s.db.Model(modelValue[T]()).
		Where("id = ? AND user_id = ?", id, userID).
		Update("read_at", readAt)
	return mutationError(result)
}

func (s *Store[T]) MarkAllRead(userID uint, readAt time.Time) error {
	return s.db.Model(modelValue[T]()).
		Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", readAt).Error
}

func (s *Store[T]) Delete(userID uint, id string) error {
	result := s.db.Where("id = ? AND user_id = ?", id, userID).Delete(modelValue[T]())
	return mutationError(result)
}

func (s *Store[T]) DeleteAll(userID uint) error {
	return s.db.Where("user_id = ?", userID).Delete(modelValue[T]()).Error
}

func modelValue[T notification.PersistedModel]() any {
	typeOf := reflect.TypeFor[T]()
	if typeOf.Kind() == reflect.Pointer {
		return reflect.New(typeOf.Elem()).Interface()
	}
	return reflect.New(typeOf).Interface()
}

func mutationError(result *gorm.DB) error {
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return notification.ErrPersistedNotificationNotFound
	}
	return nil
}
