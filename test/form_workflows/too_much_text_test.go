package formworkflows_test

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/internal/apptest"
)

// essay has room for more text than a form does: 13 parts of 64 KB, and a form
// holds 768 KB.
type essay struct {
	ID                                    int
	A, B, C, D, E, F, G, H, I, J, K, L, M string
}

func (e essay) GetID() string { return strconv.Itoa(e.ID) }

// Texts that are each short enough can be too much together. The person is told
// to shorten some, and that is all it takes. They were told to reload the form,
// which lost what they had written.
func TestAFormThatHoldsTooMuchGoesOnOnceItIsShorter(t *testing.T) {
	configureStatefulForms(t)
	rows := []essay{{ID: 1, A: "start"}}
	parts := strings.Split("ABCDEFGHIJKLM", "")
	schema := make([]field.IFormFieldResolvable[essay], 0, len(parts))
	for _, part := range parts {
		schema = append(schema, fields.NewTextArea[essay](part).Live())
	}
	def := form.New[essay](slicedriver.New(&rows, nil)).ID("essay").Schema(schema...)
	mux := http.NewServeMux()
	app, err := iridium.NewApp(apptest.Config())
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterPanels(panel.New(mux).ID("p").Path("p").PanelItems(resource.New[essay]("Essays").Pages(
		pages.NewPanelFormPage[essay]("edit", "{id}/edit", def).Operation("edit"),
	))).Initialize(mux)
	f := open(t, mux, "/p/essays/1/edit")

	written := url.Values{}
	for _, part := range parts {
		written[part] = []string{strings.Repeat(strings.ToLower(part), 64<<10)}
	}
	for _, route := range []string{"/form/live", "/form/action"} {
		refused := f.post(route, written)
		if got, want := strings.TrimSpace(refused.Body.String()), "This form holds too much. Shorten or remove some of it and try again."; refused.Code != http.StatusRequestEntityTooLarge || got != want {
			t.Errorf("%s answers %d %.200q, want %d %q", route, refused.Code, got, http.StatusRequestEntityTooLarge, want)
		}
	}
	if rows[0].A != "start" {
		t.Errorf("a refused save stored %d bytes", len(rows[0].A))
	}

	written["L"], written["M"] = []string{"more"}, []string{"the end"}
	if saved := f.save(written); saved.Code != http.StatusOK {
		t.Fatalf("the shorter form's save: status %d, %.200q", saved.Code, saved.Body.String())
	}
	if rows[0].M != "the end" || rows[0].A != written["A"][0] {
		t.Errorf("stored A of %d bytes and M %q, want what was written", len(rows[0].A), rows[0].M)
	}
}
