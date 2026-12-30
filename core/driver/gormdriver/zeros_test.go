package gormdriver_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"gorm.io/gorm"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
)

// stall has a column for each kind of default, and rows with one each: a
// maker, sizes with labels, and tags.
type stall struct {
	ID      uint `gorm:"primaryKey"`
	Name    string
	Open    bool    `gorm:"default:true"`
	Stock   int     `gorm:"default:5"`
	Reserve uint    `gorm:"default:3"`
	Price   float64 `gorm:"default:9.5"`
	Rating  int     `gorm:"default:null"`
	Score   int     `gorm:"default:(abs(-7))"`
	Quiet   bool    `gorm:"default:false"`
	MakerID *uint
	Maker   *stallMaker
	Sizes   []stallSize `gorm:"foreignKey:StallID"`
	Tags    []stallTag  `gorm:"many2many:stall_tag_links"`

	created string
}

type stallMaker struct {
	ID   uint `gorm:"primaryKey"`
	Name string
	Open bool `gorm:"default:true"`
}

type stallSize struct {
	ID      uint `gorm:"primaryKey"`
	StallID uint
	Name    string
	Sold    bool         `gorm:"default:true"`
	Labels  []stallLabel `gorm:"foreignKey:SizeID"`
}

type stallLabel struct {
	ID     uint `gorm:"primaryKey"`
	SizeID uint
	Name   string
	Count  int `gorm:"default:4"`
}

type stallTag struct {
	ID    uint `gorm:"primaryKey"`
	Name  string
	Shown bool `gorm:"default:true"`
}

// BeforeCreate opens and stocks a stall that is always open, whatever it holds.
func (s *stall) BeforeCreate(*gorm.DB) error {
	if s.Name == "always open" {
		s.Open, s.Stock = true, 40
	}
	return nil
}

func (s *stall) AfterCreate(*gorm.DB) error {
	s.created = fmt.Sprintf("open=%t stock=%d", s.Open, s.Stock)
	return nil
}

func stallDB(t *testing.T) (*gorm.DB, func() string) {
	t.Helper()
	db := newSQLiteDB(t, &stallMaker{}, &stall{}, &stallSize{}, &stallLabel{}, &stallTag{})
	return db, func() string {
		t.Helper()
		var stalls []struct {
			Name         string
			Open, Quiet  bool
			Stock, Score int
			Reserve      uint
			Price        float64
			Rating       *int
		}
		if err := db.Model(&stall{}).Order("id").Find(&stalls).Error; err != nil {
			t.Fatal(err)
		}
		var shown []string
		for _, s := range stalls {
			rating := "null"
			if s.Rating != nil {
				rating = fmt.Sprint(*s.Rating)
			}
			shown = append(shown, fmt.Sprintf("%s: open=%t stock=%d reserve=%d price=%g rating=%s score=%d quiet=%t",
				s.Name, s.Open, s.Stock, s.Reserve, s.Price, rating, s.Score, s.Quiet))
		}
		return strings.Join(shown, "\n")
	}
}

func wantStored(t *testing.T, got string, want ...string) {
	t.Helper()
	if want := strings.Join(want, "\n"); got != want {
		t.Errorf("stored:\n%s\nwant:\n%s", got, want)
	}
}

// A zero the caller chose is stored as it is, where GORM stores the column's
// default for any zero. One nobody chose still gets the default, in the same
// INSERT too.
func TestCreateStoresTheZerosSomeoneChose(t *testing.T) {
	const filledIn = "open=true stock=5 reserve=3 price=9.5 rating=null score=7 quiet=false"

	t.Run("in the insert", func(t *testing.T) {
		db, stored := stallDB(t)
		chosen := &stall{Name: "chosen"}
		ctx := driver.WithZeros(context.Background(), &chosen.Open, &chosen.Stock, &chosen.Reserve, &chosen.Price, &chosen.Rating, &chosen.Quiet)
		if _, err := gormdriver.New[stall](db).Create(ctx, chosen); err != nil {
			t.Fatal(err)
		}
		wantStored(t, stored(), "chosen: open=false stock=0 reserve=0 price=0 rating=0 score=7 quiet=false")
		if chosen.Open || chosen.Stock != 0 {
			t.Errorf("the record came back with open=%t stock=%d", chosen.Open, chosen.Stock)
		}
		if chosen.created != "open=false stock=0" {
			t.Errorf("AfterCreate saw %q", chosen.created)
		}
	})

	t.Run("beside records with none", func(t *testing.T) {
		db, stored := stallDB(t)
		chosen, blank, filled := &stall{Name: "chosen"}, &stall{Name: "blank"}, &stall{Name: "filled", Stock: 8, Rating: 2}
		ctx := driver.WithZeros(context.Background(), &chosen.Open, &chosen.Stock, &chosen.Rating)
		if _, err := gormdriver.New[stall](db).Create(ctx, chosen, blank, filled); err != nil {
			t.Fatal(err)
		}
		wantStored(t, stored(),
			"chosen: open=false stock=0 reserve=3 price=9.5 rating=0 score=7 quiet=false",
			"blank: "+filledIn,
			"filled: open=true stock=8 reserve=3 price=9.5 rating=2 score=7 quiet=false")
		if !blank.Open || blank.Stock != 5 {
			t.Errorf("the blank record came back with open=%t stock=%d, not its defaults", blank.Open, blank.Stock)
		}
	})

	t.Run("over an expression", func(t *testing.T) {
		db, stored := stallDB(t)
		chosen, blank := &stall{Name: "chosen"}, &stall{Name: "blank"}
		ctx := driver.WithZeros(context.Background(), &chosen.Score, &chosen.Open)
		if _, err := gormdriver.New[stall](db).Create(ctx, chosen, blank); err != nil {
			t.Fatal(err)
		}
		wantStored(t, stored(), "chosen: open=false stock=5 reserve=3 price=9.5 rating=null score=0 quiet=false", "blank: "+filledIn)
		if chosen.Score != 0 || chosen.Open {
			t.Errorf("the record came back with score=%d open=%t", chosen.Score, chosen.Open)
		}
	})

	t.Run("none", func(t *testing.T) {
		db, stored := stallDB(t)
		if _, err := gormdriver.New[stall](db).Create(context.Background(), &stall{Name: "blank"}); err != nil {
			t.Fatal(err)
		}
		wantStored(t, stored(), "blank: "+filledIn)
	})
}

// The record's hooks have the last word on what is stored.
func TestCreateKeepsWhatAHookPutsOverAChosenZero(t *testing.T) {
	db, stored := stallDB(t)
	open := &stall{Name: "always open"}
	if _, err := gormdriver.New[stall](db).Create(driver.WithZeros(context.Background(), &open.Open, &open.Stock, &open.Reserve), open); err != nil {
		t.Fatal(err)
	}
	wantStored(t, stored(), "always open: open=true stock=40 reserve=0 price=9.5 rating=null score=7 quiet=false")
}

// The rows created with a record keep the zeros chosen for them, however deep
// they are, and rows added to a stored record do.
func TestRelatedRowsKeepTheZerosSomeoneChose(t *testing.T) {
	db, _ := stallDB(t)
	d := gormdriver.New[stall](db)
	stored := func() string {
		t.Helper()
		var stalls []stall
		if err := db.Preload("Maker").Preload("Sizes.Labels").Preload("Tags").Order("id").Find(&stalls).Error; err != nil {
			t.Fatal(err)
		}
		var shown strings.Builder
		for _, s := range stalls {
			if s.Maker != nil {
				fmt.Fprintf(&shown, "maker=%t ", s.Maker.Open)
			}
			for _, size := range s.Sizes {
				fmt.Fprintf(&shown, "%s=%t ", size.Name, size.Sold)
				for _, label := range size.Labels {
					fmt.Fprintf(&shown, "%s=%d ", label.Name, label.Count)
				}
			}
			for _, tag := range s.Tags {
				fmt.Fprintf(&shown, "%s=%t ", tag.Name, tag.Shown)
			}
		}
		return strings.TrimSpace(shown.String())
	}

	record := &stall{
		Name:  "with rows",
		Maker: &stallMaker{Name: "maker"},
		Sizes: []stallSize{{Name: "S", Labels: []stallLabel{{Name: "s1"}, {Name: "s2"}, {Name: "s3", Count: 6}}}, {Name: "M"}},
		Tags:  []stallTag{{Name: "new"}, {Name: "old"}},
	}
	ctx := driver.WithZeros(context.Background(), &record.Maker.Open, &record.Sizes[0].Sold, &record.Sizes[0].Labels[1].Count, &record.Tags[1].Shown)
	if _, err := d.Create(ctx, record); err != nil {
		t.Fatal(err)
	}
	wantStored(t, stored(), "maker=false S=false s1=4 s2=0 s3=6 M=true new=true old=false")

	loaded, err := d.FindByID(context.Background(), "1", "Sizes")
	if err != nil {
		t.Fatal(err)
	}
	loaded.Sizes = append(loaded.Sizes, stallSize{Name: "L"}, stallSize{Name: "XL"}, stallSize{Name: "2XL"})
	ctx = driver.WithRelations(driver.WithZeros(context.Background(), &loaded.Sizes[2].Sold, &loaded.Sizes[4].Sold), "Sizes")
	if _, err := d.Update(ctx, loaded); err != nil {
		t.Fatal(err)
	}
	wantStored(t, stored(), "maker=false S=false s1=4 s2=0 s3=6 M=true L=false XL=true 2XL=false new=true old=false")
}

// The app's own settings keep their say over a chosen zero.
func TestChosenZerosFollowTheQuery(t *testing.T) {
	tests := []struct {
		name    string
		session *gorm.Session
		scope   func(*gorm.DB) *gorm.DB
		want    []string
	}{
		{
			name:  "a column the driver's query omits",
			scope: func(q *gorm.DB) *gorm.DB { return q.Omit("Open") },
			want: []string{
				"chosen: open=true stock=0 reserve=3 price=9.5 rating=null score=7 quiet=false",
				"filled: open=true stock=8 reserve=3 price=9.5 rating=null score=7 quiet=false",
			},
		},
		{
			name:  "columns the driver's query selects",
			scope: func(q *gorm.DB) *gorm.DB { return q.Select("Name") },
			want: []string{
				"chosen: open=true stock=5 reserve=3 price=9.5 rating=null score=7 quiet=false",
				"filled: open=true stock=5 reserve=3 price=9.5 rating=null score=7 quiet=false",
			},
		},
		{
			name:    "a batch without a chosen zero",
			session: &gorm.Session{CreateBatchSize: 1},
			want: []string{
				"chosen: open=false stock=0 reserve=3 price=9.5 rating=null score=7 quiet=false",
				"filled: open=true stock=8 reserve=3 price=9.5 rating=null score=7 quiet=false",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db, stored := stallDB(t)
			if test.session != nil {
				db = db.Session(test.session)
			}
			d := gormdriver.New[stall](db)
			if test.scope != nil {
				d.WithGlobalQuery(test.scope).WithAssociations()
			}
			chosen, filled := &stall{Name: "chosen"}, &stall{Name: "filled", Stock: 8}
			if _, err := d.Create(driver.WithZeros(context.Background(), &chosen.Open, &chosen.Stock), chosen, filled); err != nil {
				t.Fatal(err)
			}
			wantStored(t, stored(), test.want...)
		})
	}
}

// A chosen zero is written over what a stored record holds, by an Upsert and
// by an app that saves related records whole.
func TestChosenZerosAreWrittenOverAStoredRow(t *testing.T) {
	db, stored := stallDB(t)
	d := gormdriver.New[stall](db)
	if _, err := d.Create(context.Background(), &stall{ID: 1, Name: "stored", Maker: &stallMaker{ID: 1, Name: "maker"}}); err != nil {
		t.Fatal(err)
	}

	again, other := &stall{ID: 1, Name: "again"}, &stall{ID: 2, Name: "new"}
	if _, err := d.Upsert(driver.WithZeros(context.Background(), &again.Open, &again.Stock, &other.Stock), again, other); err != nil {
		t.Fatal(err)
	}
	wantStored(t, stored(),
		"again: open=false stock=0 reserve=3 price=9.5 rating=null score=7 quiet=false",
		"new: open=true stock=0 reserve=3 price=9.5 rating=null score=7 quiet=false")

	maker := &stallMaker{ID: 1, Name: "renamed"}
	whole := gormdriver.New[stall](db.Session(&gorm.Session{FullSaveAssociations: true}))
	if _, err := whole.Create(driver.WithZeros(context.Background(), &maker.Open), &stall{Name: "whole", Maker: maker}); err != nil {
		t.Fatal(err)
	}
	var held stallMaker
	if err := db.First(&held, 1).Error; err != nil {
		t.Fatal(err)
	}
	if held.Name != "renamed" || held.Open {
		t.Errorf("the maker holds name=%s open=%t, want renamed, false", held.Name, held.Open)
	}
}

// otherDialect stands for a database whose INSERT isn't GORM's own.
type otherDialect struct{ gorm.Dialector }

func (otherDialect) Name() string { return "other" }

func TestChosenZerosAreStoredThroughAnyDialect(t *testing.T) {
	db, stored := stallDB(t)
	other := db.Session(&gorm.Session{})
	other.Dialector = otherDialect{db.Dialector}
	d := gormdriver.New[stall](other)

	seeded := &stallMaker{ID: 9, Name: "seeded"}
	if err := db.Create(seeded).Error; err != nil {
		t.Fatal(err)
	}
	chosen := &stall{Name: "chosen", Sizes: []stallSize{{Name: "S"}, {Name: "M"}}, Maker: &stallMaker{ID: 9}}
	open, blank := &stall{Name: "always open"}, &stall{Name: "blank"}
	ctx := driver.WithZeros(context.Background(), &chosen.Open, &chosen.Stock, &chosen.Rating, &chosen.Score, &chosen.Sizes[1].Sold, &chosen.Maker.Open, &open.Stock)
	if _, err := d.Create(ctx, chosen, open, blank); err != nil {
		t.Fatal(err)
	}
	const filledIn = "open=true stock=5 reserve=3 price=9.5 rating=null score=7 quiet=false"
	wantStored(t, stored(),
		"chosen: open=false stock=0 reserve=3 price=9.5 rating=0 score=0 quiet=false",
		"always open: open=true stock=40 reserve=3 price=9.5 rating=null score=7 quiet=false",
		"blank: "+filledIn)
	if chosen.Open || chosen.Stock != 0 {
		t.Errorf("the record came back with open=%t stock=%d", chosen.Open, chosen.Stock)
	}

	loaded, err := d.FindByID(context.Background(), "1", "Sizes", "Maker")
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Sizes[0].Sold || loaded.Sizes[1].Sold {
		t.Errorf("the sizes hold %t and %t, want true and false", loaded.Sizes[0].Sold, loaded.Sizes[1].Sold)
	}
	if !loaded.Maker.Open {
		t.Error("a maker that was stored already was changed by a stall that points at it")
	}
	loaded.Sizes = append(loaded.Sizes, stallSize{Name: "L"})
	if _, err := d.Update(driver.WithRelations(driver.WithZeros(context.Background(), &loaded.Sizes[2].Sold), "Sizes"), loaded); err != nil {
		t.Fatal(err)
	}
	if loaded.Sizes[2].Sold {
		t.Error("the row added to a stored record holds its column's default")
	}
}
