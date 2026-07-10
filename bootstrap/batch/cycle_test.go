package batch

import (
	"reflect"
	"strings"
	"testing"
)

type ctParent struct {
	Id       uint
	Children []ctChild
}

func (c ctParent) GetID() uint { return c.Id }

type ctChild struct {
	Id     uint
	Name   string
	Parent *ctParent // back-reference: makes the type recursive
}

func (c ctChild) GetID() uint { return c.Id }

type ctChildTagged struct {
	Id     uint
	Name   string
	Parent *ctParent `form:"-"` // back-reference excluded from serialisation
}

func (c ctChildTagged) GetID() uint { return c.Id }

type ctFlat struct {
	Id   uint
	Name string
}

func (c ctFlat) GetID() uint { return c.Id }

type ctAuditEntry struct {
	Id     uint
	Before any
	After  any
}

func (c ctAuditEntry) GetID() uint { return c.Id }

type ctAuditEntryTagged struct {
	Id     uint
	Before any `form:"-"`
	After  any `form:"-"`
}

func (c ctAuditEntryTagged) GetID() uint { return c.Id }

func mayCycle(v any) bool {
	_, ok := typeMayCycle(reflect.TypeOf(v), map[reflect.Type]bool{}, "model")
	return ok
}

func TestTypeMayCycle(t *testing.T) {
	t.Run("flags a self-referential type", func(t *testing.T) {
		if !mayCycle(ctChild{}) {
			t.Fatal("expected recursive type to be flagged as may-cycle")
		}
	})

	t.Run("does not flag a flat type", func(t *testing.T) {
		if mayCycle(ctFlat{}) {
			t.Fatal("did not expect a flat type to be flagged")
		}
	})

	t.Run(`a back-reference tagged form:"-" makes the type acyclic`, func(t *testing.T) {
		if mayCycle(ctChildTagged{}) {
			t.Fatal(`expected a form:"-"-tagged back-reference to be skipped`)
		}
	})

	t.Run("does not flag an any field as recursive", func(t *testing.T) {
		if mayCycle(ctAuditEntry{}) {
			t.Fatal("did not expect an any field to be flagged as recursive")
		}
	})
}

func TestPrecomputeModelCycleSafety_PanicsOnCycle(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected PrecomputeModelCycleSafety to panic for a self-referential model")
		}
	}()
	PrecomputeModelCycleSafety[ctChild]()
}

func TestPrecomputeModelCycleSafety_OkForAcyclic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("did not expect a panic for an acyclic model: %v", r)
		}
	}()
	PrecomputeModelCycleSafety[ctFlat]()
	PrecomputeModelCycleSafety[ctChildTagged]()
	PrecomputeModelCycleSafety[ctAuditEntryTagged]()
}

// ctIface is an interface model type (satisfies core.Model). A bare interface
// can't be analysed structurally, so the check must skip it rather than flag it.
type ctIface interface {
	GetID() uint
}

func TestPrecomputeModelCycleSafety_SkipsInterfaceType(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("did not expect a panic for an interface model type: %v", r)
		}
	}()
	PrecomputeModelCycleSafety[ctIface]()
}

func TestPrecomputeModelCycleSafety_PanicsOnInterfaceField(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected PrecomputeModelCycleSafety to panic for an interface field")
		}
		msg := r.(string)
		if !strings.Contains(msg, "interface field at ctAuditEntry.Before") {
			t.Fatalf("expected interface field path in panic, got %q", msg)
		}
	}()
	PrecomputeModelCycleSafety[ctAuditEntry]()
}
