package filters

import (
	"bytes"
	"context"
	"testing"

	"github.com/iridiumgo/iridium/core/collections"
	corefilter "github.com/iridiumgo/iridium/core/table/filter"
)

func TestTabFilterOmitsContainerWithoutRenderableTabs(t *testing.T) {
	tabs := collections.NewOrderedMap[string, string]()
	tabs.Set("", "Placeholder")
	filter := corefilter.NewTabFilterConcrete[struct{}, any]("status").TabsOrderedMap(tabs)
	var rendered bytes.Buffer

	if err := NewTabFilter(filter).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render tab filter: %v", err)
	}
	if rendered.Len() != 0 {
		t.Fatalf("expected no tab container, got %s", rendered.String())
	}
}
