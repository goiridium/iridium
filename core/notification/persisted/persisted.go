package persisted

type IPersistedNotifications interface {
	GetId() int
	GetTitle() string
	GetBody() string
	GetIcon() string
}
