package form_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/network/wrapper"
)

// Someone uploads a file, then makes a live choice that hides or locks its
// field. The record keeps its own file then, but the save was refused because
// the draft held an upload in a field the user may not change: "This form can
// no longer be continued." A read-only field with Dehydrated is saved from
// the draft, so its upload is stored.
func TestAnUploadInAFieldLockedAfterwardsDoesNotBlockTheSave(t *testing.T) {
	closed := func(ctx *ctxform.Field[lockedAttachmentModel]) (bool, error) {
		name, err := ctx.Raw().Get(ref.Path[string]("Name"))
		return name == "closed", err
	}
	for name, tc := range map[string]struct {
		lock func(*lockedUpload) *lockedUpload
		want string
	}{
		"hidden":              {func(f *lockedUpload) *lockedUpload { return f.HiddenFn(closed) }, "stored-1"},
		"disabled":            {func(f *lockedUpload) *lockedUpload { return f.DisabledFn(closed) }, "stored-1"},
		"read-only":           {func(f *lockedUpload) *lockedUpload { return f.ReadOnlyFn(closed) }, "stored-1"},
		"not deletable":       {func(f *lockedUpload) *lockedUpload { return f.ReadOnlyFn(closed).Deletable(false) }, "stored-1"},
		"read-only but saved": {func(f *lockedUpload) *lockedUpload { return f.ReadOnlyFn(closed).Dehydrated() }, "upload-1"},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[lockedAttachmentModel]()
			viewdefaults.RegisterDefaultViews()
			uploads := newPromotionFileDriver("upload-1")
			uploads.storage["stored-1"] = &files.FileReadData{}
			rows := []lockedAttachmentModel{{ID: 1, Name: "open", Document: "stored-1"}}
			resolvable := form.NewFormResolvable("locked-upload/{id}", form.New[lockedAttachmentModel](slicedriver.New(&rows, nil)).ID("locked-upload").Operation("edit").
				Schema(
					fields.NewInput[lockedAttachmentModel]("Name").Live(),
					tc.lock(fields.NewFileUpload[lockedAttachmentModel]("Document", uploads).Path("documents")),
				))
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			page, cookies := fillForm(t, mux, "/locked-upload/1/form")

			locked := changeFieldsOf(t, mux, "/locked-upload/1", "locked-upload", page, cookies, "Name", url.Values{"Document": {"upload-1"}, "Name": {"closed"}})
			if locked.Code != http.StatusOK {
				t.Fatalf("the change that locks the field: status %d, body %q", locked.Code, firstBodyLine(locked.Body.String()))
			}
			saved := changeFieldsOf(t, mux, "/locked-upload/1", "locked-upload", locked.Body.String(), cookies, "", nil)
			if saved.Code != http.StatusOK {
				t.Fatalf("the save: status %d, body %q", saved.Code, firstBodyLine(saved.Body.String()))
			}
			if want := (lockedAttachmentModel{ID: 1, Name: "closed", Document: tc.want}); rows[0] != want {
				t.Fatalf("saved %+v, want %+v", rows[0], want)
			}
			if _, ok := uploads.storage[tc.want]; !ok || len(uploads.storage) != 1 {
				t.Fatalf("storage holds %v, want only %s", uploads.storage, tc.want)
			}
		})
	}
}

type attachedRow struct {
	Title    string
	Document string
}

type attachedRows struct {
	ID    uint
	Name  string
	Lines []attachedRow
}

// A row added in the draft has no stored row to keep, so it is saved whole,
// its locked fields included, and its upload is stored with it.
func TestAnUploadInAnAddedRowIsSavedWhenItsFieldIsLockedAfterwards(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[attachedRows]()
	viewdefaults.RegisterDefaultViews()
	uploads := newPromotionFileDriver("upload-1")
	var rows []attachedRows
	resolvable := form.NewFormResolvable("attached", form.New[attachedRows](slicedriver.New(&rows, nil)).ID("attached").Operation("create").
		Schema(
			fields.NewInput[attachedRows]("Name").DefaultValue("open").Live(),
			repeater.NewRepeater[attachedRows]("Lines").MinCount(1).Schema(
				fields.NewInput[attachedRows]("Title"),
				fields.NewFileUpload[attachedRows]("Document", uploads).Path("documents").ReadOnlyFn(func(ctx *ctxform.Field[attachedRows]) (bool, error) {
					name, err := ctx.Raw().Get(ref.Path[string]("../../Name"))
					return name == "closed", err
				}),
			),
		))
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	page, cookies := fillForm(t, mux, "/attached/form")

	locked := changeFieldsOf(t, mux, "/attached", "attached", page, cookies, "Name", url.Values{"Lines[0].Title": {"first"}, "Lines[0].Document": {"upload-1"}, "Name": {"closed"}})
	if locked.Code != http.StatusOK {
		t.Fatalf("the change that locks the field: status %d, body %q", locked.Code, firstBodyLine(locked.Body.String()))
	}
	saved := changeFieldsOf(t, mux, "/attached", "attached", locked.Body.String(), cookies, "", nil)
	if saved.Code != http.StatusOK {
		t.Fatalf("the save: status %d, body %q", saved.Code, firstBodyLine(saved.Body.String()))
	}
	if len(rows) != 1 || len(rows[0].Lines) != 1 || rows[0].Lines[0] != (attachedRow{Title: "first", Document: "upload-1"}) {
		t.Fatalf("saved %+v, want one row with its upload", rows)
	}
	if _, ok := uploads.storage["upload-1"]; !ok {
		t.Fatal("the row's upload was not stored")
	}
}
