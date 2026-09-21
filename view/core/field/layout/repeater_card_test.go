package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/field/layout/repeater"
)

func TestRepeaterCardQuotesOpaqueSortItemIDs(t *testing.T) {
	card := repeater.NewRepeaterCardConcrete("Contacts")
	card.Index = 1
	card.SetRepeaterItemID("b3748589aab63664c15d91b1bc012d67")

	var rendered bytes.Buffer
	if err := NewRepeaterCard(card).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render repeater card: %v", err)
	}

	markup := rendered.String()
	if !strings.Contains(markup, `x-sort:item="&#34;b3748589aab63664c15d91b1bc012d67&#34;"`) {
		t.Fatalf("expected x-sort:item to contain a quoted string expression, got %s", markup)
	}
}
