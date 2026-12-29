package resources

import (
	"sync"
	"time"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
)

func init() {
	batch.RegisterUserType[Note]()
}

// Note is what the members panel keeps, in memory.
type Note struct {
	ID    uint
	Title string
	Topic string
	Body  string
}

func (n Note) GetID() uint { return n.ID }

var (
	notes   []Note
	notesMu sync.RWMutex
)

// ResetNotes leaves the members panel with the note it starts with.
func ResetNotes() {
	notesMu.Lock()
	defer notesMu.Unlock()
	notes = []Note{{ID: 1, Title: "Welcome", Body: "Everyone can read this."}}
}

// NewNoteResource lists the notes in a table that asks for them again every
// second, and writes one on another page. Either page writes one in a modal.
func NewNoteResource() resource.IResource[Note] {
	ResetNotes()
	source := slicedriver.New(&notes, &notesMu)
	note := func(id string) *form.FormDefinitionResolvable[Note] {
		return form.New[Note](source).
			ID(id).
			Operation(enum.FormOperationCreate.String()).
			Schema(
				fields.NewInput[Note]("Title").Required(),
				fields.NewInput[Note]("Topic").Live(),
				fields.NewTextArea[Note]("Body"),
			)
	}
	inModal := func(id string) *page.HeaderAction[Note] {
		return page.NewHeaderAction[Note](id).Label("Quick note").ModalForm(note(id))
	}
	return resource.New[Note]("Note").
		Pages(
			pages.NewPanelTablePage[Note]("notes", "", table.New[Note](source).
				ID("notes").
				PollInterval(time.Second).
				Columns(
					columns.NewText[Note]("Title").Sortable(),
					columns.NewText[Note]("Topic"),
					columns.NewText[Note]("Body"),
				)).
				Title("Notes").
				HeaderActions(inModal("table-note")),
			pages.NewPanelFormPage[Note]("write", "write", note("write-note")).
				Title("Write a note").
				HeaderActions(inModal("quick-note")),
		)
}
