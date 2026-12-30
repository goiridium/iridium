package layout

import (
	"context"
	"testing"
)

type initialProbeMenu struct {
	anchorProbeMenu
	name string
}

func (m initialProbeMenu) GetLabel() string { return m.name }

// The circle showed the name's first code point: a person without their skin
// tone, half a flag, or an É without its accent.
func TestTheUserMenusInitialIsAWholeCharacter(t *testing.T) {
	for name, want := range map[string]string{
		"august":        "A",
		" e\u0301mile":  "E\u0301",
		"👩🏽\u200D🔬 Sam": "👩🏽\u200D🔬",
		"🇨🇦 Office":     "🇨🇦",
		"  ":            "U",
	} {
		if got := NewMenu(initialProbeMenu{name: name}).avatarInitial(context.Background()); got != want {
			t.Errorf("the initial of %q is %q, want %q", name, got, want)
		}
	}
}
