package filters

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	corefilter "github.com/goiridium/iridium/core/table/filters"
	"github.com/goiridium/iridium/internal/apptest"
)

func TestTabFilterOmitsContainerWithoutRenderableTabs(t *testing.T) {
	tabs := collections.NewOrderedMap[string, string]()
	tabs.Set("", "Placeholder")
	filter := corefilter.NewTabFilterConcrete[struct{}]("status").Tabs(tabs.Items())
	var rendered bytes.Buffer

	if err := NewTabFilter(filter).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render tab filter: %v", err)
	}
	if rendered.Len() != 0 {
		t.Fatalf("expected no tab container, got %s", rendered.String())
	}
}

func TestTabFilterStampsOptionHTMXAttributesInCSPMode(t *testing.T) {
	previousConfig := apptest.Config()
	apptest.SetConfig(&config.IridiumConfig{CSPMode: true})
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })

	tabs := collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
		{Key: "active", Value: "Active"},
	})
	filter := corefilter.NewTabFilterConcrete[struct{}]("status").Tabs(tabs.Items())
	filter.TabsAttributeMap = map[string]templ.Attributes{
		"active": {"hx-get": "/records/active"},
	}
	ctx := context.WithValue(context.Background(), ctxkeys.NonceKey, "request-nonce")
	var rendered bytes.Buffer

	if err := NewTabFilter(filter).Component().Render(ctx, &rendered); err != nil {
		t.Fatalf("render tab filter: %v", err)
	}
	markup := rendered.String()
	if !strings.Contains(markup, `hx-get="/records/active"`) || !strings.Contains(markup, `hx-nonce="request-nonce"`) {
		t.Fatalf("expected option HTMX attributes to carry the request nonce, got %s", markup)
	}
}

func TestTabFilterRendersMultipleSelectionFlag(t *testing.T) {
	tabs := collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{
		{Key: "draft", Value: "Draft"},
	})
	filter := corefilter.NewTabFilterConcrete[struct{}]("status").
		Tabs(tabs.Items()).
		Multiple()
	var rendered bytes.Buffer

	if err := NewTabFilter(filter).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render tab filter: %v", err)
	}
	if !strings.Contains(rendered.String(), `data-multiple="true"`) {
		t.Fatalf("expected multiple selection flag, got %s", rendered.String())
	}
}

func renderTabFilter(t *testing.T, filter *corefilter.TabFilterConcrete[struct{}]) string {
	t.Helper()
	var rendered bytes.Buffer
	if err := NewTabFilter(filter).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render tab filter: %v", err)
	}
	return rendered.String()
}

// A tab filter rendered only its tabs: Label, Description, Tooltip and
// Inline did nothing (the label showed only in the chip), and it had no
// Disabled or Attributes. It renders in the shared field wrapper, with a
// label only when one was set (the default, its name, labels the chip).
func TestTabFilterShowsItsLabelDescriptionAndState(t *testing.T) {
	tabs := collections.NewOrderedMapFromPairs([]collections.Pair[string, string]{{Key: "active", Value: "Active"}})

	plain := corefilter.NewTabFilterConcrete[struct{}]("status").Tabs(tabs.Items())
	if markup := renderTabFilter(t, plain); strings.Contains(markup, "ir-field-label") || strings.Contains(markup, ">status<") {
		t.Errorf("a tab filter without a label shows one: %s", markup)
	}

	labelled := corefilter.NewTabFilterConcrete[struct{}]("status").Tabs(tabs.Items())
	labelled.LabelStr, labelled.LabelShownBool = "Order status", true
	labelled.DescriptionStr, labelled.TooltipStr = "Only open orders", "Filter by status"
	labelled.DisabledBool = true
	labelled.AttributesMap = map[string]any{"data-probe": "1"}
	markup := renderTabFilter(t, labelled)
	for _, want := range []string{"Order status", "Only open orders", "Filter by status", `data-probe="1"`, "disabled", `aria-labelledby="`} {
		if !strings.Contains(markup, want) {
			t.Errorf("the tab filter lacks %q: %s", want, markup)
		}
	}
}
