package form_test

import (
	stdcontext "context"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/i18n"
)

type displayTicket struct {
	ID       uint
	Status   string
	Previous string
	Old      string
	Empty    string
	Labels   []string
	Link     string
	Format   string
	State    string
	Priority int
}

// A display text or badge showed the key it stores ("on_hold"), whatever label
// the app's selects gave it. With Options it shows the label, and the key when
// it has none. Callbacks still get the key, and FormatFn's text wins.
func TestADisplayFieldShowsTheLabelOfItsStoredKey(t *testing.T) {
	statuses := []collections.Pair[string, string]{
		collections.Option("open", "Open"),
		collections.Option("on_hold", "On hold"),
	}
	record := displayTicket{
		ID: 1, Status: "on_hold", Previous: "open", Old: "archived", Labels: []string{"open", "x", "on_hold"},
		Link: "open", Format: "open", State: "open", Priority: 2,
	}
	doc := displayedRecord(t, "fr", record,
		display.NewBadge[displayTicket]("Status").Options(statuses).
			VariantFn(func(value string, _ *ctxform.Field[displayTicket]) (display.BadgeVariant, error) {
				if value == "on_hold" {
					return display.BadgeWarning, nil
				}
				return display.BadgePrimary, nil
			}),
		display.NewText[displayTicket]("Previous").Options(statuses).Copyable(),
		display.NewText[displayTicket]("Old").Options(statuses),
		display.NewBadge[displayTicket]("Empty").Options(append(statuses, collections.Option("", "No status"))),
		display.NewBadge[displayTicket]("Labels").Options(statuses),
		display.NewText[displayTicket]("Link").Options(statuses).
			URLFn(func(value string, _ *ctxform.Field[displayTicket]) (string, error) { return "/tickets/" + value, nil }),
		display.NewText[displayTicket]("Format").Options(statuses).
			FormatFn(func(value string, _ *ctxform.Field[displayTicket]) (string, error) { return "format " + value, nil }),
		display.NewText[displayTicket]("State").Options(statuses).
			StateFn(func(*ctxform.Field[displayTicket]) (string, error) { return "on_hold", nil }),
		display.NewText[displayTicket]("Priority").OptionsFn(func(ctx *ctxform.Field[displayTicket]) ([]collections.Pair[string, string], error) {
			return []collections.Pair[string, string]{collections.Option("2", i18n.T(ctx, "ui.table.filters"))}, nil
		}),
	)
	french := stdcontext.WithValue(stdcontext.Background(), ctxkeys.Locale, "fr")
	for label, text := range map[string]string{
		"Status": "On hold", "Previous": "Open", "Old": "archived", "Empty": "No status",
		"Link": "Open", "Format": "format open", "State": "On hold", "Priority": i18n.T(french, "ui.table.filters"),
	} {
		if got := squash(displayValue(t, doc, label).Text()); got != text {
			t.Errorf("%s shows %q, want %q", label, got, text)
		}
	}
	if got := cellTexts(displayValue(t, doc, "Labels").Find(".ir-badge-primary")); got != "Open|x|On hold" {
		t.Errorf("a list shows %q, want each value's label", got)
	}
	if displayValue(t, doc, "Status").Find(".ir-badge-warning").Length() != 1 {
		t.Error("the badge's VariantFn didn't get the stored key")
	}
	if href := displayValue(t, doc, "Link").Find("a").AttrOr("href", ""); href != "/tickets/open" {
		t.Errorf("URLFn's link is %q, want the stored key in it", href)
	}
	if copied := displayValue(t, doc, "Previous").Find("[data-copy-value]").AttrOr("data-copy-value", ""); copied != "Open" {
		t.Errorf("a click copies %q, want the text as shown", copied)
	}
}
