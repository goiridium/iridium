package field

type RelType int

const (
	HasOne RelType = iota
	HasMany
	BelongsTo // parent owns the FK
	ManyToMany
)

type Relationship struct {
	Name       string // struct field name: "Cars", "Author", "Tags"
	Type       RelType
	ForeignKey string // optional override, e.g. "AuthorID"
	LabelField string // for picker fields: which field to show in the dropdown
}
