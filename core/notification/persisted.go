package notification

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/network/sse"
	"github.com/google/uuid"
)

const DefaultPersistedLimit = 50

var (
	ErrPersistedNotificationsDisabled = errors.New("persisted notifications are not configured")
	ErrPersistedNotificationNotFound  = errors.New("persisted notification not found")
	ErrPersistedNotificationRecipient = errors.New("persisted notifications require a recipient")
)

// PersistedModel is the storage contract for an inbox notification. Embedding
// Record is the simplest way for an application model to satisfy it.
type PersistedModel interface {
	GetNotificationID() string
	SetNotificationID(string)
	GetNotificationUserID() string
	SetNotificationUserID(string)
	GetNotificationTitle() string
	SetNotificationTitle(string)
	GetNotificationDescription() string
	SetNotificationDescription(string)
	GetNotificationType() string
	SetNotificationType(string)
	GetNotificationCreatedAt() time.Time
	SetNotificationCreatedAt(time.Time)
	GetNotificationReadAt() *time.Time
	SetNotificationReadAt(*time.Time)
	GetNotificationActions() []ActionInvocation
	SetNotificationActions([]ActionInvocation)
}

// Record provides Iridium's persisted-notification fields. Applications may
// embed it in a model with their own fields and table name.
type Record struct {
	ID          string `gorm:"primaryKey;size:36"`
	UserID      string `gorm:"size:191;index:idx_ir_notifications_user_created,priority:1;not null"`
	Title       string `gorm:"not null"`
	Description string
	Type        string             `gorm:"size:32;not null"`
	CreatedAt   time.Time          `gorm:"index:idx_ir_notifications_user_created,priority:2;not null"`
	ReadAt      *time.Time         `gorm:"index"`
	Actions     []ActionInvocation `gorm:"serializer:json"`
}

// DatabaseNotification is the default GORM-ready model. Its concrete name
// keeps the default table specific while Record remains safe to embed.
type DatabaseNotification struct {
	Record
}

func (r *Record) GetNotificationID() string                       { return r.ID }
func (r *Record) SetNotificationID(value string)                  { r.ID = value }
func (r *Record) GetNotificationUserID() string                   { return r.UserID }
func (r *Record) SetNotificationUserID(value string)              { r.UserID = value }
func (r *Record) GetNotificationTitle() string                    { return r.Title }
func (r *Record) SetNotificationTitle(value string)               { r.Title = value }
func (r *Record) GetNotificationDescription() string              { return r.Description }
func (r *Record) SetNotificationDescription(value string)         { r.Description = value }
func (r *Record) GetNotificationType() string                     { return r.Type }
func (r *Record) SetNotificationType(value string)                { r.Type = value }
func (r *Record) GetNotificationCreatedAt() time.Time             { return r.CreatedAt }
func (r *Record) SetNotificationCreatedAt(value time.Time)        { r.CreatedAt = value }
func (r *Record) GetNotificationReadAt() *time.Time               { return r.ReadAt }
func (r *Record) SetNotificationReadAt(value *time.Time)          { r.ReadAt = value }
func (r *Record) GetNotificationActions() []ActionInvocation      { return r.Actions }
func (r *Record) SetNotificationActions(value []ActionInvocation) { r.Actions = value }

// PersistedStore is deliberately smaller than driver.IDriver. Inbox queries
// have ownership and read-state semantics that do not belong to table drivers.
//
// Every method takes the context of the request it runs for (the inbox's
// routes, the bell) or of the code persisting a notification, so a store can
// find its database there, as one in a transaction under test does, and stop
// when the request ends.
type PersistedStore[T PersistedModel] interface {
	Create(ctx context.Context, record T) error
	CreateMany(ctx context.Context, records []T) error
	List(ctx context.Context, userID string, limit int) ([]T, error)
	Count(ctx context.Context, userID string) (int64, error)
	UnreadCount(ctx context.Context, userID string) (int64, error)
	MarkRead(ctx context.Context, userID string, id string, readAt time.Time) error
	MarkAllRead(ctx context.Context, userID string, readAt time.Time) error
	Delete(ctx context.Context, userID string, id string) error
	DeleteAll(ctx context.Context, userID string) error
	Get(ctx context.Context, userID string, id string) (T, error)
}

// PersistedCentre is the type-erased application service used by panels and
// notification builders after a typed store has been registered at boot. Its
// methods pass ctx on to the store.
type PersistedCentre interface {
	Persist(ctx context.Context, value *Notification, recipient user.IUser) error
	PersistAll(ctx context.Context, value *Notification, recipients ...user.IUser) error
	List(ctx context.Context, userID string, limit int) ([]PersistedModel, error)
	Count(ctx context.Context, userID string) (int64, error)
	UnreadCount(ctx context.Context, userID string) (int64, error)
	MarkRead(ctx context.Context, userID string, id string) error
	MarkAllRead(ctx context.Context, userID string) error
	Delete(ctx context.Context, userID string, id string) error
	DeleteAll(ctx context.Context, userID string) error
	Get(ctx context.Context, userID string, id string) (PersistedModel, error)
}

type persistedCentre[T PersistedModel] struct {
	store   PersistedStore[T]
	factory func() T
	now     func() time.Time
}

// NewPersistedCentre keeps model creation typed while exposing a non-generic
// service that can be attached to an Iridium application and its panels.
func NewPersistedCentre[T PersistedModel](store PersistedStore[T], factory func() T) PersistedCentre {
	if store == nil {
		panic("persisted notification store cannot be nil")
	}
	if factory == nil {
		panic("persisted notification model factory cannot be nil")
	}
	return &persistedCentre[T]{store: store, factory: factory, now: time.Now}
}

func (c *persistedCentre[T]) Persist(ctx context.Context, value *Notification, recipient user.IUser) error {
	if value == nil {
		return errors.New("persisted notification cannot be nil")
	}
	if isNilRecipient(recipient) || recipient.GetID() == "" {
		return ErrPersistedNotificationRecipient
	}

	record, err := c.newRecord(value, recipient.GetID())
	if err != nil {
		return err
	}
	if err := c.store.Create(ctx, record); err != nil {
		return fmt.Errorf("persist notification: %w", err)
	}
	c.notifyChanged(ctx, recipient.GetID())
	return nil
}

func (c *persistedCentre[T]) PersistAll(ctx context.Context, value *Notification, recipients ...user.IUser) error {
	if value == nil {
		return errors.New("persisted notification cannot be nil")
	}

	unique := make(map[string]struct{}, len(recipients))
	userIDs := make([]string, 0, len(recipients))
	for _, recipient := range recipients {
		if isNilRecipient(recipient) || recipient.GetID() == "" {
			return ErrPersistedNotificationRecipient
		}
		if _, exists := unique[recipient.GetID()]; exists {
			continue
		}
		unique[recipient.GetID()] = struct{}{}
		userIDs = append(userIDs, recipient.GetID())
	}

	records := make([]T, 0, len(userIDs))
	for _, userID := range userIDs {
		record, err := c.newRecord(value, userID)
		if err != nil {
			return err
		}
		records = append(records, record)
	}
	if len(records) == 0 {
		return nil
	}
	if err := c.store.CreateMany(ctx, records); err != nil {
		return fmt.Errorf("persist notification for all recipients: %w", err)
	}
	// Only the recipients' inboxes changed; a broadcast would make every
	// connected client of every panel refetch its unread count.
	for _, userID := range userIDs {
		c.notifyChanged(ctx, userID)
	}
	return nil
}

func (c *persistedCentre[T]) newRecord(value *Notification, userID string) (T, error) {
	record := c.factory()
	modelValue := reflect.ValueOf(record)
	if !modelValue.IsValid() || ((modelValue.Kind() == reflect.Pointer || modelValue.Kind() == reflect.Interface) && modelValue.IsNil()) {
		var zero T
		return zero, errors.New("persisted notification model factory returned nil")
	}
	record.SetNotificationID(uuid.NewString())
	record.SetNotificationUserID(userID)
	record.SetNotificationTitle(value.TitleStr)
	record.SetNotificationDescription(value.DescriptionStr)
	record.SetNotificationType(value.TypeStr)
	record.SetNotificationCreatedAt(c.now().UTC())
	record.SetNotificationReadAt(nil)
	record.SetNotificationActions(value.ActionsArr)

	return record, nil
}

func (c *persistedCentre[T]) List(ctx context.Context, userID string, limit int) ([]PersistedModel, error) {
	if limit <= 0 {
		limit = DefaultPersistedLimit
	}
	records, err := c.store.List(ctx, userID, limit)
	if err != nil {
		return nil, err
	}
	result := make([]PersistedModel, len(records))
	for i := range records {
		result[i] = records[i]
	}
	return result, nil
}

func (c *persistedCentre[T]) UnreadCount(ctx context.Context, userID string) (int64, error) {
	return c.store.UnreadCount(ctx, userID)
}

func (c *persistedCentre[T]) Count(ctx context.Context, userID string) (int64, error) {
	return c.store.Count(ctx, userID)
}

func (c *persistedCentre[T]) Get(ctx context.Context, userID string, id string) (PersistedModel, error) {
	record, err := c.store.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (c *persistedCentre[T]) MarkRead(ctx context.Context, userID string, id string) error {
	if err := c.store.MarkRead(ctx, userID, id, c.now().UTC()); err != nil {
		return err
	}
	c.notifyChanged(ctx, userID)
	return nil
}

func (c *persistedCentre[T]) MarkAllRead(ctx context.Context, userID string) error {
	if err := c.store.MarkAllRead(ctx, userID, c.now().UTC()); err != nil {
		return err
	}
	c.notifyChanged(ctx, userID)
	return nil
}

func (c *persistedCentre[T]) Delete(ctx context.Context, userID string, id string) error {
	if err := c.store.Delete(ctx, userID, id); err != nil {
		return err
	}
	c.notifyChanged(ctx, userID)
	return nil
}

func (c *persistedCentre[T]) DeleteAll(ctx context.Context, userID string) error {
	if err := c.store.DeleteAll(ctx, userID); err != nil {
		return err
	}
	c.notifyChanged(ctx, userID)
	return nil
}

// notifyChanged tells userID's open pages, through the broker of ctx's app,
// to show the centre again.
func (c *persistedCentre[T]) notifyChanged(ctx context.Context, userID string) {
	sse.From(ctx).SendToUser(userID, "persisted-notifications-changed", nil)
}

type centreKey struct{}

// NewCentreContext returns ctx carrying centre, the persisted notification
// centre of the app ctx belongs to. An app's requests carry its centre
// already, and its Context gives it to code outside them.
func NewCentreContext(ctx context.Context, centre PersistedCentre) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, centreKey{}, centre)
}

// CentreFrom returns the persisted notification centre of the app ctx belongs
// to, or nil when the app keeps none.
func CentreFrom(ctx context.Context) PersistedCentre {
	if ctx == nil {
		return nil
	}
	centre, _ := ctx.Value(centreKey{}).(PersistedCentre)
	return centre
}

// Persist stores one copy of this notification for each authenticated account
// given, once per account, in the centre of the app ctx belongs to: pass the
// request's context in a request, and the app's Context in a job. The store
// writes in ctx. Without a centre it returns ErrPersistedNotificationsDisabled.
// Persisted notifications are an explicit channel and do not also create a
// toast. Callers enumerate the accounts, because Iridium does not own the
// application's user store. A nil or unsaved account is an error and stores
// nothing.
func (n *Notification) Persist(ctx context.Context, recipients ...user.IUser) error {
	centre := CentreFrom(ctx)
	if centre == nil {
		return ErrPersistedNotificationsDisabled
	}
	return centre.PersistAll(ctx, n, recipients...)
}
