package drivertest

import (
	"database/sql"
	"strconv"
	"time"
)

// TestModel is the shared model used by both the array and GORM behavioural
// suites. The GORM tags are inert for the array driver.
//
// GetID / SetID implement the core fast-path interface (GetID() string /
// SetID(string)) so that the array driver can detect a zero-valued uint ID
// as "not yet assigned" and apply auto-increment correctly.
type TestModel struct {
	ID     uint `gorm:"primarykey"`
	Name   string
	Status string
	Score  int
	// CountryCode is a multi-word field: its column is country_code, so a
	// driver has to map the field name to the column.
	CountryCode string
	Active      bool
	// Nickname and ArchivedAt are stored through a driver.Valuer, as
	// nullable columns are.
	Nickname   sql.NullString
	ArchivedAt sql.NullTime
	CreatedAt  time.Time `gorm:"autoCreateTime"`
}

// GetID returns the string form of the ID, or "" when the ID is zero so that
// the array driver treats the record as not yet having an ID.
func (m TestModel) GetID() string {
	if m.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(m.ID), 10)
}

// SetID parses a string ID and stores it on the model.
func (m *TestModel) SetID(id string) {
	if id == "" {
		m.ID = 0
		return
	}
	n, _ := strconv.ParseUint(id, 10, 64)
	m.ID = uint(n)
}

// -----------------------------------------------------------------------
// Relationship test models
// -----------------------------------------------------------------------

// TestUser is used for GORM relationship tests (BelongsTo target).
type TestUser struct {
	ID   uint `gorm:"primarykey"`
	Name string
}

// TestModelWithUser models a BelongsTo / HasOne relationship to TestUser.
// Used to verify auto-preload of nested fields such as "User.Name".
type TestModelWithUser struct {
	ID     uint `gorm:"primarykey"`
	Title  string
	UserID uint
	User   TestUser
}

// GetID / SetID for TestModelWithUser (required by array driver).
func (m TestModelWithUser) GetID() string {
	if m.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(m.ID), 10)
}

func (m *TestModelWithUser) SetID(id string) {
	if id == "" {
		m.ID = 0
		return
	}
	n, _ := strconv.ParseUint(id, 10, 64)
	m.ID = uint(n)
}

// TestTag models a ManyToMany target (used for GORM pivot-table tests).
type TestTag struct {
	ID   uint `gorm:"primarykey"`
	Name string
}

// TestModelWithTags models a many-to-many relationship through a GORM
// auto-managed join table.
type TestModelWithTags struct {
	ID   uint `gorm:"primarykey"`
	Name string
	Tags []TestTag `gorm:"many2many:test_model_tags;"`
}

func (m TestModelWithTags) GetID() string {
	if m.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(m.ID), 10)
}

func (m *TestModelWithTags) SetID(id string) {
	if id == "" {
		m.ID = 0
		return
	}
	n, _ := strconv.ParseUint(id, 10, 64)
	m.ID = uint(n)
}

// TestModelWithNested is used by the array driver to verify nested struct
// field access without any GORM relationships - "Author" is a plain embedded
// struct, not a database association.
type TestModelWithNested struct {
	ID     uint `gorm:"primarykey"`
	Title  string
	Author struct {
		FirstName string
		LastName  string
	}
}

func (m TestModelWithNested) GetID() string {
	if m.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(m.ID), 10)
}

func (m *TestModelWithNested) SetID(id string) {
	if id == "" {
		m.ID = 0
		return
	}
	n, _ := strconv.ParseUint(id, 10, 64)
	m.ID = uint(n)
}

// TestModelWithHasMany models a one-to-many relationship for GORM.
type TestModelWithHasMany struct {
	ID       uint `gorm:"primarykey"`
	Name     string
	Comments []TestComment `gorm:"foreignKey:ParentID"`
}

func (m TestModelWithHasMany) GetID() string {
	if m.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(m.ID), 10)
}

func (m *TestModelWithHasMany) SetID(id string) {
	if id == "" {
		m.ID = 0
		return
	}
	n, _ := strconv.ParseUint(id, 10, 64)
	m.ID = uint(n)
}

// TestComment is the child side of the HasMany relationship.
type TestComment struct {
	ID       uint `gorm:"primarykey"`
	ParentID uint
	Body     string
}

// -----------------------------------------------------------------------
// String-primary-key model
//
// SlugModel demonstrates that the GORM driver works correctly when the
// primary key is a string (e.g. a human-readable slug or UUID) rather
// than an auto-incrementing uint. The model assigns its own ID before
// passing it to the driver - GORM will not auto-fill a string PK.
// -----------------------------------------------------------------------

// SlugModel is a GORM-backed model whose primary key is a plain string.
// Unlike the uint-keyed models the caller must pre-assign the ID before
// calling Create (GORM will not auto-generate a string PK).
type SlugModel struct {
	ID    string `gorm:"primarykey"`
	Title string
	Views int
}

// GetID satisfies core's string-ID fast-path interface.
func (m SlugModel) GetID() string { return m.ID }

// SetID stores a string ID on the model pointer.
func (m *SlugModel) SetID(id string) { m.ID = id }
