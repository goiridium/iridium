package gormdriver_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"gorm.io/gorm"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
)

// invitation counts the updates that reach its last hook.
type invitation struct {
	ID     uint `gorm:"primaryKey"`
	Name   string
	Guests []invited `gorm:"foreignKey:InvitationID"`

	updates *int
}

type invited struct {
	ID           uint `gorm:"primaryKey"`
	InvitationID uint
	Email        string
}

func (i *invitation) AfterUpdate(*gorm.DB) error {
	if i.updates != nil {
		*i.updates++
	}
	return nil
}

// countsChanges has db count the rows an update changes, as MySQL does, rather
// than those it finds: one whose column holds the same but for spaces isn't
// written.
func countsChanges(t *testing.T, db *gorm.DB, table, column string) {
	t.Helper()
	err := db.Exec(fmt.Sprintf(`CREATE TRIGGER unchanged_%[1]s BEFORE UPDATE ON %[1]s WHEN trim(NEW.%[2]s) = OLD.%[2]s
		BEGIN SELECT RAISE(IGNORE); END`, table, column)).Error
	if err != nil {
		t.Fatal(err)
	}
}

// On MySQL, an update that writes what is stored counts no rows. The driver
// took that for a record that is gone: a save that changed only an order's
// lines, or nothing, was answered with a 404, and nothing was saved.
func TestASaveThatChangesNothingFindsItsRecord(t *testing.T) {
	db := newSQLiteDB(t, &invitation{}, &invited{})
	countsChanges(t, db, "invitations", "name")
	countsChanges(t, db, "inviteds", "email")
	ctx := driver.WithRelations(context.Background(), "Guests")
	d := gormdriver.New[invitation](db).WithGlobalQuery(func(q *gorm.DB) *gorm.DB { return q.Where("name <> ?", "hidden") }).WithAssociations()
	if err := db.Create(&[]invitation{{ID: 1, Name: "birthday", Guests: []invited{{ID: 1, Email: "ada"}}}, {ID: 2, Name: "hidden"}}).Error; err != nil {
		t.Fatal(err)
	}

	if _, err := d.Update(context.Background(), &invitation{ID: 1, Name: "birthday"}); err != nil {
		t.Errorf("a save without changes: %v", err)
	}
	saved, err := d.Update(ctx, &invitation{ID: 1, Name: "birthday", Guests: []invited{{ID: 1, Email: "ada"}, {Email: "grace"}}})
	if err != nil {
		t.Fatalf("a save that adds a guest: %v", err)
	}
	if len(saved[0].Guests) != 2 {
		t.Errorf("the guests stored are %+v", saved[0].Guests)
	}
	saved[0].Guests[0].Email = "ada "
	if _, err := d.Update(ctx, saved[0]); err != nil {
		t.Errorf("a save that leaves a guest's email as it was: %v", err)
	}

	for name, gone := range map[string]*invitation{
		"a record that is gone":      {ID: 9, Name: "taken"},
		"a record outside the scope": {ID: 2, Name: "hidden"},
	} {
		gone.updates = new(int)
		if _, err := d.Update(context.Background(), gone); !errors.Is(err, driver.ErrNotFound) || *gone.updates != 0 {
			t.Errorf("%s: %v and %d updates, want driver.ErrNotFound and none", name, err, *gone.updates)
		}
	}
}
