package gormdriver_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gorm.io/gorm"

	"github.com/goiridium/iridium/core/driver"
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

// keyedBox owns items under a text key: one kind that nothing fills in, one
// that a hook does.
type keyedBox struct {
	ID     uint `gorm:"primaryKey"`
	Name   string
	Label  keyedLabel      `gorm:"foreignKey:BoxID"`
	Items  []keyedItem     `gorm:"foreignKey:BoxID"`
	Hooked []hookedBoxItem `gorm:"foreignKey:BoxID"`
}

type keyedLabel struct {
	Code  string `gorm:"primaryKey"`
	BoxID uint
	Text  string
}

type keyedItem struct {
	Code  string `gorm:"primaryKey"`
	BoxID uint
	What  string
}

type hookedBoxItem struct {
	Code  string `gorm:"primaryKey"`
	BoxID uint
	What  string
}

func (i *hookedBoxItem) BeforeCreate(*gorm.DB) error {
	if i.What != "forgotten" {
		i.Code = "item-" + i.What
	}
	return nil
}

// A new row with an empty text key was saved under the key "", as a new record
// was. The next box created with such a row took the row from the first.
func TestARowWithAnEmptyTextKeyIsRefused(t *testing.T) {
	db := newSQLiteDB(t, &keyedBox{}, &keyedLabel{}, &keyedItem{}, &hookedBoxItem{})
	d := gormdriver.New[keyedBox](db)
	ctx := driver.WithRelations(context.Background(), "Items", "Label", "Hooked")
	if _, err := d.Create(ctx, &keyedBox{ID: 1, Name: "first", Items: []keyedItem{{Code: "cup", What: "cup"}}, Hooked: []hookedBoxItem{{What: "plate"}}}); err != nil {
		t.Fatalf("a box whose rows have keys: %v", err)
	}
	cup, plate := keyedItem{Code: "cup", What: "cup"}, hookedBoxItem{Code: "item-plate", What: "plate"}

	for name, refused := range map[string]struct {
		save func() error
		key  string
	}{
		"a new box, with an item": {func() error {
			_, err := d.Create(ctx, &keyedBox{Name: "new", Items: []keyedItem{{What: "fork"}}})
			return err
		}, "keyedItem's Code"},
		"a new box, with a label": {func() error {
			_, err := d.Create(ctx, &keyedBox{Name: "new", Label: keyedLabel{Text: "fragile"}})
			return err
		}, "keyedLabel's Code"},
		"a new box, with an item its hook forgets": {func() error {
			_, err := d.Create(ctx, &keyedBox{Name: "new", Hooked: []hookedBoxItem{{What: "forgotten"}}})
			return err
		}, "hookedBoxItem's Code"},
		"an item added": {func() error {
			_, err := d.Update(ctx, &keyedBox{ID: 1, Name: "edited", Items: []keyedItem{cup, {What: "fork"}}, Hooked: []hookedBoxItem{plate}})
			return err
		}, "keyedItem's Code"},
		"two items added": {func() error {
			_, err := d.Update(ctx, &keyedBox{ID: 1, Name: "edited", Items: []keyedItem{cup, {What: "fork"}, {What: "knife"}}, Hooked: []hookedBoxItem{plate}})
			return err
		}, "keyedItem's Code"},
	} {
		if err := refused.save(); err == nil || !strings.Contains(err.Error(), refused.key) || !strings.Contains(err.Error(), "BeforeCreate") {
			t.Errorf("%s: %v, want a refusal that names %s", name, err, refused.key)
		}
	}
	var boxes []keyedBox
	db.Preload("Items").Preload("Hooked").Preload("Label").Find(&boxes)
	if len(boxes) != 1 || boxes[0].Name != "first" || len(boxes[0].Items) != 1 || boxes[0].Label.Code != "" {
		t.Errorf("after the refusals, the boxes are %+v", boxes)
	}

	if _, err := d.Update(ctx, &keyedBox{ID: 1, Name: "edited", Items: []keyedItem{cup}, Hooked: []hookedBoxItem{plate, {What: "bowl"}}}); err != nil {
		t.Errorf("a row whose hook gives it a key: %v", err)
	}
	var codes []string
	db.Model(&hookedBoxItem{}).Order("code").Pluck("code", &codes)
	if strings.Join(codes, " ") != "item-bowl item-plate" {
		t.Errorf("the rows a hook gives keys are %q", codes)
	}

	// A driver that leaves the rows out has nothing to refuse.
	scoped := gormdriver.New[keyedBox](db).WithGlobalQuery(func(q *gorm.DB) *gorm.DB { return q })
	if _, err := scoped.Create(ctx, &keyedBox{Name: "scoped", Items: []keyedItem{{What: "left out"}}}); err != nil {
		t.Errorf("a driver that doesn't save the rows: %v", err)
	}
}

// An upsert of a record with an empty text key wrote it under the key "", and
// the next one wrote over it: two new records, one stored, and no error.
func TestAnUpsertRefusesAnEmptyTextKey(t *testing.T) {
	ctx := context.Background()
	db := newSQLiteDB(t, &unfilledOrder{}, &hookedOrder{})
	scope := func(q *gorm.DB) *gorm.DB { return q.Where("name <> ?", "hidden") }
	for name, d := range map[string]*gormdriver.GormDriver[unfilledOrder]{
		"a driver":         gormdriver.New[unfilledOrder](db),
		"one with a scope": gormdriver.New[unfilledOrder](db).WithGlobalQuery(scope),
	} {
		_, err := d.Upsert(ctx, &unfilledOrder{ID: "given", Name: name}, &unfilledOrder{Name: "ada"})
		if err == nil || !strings.Contains(err.Error(), "unfilledOrder's ID") {
			t.Errorf("%s: %v, want a refusal that names the key", name, err)
		}
		var stored int64
		if err := db.Model(&unfilledOrder{}).Count(&stored).Error; err != nil || stored != 0 {
			t.Errorf("%s: %d records stored (%v), want none", name, stored, err)
		}
	}
	d := gormdriver.New[unfilledOrder](db)
	for _, name := range []string{"ada", "grace"} {
		if saved, err := d.Upsert(ctx, &unfilledOrder{ID: "given", Name: name}); err != nil || saved[0].Name != name {
			t.Errorf("a record with its key: %v, %+v", err, saved)
		}
	}
	if saved, err := gormdriver.New[hookedOrder](db).Upsert(ctx, &hookedOrder{Name: "ada"}); err != nil || saved[0].Code != "order-ada" {
		t.Errorf("a hook that fills the key in: %v, %+v", err, saved)
	}
}

// keyedFolder holds its folders, which point back at it.
type keyedFolder struct {
	Path     string `gorm:"primaryKey"`
	ParentID *string
	Parent   *keyedFolder
	Folders  []*keyedFolder `gorm:"foreignKey:ParentID"`
}

func TestRecordsThatPointAtEachOtherAreSearchedOnceForAnEmptyKey(t *testing.T) {
	ctx := context.Background()
	db := newSQLiteDB(t, &keyedFolder{})
	d := gormdriver.New[keyedFolder](db)
	folder := func(path string, inner ...*keyedFolder) *keyedFolder {
		f := &keyedFolder{Path: path, Folders: inner}
		for _, i := range inner {
			i.Parent = f
		}
		return f
	}
	if _, err := d.Create(ctx, folder("/", folder("/a", folder("/a/b")))); err != nil {
		t.Fatalf("folders with their paths: %v", err)
	}
	if _, err := d.Create(ctx, folder("/c", folder("/c/d", folder("")))); err == nil || !strings.Contains(err.Error(), "keyedFolder's Path") {
		t.Errorf("a folder two levels down without a path: %v, want a refusal that names its key", err)
	}
	var paths []string
	db.Model(&keyedFolder{}).Order("path").Pluck("path", &paths)
	if strings.Join(paths, " ") != "/ /a /a/b" {
		t.Errorf("the folders stored are %q", paths)
	}
}

// triggeredOrder has its key from a trigger, which GORM doesn't read back.
type triggeredOrder struct {
	ID   string `gorm:"primaryKey;default:(-)"`
	Name string
}

func TestAKeyThatATriggerFillsInIsNotRefused(t *testing.T) {
	db := newSQLiteDB(t, &triggeredOrder{})
	if err := db.Exec(`CREATE TRIGGER key_orders AFTER INSERT ON triggered_orders WHEN NEW.id IS NULL
		BEGIN UPDATE triggered_orders SET id = 'order-' || NEW.name WHERE rowid = NEW.rowid; END`).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := gormdriver.New[triggeredOrder](db).Create(context.Background(), &triggeredOrder{Name: "ada"}); err != nil {
		t.Errorf("a new order: %v", err)
	}
	var ids []string
	db.Model(&triggeredOrder{}).Pluck("id", &ids)
	if strings.Join(ids, " ") != "order-ada" {
		t.Errorf("the keys stored are %q", ids)
	}
}
