package resources

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
)

func init() {
	batch.RegisterUserType[Album]()
}

// Album has a field that holds several files and rows with one of every
// field. Its records live in memory.
type Album struct {
	ID     uint
	Title  string
	Photos []string
	Tracks []Track
}

// Track is a row of an album.
type Track struct {
	Name     string
	Mood     string
	Genre    string
	Key      string
	Tags     []string
	Recorded time.Time
	Colour   string
	Volume   int
	Live     bool
	Notes    string
	Sheet    string
}

var (
	albums   []Album
	albumsMu sync.RWMutex
)

// SeedAlbums restores the album and the files it stores under filesRoot. The
// photos' ids are not in the order the album lists them.
func SeedAlbums(filesRoot string) error {
	folder := filepath.Join(filesRoot, "storage", "albums")
	if err := os.RemoveAll(folder); err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	var failed error
	store := func(id int, name string) string {
		uid := fmt.Sprintf("00000000-0000-4000-8000-%012d", id)
		if err := os.WriteFile(filepath.Join(folder, uid+"_"+name), []byte(name), 0o644); err != nil {
			failed = err
		}
		return uid
	}
	album := Album{ID: 1, Title: "Harbour Lights", Photos: []string{store(3, "cover.txt"), store(1, "back.txt"), store(2, "side.txt")}}
	choices := []string{"a", "b", "c"}
	for i, name := range []string{"Ann", "Bob", "Cy"} {
		album.Tracks = append(album.Tracks, Track{
			Name:     name,
			Mood:     choices[i],
			Genre:    choices[(i+1)%3],
			Key:      choices[(i+2)%3],
			Tags:     []string{choices[i], choices[(i+1)%3]},
			Recorded: time.Date(2026, time.Month(i+1), 10+i, 8+i, 15*i, 0, 0, time.UTC),
			Colour:   []string{"#aa0000", "#00aa00", "#0000aa"}[i],
			Volume:   10 * (i + 1),
			Live:     i == 1,
			Notes:    name + "'s notes",
			Sheet:    store(11+i, name+".txt"),
		})
	}
	albumsMu.Lock()
	defer albumsMu.Unlock()
	albums = []Album{album}
	return failed
}

// StoredAlbum returns the album as stored.
func StoredAlbum() Album {
	albumsMu.RLock()
	defer albumsMu.RUnlock()
	return albums[0]
}

// NewAlbumResource edits the album: its photos, its photos when they are
// locked or can be hidden, and its rows.
func NewAlbumResource() resource.IResource[Album] {
	source := slicedriver.New(&albums, &albumsMu)
	albumForm := func(schema ...field.IFormFieldResolvable[Album]) *form.FormDefinitionResolvable[Album] {
		return form.New[Album](source).Schema(schema...).Action(func(ctx *ctxform.FormSubmit[Album]) error {
			_, err := ctx.Save()
			return err
		})
	}
	title := func() *fields.InputResolvable[Album] { return fields.NewInput[Album]("Title") }
	photos := func() *fields.FileUploadResolvable[Album] {
		return fields.NewFileUpload[Album]("Photos").Path("albums").Multiple().StorageMaxFileCount(5).Deletable()
	}
	choices := []collections.Pair[string, string]{{Key: "a", Value: "Alpha"}, {Key: "b", Value: "Beta"}, {Key: "c", Value: "Gamma"}}
	tracks := repeater.NewRepeater[Album]("Tracks").
		Deletable().
		Reorderable().
		Duplicable().
		Collapsible().
		SchemaColumnsFixed(3).
		Schema(
			fields.NewInput[Album]("Name"),
			fields.NewRadio[Album]("Mood").Options(choices),
			fields.NewSelect[Album]("Genre").Options(choices),
			fields.NewSelect[Album]("Key").Options(choices).Native(),
			fields.NewSelect[Album]("Tags").Options(choices).Multiple(),
			fields.NewTime[Album]("Recorded").ShowTime(),
			fields.NewColor[Album]("Colour"),
			fields.NewRange[Album]("Volume"),
			fields.NewSwitch[Album]("Live"),
			fields.NewTextArea[Album]("Notes"),
			fields.NewFileUpload[Album]("Sheet").Path("albums").Deletable(),
		)

	return resource.New[Album]("Album").
		NavHidden().
		Pages(
			pages.NewPanelTablePage[Album]("", "", table.New[Album](source).Columns(columns.NewText[Album]("Title"))),
			pages.NewPanelFormRecordPage[Album]("edit", "{id}/edit", albumForm(title(), photos())).
				Title("Edit album"),
			pages.NewPanelFormRecordPage[Album]("locked", "{id}/locked", albumForm(title().Live(), photos().ReadOnly())).
				Title("An album whose photos are read-only"),
			pages.NewPanelFormRecordPage[Album]("optional", "{id}/optional", albumForm(title().Live(), photos().HiddenFn(func(ctx *ctxform.Field[Album]) (bool, error) {
				title, err := ctx.GetRawAs[string]("Title")
				return title == "No photos", err
			}))).
				Title("An album that may have no photos"),
			pages.NewPanelFormRecordPage[Album]("picky", "{id}/picky", albumForm(title().Live(), photos().AllowedExtensionsFn(func(ctx *ctxform.Field[Album]) ([]string, error) {
				title, err := ctx.GetRawAs[string]("Title")
				if title == "Notes" {
					return []string{"txt"}, err
				}
				return []string{"png"}, err
			}).ReadOnlyFn(func(ctx *ctxform.Field[Album]) (bool, error) {
				title, err := ctx.GetRawAs[string]("Title")
				return title == "Locked", err
			}).DeletableFn(func(ctx *ctxform.Field[Album]) (bool, error) {
				title, err := ctx.GetRawAs[string]("Title")
				return title != "Keepsakes", err
			}))).
				Title("An album whose title decides which photos it takes, and whether it keeps them"),
			pages.NewPanelFormRecordPage[Album]("tracks", "{id}/tracks", albumForm(tracks)).
				Title("Edit tracks"),
		)
}
