package gormdriver_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gorm.io/gorm"

	"github.com/goiridium/iridium/core/driver/gormdriver"
)

// unfilledOrder has a text key that nothing fills in.
type unfilledOrder struct {
	ID   string `gorm:"primaryKey"`
	Name string
}

// hookedOrder fills its key in when it's named, and refuses to be created
// when it isn't.
type hookedOrder struct {
	Code string `gorm:"primaryKey"`
	Name string
}

var errUnnamed = errors.New("an order needs a name")

func (o *hookedOrder) BeforeCreate(*gorm.DB) error {
	switch o.Name {
	case "":
		return errUnnamed
	case "forgotten":
	default:
		o.Code = "order-" + o.Name
	}
	return nil
}

// defaultedOrder has its key made by the database.
type defaultedOrder struct {
	ID   string `gorm:"primaryKey;default:(hex(randomblob(8)))"`
	Name string
}

// A record with an empty text key was saved under the key "", and the next one
// failed because that key was taken, which said nothing about the hook or the
// default the model lacks. The driver refuses the first.
func TestARecordWithAnEmptyTextKeyIsRefused(t *testing.T) {
	ctx := context.Background()
	db := newSQLiteDB(t, &unfilledOrder{}, &hookedOrder{}, &defaultedOrder{})
	explained := func(name string, err error, key string) {
		t.Helper()
		if err == nil {
			t.Errorf("%s: the record was created", name)
			return
		}
		for _, want := range []string{key, "BeforeCreate", "default"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the error doesn't say %q: %v", name, want, err)
			}
		}
	}

	saved := 0
	unfilled := gormdriver.New[unfilledOrder](db).WithAfterSave(func(*unfilledOrder) { saved++ })
	_, err := unfilled.Create(ctx, &unfilledOrder{ID: "given", Name: "ada"}, &unfilledOrder{Name: "ada"})
	explained("no hook", err, "unfilledOrder's ID")
	var stored int64
	if err := db.Model(&unfilledOrder{}).Count(&stored).Error; err != nil || stored != 0 || saved != 0 {
		t.Errorf("%d records stored and %d after-save calls (%v), want none", stored, saved, err)
	}
	if _, err := unfilled.Create(ctx, &unfilledOrder{ID: "given", Name: "ada"}); err != nil || saved != 1 {
		t.Errorf("a record with its key: %v, %d after-save calls, want 1", err, saved)
	}

	// The table may hold such a record from before.
	if err := db.Create(&unfilledOrder{Name: "from before"}).Error; err != nil {
		t.Fatal(err)
	}
	_, err = unfilled.Create(ctx, &unfilledOrder{Name: "ada"})
	explained("the empty key is taken", err, "unfilledOrder's ID")

	hooked := gormdriver.New[hookedOrder](db)
	_, err = hooked.Create(ctx, &hookedOrder{Name: "forgotten"})
	explained("a hook that leaves it empty", err, "hookedOrder's Code")
	if created, err := hooked.Create(ctx, &hookedOrder{Name: "ada"}); err != nil || created[0].Code != "order-ada" {
		t.Errorf("a hook that fills it in: %v, %+v", err, created)
	}
	if _, err := hooked.Create(ctx, &hookedOrder{}); !errors.Is(err, errUnnamed) || strings.Contains(err.Error(), "BeforeCreate") {
		t.Errorf("a hook that refuses the record: %v, want its own error alone", err)
	}

	created, err := gormdriver.New[defaultedOrder](db).Create(ctx, &defaultedOrder{Name: "ada"}, &defaultedOrder{Name: "grace"})
	if err != nil || created[0].ID == "" || created[0].ID == created[1].ID {
		t.Errorf("a default in the database: %v, %+v", err, created)
	}
}
