package gormdriver_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
)

// hookCalls collects what the hooks below were given, through the context.
type hookCalls struct{ calls []string }

type hookCallsKey struct{}

func noteHook(tx *gorm.DB, format string, args ...any) {
	if log, ok := tx.Statement.Context.Value(hookCallsKey{}).(*hookCalls); ok {
		log.calls = append(log.calls, fmt.Sprintf(format, args...))
	}
}

func withHookCalls() (context.Context, *hookCalls) {
	log := &hookCalls{}
	return context.WithValue(context.Background(), hookCallsKey{}, log), log
}

var (
	errUntitled = errors.New("a post needs a title")
	errLocked   = errors.New("a locked post can't be deleted")
)

// hookPost makes its slug from its title, counts its comments once they are
// stored, and keeps a locked post.
type hookPost struct {
	ID        uint `gorm:"primaryKey"`
	Title     string
	Slug      string
	Summary   string
	Status    string
	Locked    bool
	Count     int64
	UpdatedAt time.Time
	EditedMs  int64         `gorm:"autoUpdateTime:milli"`
	Comments  []hookComment `gorm:"foreignKey:PostID"`
	Tags      []hookTag     `gorm:"many2many:hook_post_tags"`
}

type hookComment struct {
	ID     uint `gorm:"primaryKey"`
	PostID uint
	Text   string
	Words  int
}

type hookTag struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}

func (p hookPost) GetID() string {
	if p.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(p.ID), 10)
}

func (p *hookPost) SetID(id string) {
	value, _ := strconv.ParseUint(id, 10, 64)
	p.ID = uint(value)
}

func (p *hookPost) BeforeSave(tx *gorm.DB) error {
	noteHook(tx, "before save %d %s", p.ID, p.Title)
	if p.Title == "" {
		return errUntitled
	}
	p.Slug = strings.ReplaceAll(strings.ToLower(p.Title), " ", "-")
	return nil
}

func (p *hookPost) BeforeUpdate(tx *gorm.DB) error {
	var stored hookPost
	if err := tx.First(&stored, p.ID).Error; err != nil {
		return err
	}
	noteHook(tx, "before update %d, was %s", p.ID, stored.Title)
	tx.Statement.SetColumn("Summary", "about "+p.Title)
	if record, ok := tx.Statement.Dest.(*hookPost); ok && record.Status == "" {
		record.Status = "draft"
	}
	if p.Title == "Thanked" {
		p.Comments = append(p.Comments, hookComment{Text: "thank you all"})
	}
	return nil
}

func (p *hookPost) AfterUpdate(tx *gorm.DB) error {
	noteHook(tx, "after update %d %s", p.ID, p.Slug)
	return nil
}

func (p *hookPost) AfterSave(tx *gorm.DB) error {
	noteHook(tx, "after save %d", p.ID)
	var count int64
	if err := tx.Model(&hookComment{}).Where("post_id = ?", p.ID).Count(&count).Error; err != nil {
		return err
	}
	return tx.Model(&hookPost{}).Where("id = ?", p.ID).UpdateColumn("count", count).Error
}

func (p *hookPost) BeforeDelete(tx *gorm.DB) error {
	noteHook(tx, "before delete %d %s", p.ID, p.Title)
	if p.Locked {
		return errLocked
	}
	return tx.Where("post_id = ?", p.ID).Delete(&hookComment{}).Error
}

func (p *hookPost) AfterDelete(tx *gorm.DB) error {
	noteHook(tx, "after delete %d %s", p.ID, p.Title)
	return nil
}

func (c *hookComment) BeforeSave(*gorm.DB) error {
	c.Words = len(strings.Fields(c.Text))
	return nil
}

func seedHookPosts(t *testing.T) (*gorm.DB, *gormdriver.GormDriver[hookPost]) {
	t.Helper()
	db := newSQLiteDB(t, &hookTag{}, &hookPost{}, &hookComment{})
	if err := db.Create([]hookTag{{ID: 1, Name: "go"}, {ID: 2, Name: "sql"}}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create([]hookPost{
		{ID: 1, Title: "First post", Status: "live", Comments: []hookComment{{ID: 1, Text: "so true"}, {ID: 2, Text: "no"}}, Tags: []hookTag{{ID: 1}}},
		{ID: 2, Title: "Second post", Locked: true},
		{ID: 3, Title: "Third post"},
	}).Error; err != nil {
		t.Fatal(err)
	}
	return db, gormdriver.New[hookPost](db)
}

func storedHookPost(t *testing.T, db *gorm.DB, id uint) hookPost {
	t.Helper()
	var post hookPost
	if err := db.Preload("Comments").Preload("Tags").First(&post, id).Error; err != nil {
		t.Fatal(err)
	}
	return post
}

// An edit's hooks were run on an empty model: a post's slug stayed the old
// title's, and a hook that asks for a title refused every edit.
func TestAnEditRunsTheHooksOnTheRecord(t *testing.T) {
	db, d := seedHookPosts(t)
	db.NowFunc = func() time.Time { return time.Date(2030, 1, 2, 3, 4, 5, 6e6, time.UTC) }
	ctx, log := withHookCalls()

	saved, err := d.Update(ctx, &hookPost{ID: 1, Title: "New title"})
	if err != nil {
		t.Fatalf("the edit was refused: %v", err)
	}
	want := []string{"before save 1 New title", "before update 1, was First post", "after update 1 new-title", "after save 1"}
	if !slices.Equal(log.calls, want) {
		t.Errorf("the hooks ran as\n%q, want\n%q", log.calls, want)
	}
	stored := storedHookPost(t, db, 1)
	if stored.Slug != "new-title" {
		t.Errorf("BeforeSave's slug isn't saved: %q", stored.Slug)
	}
	if stored.Summary != "about New title" {
		t.Errorf("the column set through the statement isn't saved: %q", stored.Summary)
	}
	if stored.Status != "draft" {
		t.Errorf("the column set through the statement's record isn't saved: %q", stored.Status)
	}
	if !stored.UpdatedAt.Equal(db.NowFunc()) || stored.EditedMs != db.NowFunc().UnixMilli() {
		t.Errorf("the update times are %v and %d", stored.UpdatedAt, stored.EditedMs)
	}
	if saved[0].Slug != "new-title" || saved[0].Count != 2 {
		t.Errorf("Update returned slug %q and count %d, not the stored ones", saved[0].Slug, saved[0].Count)
	}
	if other := storedHookPost(t, db, 3); other.Slug != "third-post" {
		t.Errorf("another post changed: %+v", other)
	}
}

func TestAHookThatRefusesStopsTheEdit(t *testing.T) {
	db, d := seedHookPosts(t)
	ctx, log := withHookCalls()

	given := &hookPost{ID: 3, Title: "Changed"}
	_, err := d.Update(ctx, given, &hookPost{ID: 1})
	if !errors.Is(err, errUntitled) {
		t.Fatalf("the edit without a title gave %v", err)
	}
	if given.Slug != "" || !given.UpdatedAt.IsZero() {
		t.Errorf("an update that failed changed the caller's record: %+v", given)
	}
	if got := storedHookPost(t, db, 1).Title; got != "First post" {
		t.Errorf("the refused edit was saved: %q", got)
	}
	if got := storedHookPost(t, db, 3).Title; got != "Third post" {
		t.Errorf("the edit saved with the refused one stayed: %q", got)
	}
	if slices.Contains(log.calls, "after save 1") {
		t.Errorf("AfterSave ran for a refused edit: %q", log.calls)
	}
}

func TestASessionWithoutHooksRunsNone(t *testing.T) {
	db, _ := seedHookPosts(t)
	d := gormdriver.New[hookPost](db.Session(&gorm.Session{SkipHooks: true}))
	ctx, log := withHookCalls()

	if _, err := d.Update(ctx, &hookPost{ID: 1}); err != nil {
		t.Errorf("the edit was refused: %v", err)
	}
	if err := d.Delete(ctx, &hookPost{ID: 2, Locked: true}); err != nil {
		t.Errorf("the delete was refused: %v", err)
	}
	if len(log.calls) > 0 {
		t.Errorf("hooks ran: %q", log.calls)
	}
}

// AfterSave runs once the record's rows are stored, as with db.Save, and only
// once, though GORM saves the record again to replace its many-to-many rows.
func TestAnEditsLastHooksRunAfterItsRelationships(t *testing.T) {
	db, d := seedHookPosts(t)
	ctx, log := withHookCalls()

	_, err := d.Update(driver.WithRelations(ctx, "Comments", "Tags"), &hookPost{
		ID: 1, Title: "First post",
		Comments: []hookComment{{ID: 1, Text: "so true", Words: 2}, {ID: 2, Text: "no", Words: 1}, {Text: "one more here"}},
		Tags:     []hookTag{{ID: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	stored := storedHookPost(t, db, 1)
	if stored.Count != 3 || len(stored.Comments) != 3 {
		t.Errorf("AfterSave counted %d comments, and %d are stored", stored.Count, len(stored.Comments))
	}
	if len(stored.Tags) != 1 || stored.Tags[0].ID != 2 {
		t.Errorf("the tags are %+v", stored.Tags)
	}
	want := []string{"before save 1 First post", "before update 1, was First post", "after update 1 first-post", "after save 1"}
	if !slices.Equal(log.calls, want) {
		t.Errorf("the hooks ran as\n%q, want\n%q", log.calls, want)
	}
}

func TestAnEditSavesTheRowsItsHooksChange(t *testing.T) {
	db, d := seedHookPosts(t)
	ctx := driver.WithRelations(context.Background(), "Comments")

	if _, err := d.Update(ctx, &hookPost{ID: 1, Title: "Thanked", Comments: []hookComment{{ID: 1, Text: "so very true", Words: 2}}}); err != nil {
		t.Fatal(err)
	}
	comments := storedHookPost(t, db, 1).Comments
	if len(comments) != 2 {
		t.Fatalf("the comments are %+v, want the edited one and the hook's", comments)
	}
	if comments[0].Words != 3 {
		t.Errorf("the edited row's own hook counted %d words in %q, and that wasn't saved", comments[0].Words, comments[0].Text)
	}
	if comments[1].Text != "thank you all" || comments[1].Words != 3 {
		t.Errorf("the row the hook added is %+v", comments[1])
	}
}

// A delete's hooks were run once, on an empty model: a hook that keeps a
// locked record let it go.
func TestADeleteRunsTheHooksOnEachRecord(t *testing.T) {
	db, d := seedHookPosts(t)
	ctx, log := withHookCalls()
	first, second, third := storedHookPost(t, db, 1), storedHookPost(t, db, 2), storedHookPost(t, db, 3)

	if err := d.Delete(ctx, &first, &second); !errors.Is(err, errLocked) {
		t.Fatalf("deleting a locked post gave %v", err)
	}
	if got := storedHookPost(t, db, 1); len(got.Comments) != 2 {
		t.Errorf("a refused delete left %d comments of 2", len(got.Comments))
	}
	log.calls = nil
	if err := d.Delete(ctx, &first, nil, &third); err != nil {
		t.Fatal(err)
	}
	want := []string{"before delete 1 First post", "before delete 3 Third post", "after delete 1 First post", "after delete 3 Third post"}
	if !slices.Equal(log.calls, want) {
		t.Errorf("the hooks ran as\n%q, want\n%q", log.calls, want)
	}
	var left []uint
	db.Model(&hookPost{}).Pluck("id", &left)
	var comments int64
	db.Model(&hookComment{}).Count(&comments)
	if !slices.Equal(left, []uint{2}) || comments != 0 {
		t.Errorf("posts %v and %d comments are left, want the locked post alone", left, comments)
	}
}

// hookLocale is one language of a page, under a key of two columns.
type hookLocale struct {
	ID     uint   `gorm:"primaryKey;autoIncrement:false"`
	Locale string `gorm:"primaryKey"`
	Text   string
	Length int
}

func (l *hookLocale) BeforeSave(*gorm.DB) error {
	l.Length = len(l.Text)
	return nil
}

// An edit of a record under a key of two columns may change the one its ID
// doesn't come from, with hooks as without.
func TestAnEditWithHooksChangesTheRestOfItsKey(t *testing.T) {
	db := newSQLiteDB(t, &hookLocale{})
	if err := db.Create(&hookLocale{ID: 1, Locale: "en", Text: "hello"}).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := gormdriver.New[hookLocale](db).Update(context.Background(), &hookLocale{ID: 1, Locale: "fr", Text: "bonjour"}); err != nil {
		t.Fatal(err)
	}
	var stored []hookLocale
	db.Find(&stored)
	if want := []hookLocale{{ID: 1, Locale: "fr", Text: "bonjour", Length: 7}}; !slices.Equal(stored, want) {
		t.Errorf("stored %+v, want %+v", stored, want)
	}
}

// hookMember and its join row: the join row dates itself in a hook.
type hookMember struct {
	ID    uint `gorm:"primaryKey"`
	Name  string
	Teams []hookTeam `gorm:"many2many:hook_memberships"`
}

type hookTeam struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}

type hookMembership struct {
	HookMemberID uint `gorm:"primaryKey"`
	HookTeamID   uint `gorm:"primaryKey"`
	Role         string
}

func (m *hookMembership) BeforeCreate(*gorm.DB) error {
	m.Role = "member"
	return nil
}

func TestAJoinRowsOwnHooksStillRun(t *testing.T) {
	db := newSQLiteDB(t, &hookTeam{}, &hookMember{})
	if err := db.SetupJoinTable(&hookMember{}, "Teams", &hookMembership{}); err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&hookMembership{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]hookTeam{{ID: 1, Name: "red"}, {ID: 2, Name: "blue"}}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&hookMember{ID: 1, Name: "Ada", Teams: []hookTeam{{ID: 1}}}).Error; err != nil {
		t.Fatal(err)
	}
	ctx := driver.WithRelations(context.Background(), "Teams")
	if _, err := gormdriver.New[hookMember](db).Update(ctx, &hookMember{ID: 1, Name: "Ada", Teams: []hookTeam{{ID: 2}}}); err != nil {
		t.Fatal(err)
	}
	var rows []hookMembership
	db.Find(&rows)
	if want := []hookMembership{{HookMemberID: 1, HookTeamID: 2, Role: "member"}}; !slices.Equal(rows, want) {
		t.Errorf("the join rows are %+v, want %+v", rows, want)
	}
}
