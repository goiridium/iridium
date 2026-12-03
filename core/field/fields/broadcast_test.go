package fields

import (
	"testing"

	"github.com/goiridium/iridium/core/context/ctxform"
)

type broadcastModel struct{}

func TestBroadcastMarksFieldForClientEvents(t *testing.T) {
	field := NewInput[broadcastModel]("Name").Broadcast()

	if !field.BroadcastBool.Get(&ctxform.Field[broadcastModel]{}) {
		t.Fatal("expected Broadcast to enable client-side field broadcasts")
	}
}
