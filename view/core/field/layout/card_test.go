package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	corelayout "github.com/iridiumgo/iridium/core/field/layout"
)

func TestCardToggleBindsExpandedStateToAria(t *testing.T) {
	card := corelayout.NewCardConcrete("Details")
	card.CollapsibleBool = true

	var rendered bytes.Buffer
	if err := NewCard(card).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render card: %v", err)
	}

	if !strings.Contains(rendered.String(), `:aria-expanded="expanded ? 'true' : 'false'"`) {
		t.Fatalf("expected collapsible card toggle to bind aria-expanded to Alpine state, got %s", rendered.String())
	}
}
