package components

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

type broadcastModel struct{}

func TestBroadcastMarksFieldForClientEvents(t *testing.T) {
	field := NewInputResolvable[broadcastModel, string]("Name").Broadcast()

	if !field.BroadcastBool.Get(&ctxForm.Field[broadcastModel]{}) {
		t.Fatal("expected Broadcast to enable client-side field broadcasts")
	}
}
