package table_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/iridium/id"
	coretable "github.com/goiridium/iridium/core/table"
	tableview "github.com/goiridium/iridium/view/core/table"
)

// LivePulse(false) reaches the browser in the table's config, which the table
// reads before it flashes the live indicator after a refresh.
func TestHideLivePulseReachesTheTableConfig(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	for _, hide := range []bool{false, true} {
		instance := &coretable.TableInstance{
			FEIDable:      id.StaticFEIDable("hosts"),
			IsLive:        true,
			HideLivePulse: hide,
		}
		var out bytes.Buffer
		ctx := context.WithValue(context.Background(), ctxkeys.PanelPath, "/admin")
		if err := tableview.NewTable(instance).Component().Render(ctx, &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(out.String()))
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		raw, _ := doc.Find("[data-table-config]").Attr("data-table-config")
		var config struct {
			HideLivePulse bool `json:"hideLivePulse"`
		}
		if err := json.Unmarshal([]byte(raw), &config); err != nil {
			t.Fatalf("config %q: %v", raw, err)
		}
		if config.HideLivePulse != hide {
			t.Errorf("hideLivePulse = %v, want %v", config.HideLivePulse, hide)
		}
	}
}
