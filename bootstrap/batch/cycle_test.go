package batch

import (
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

// ctAuditedNode reaches itself, and an interface after that.
type ctAuditedNode struct {
	Id       uint
	Children []ctAuditedNode
	Last     *ctAuditEntry
}

func (c ctAuditedNode) GetID() uint { return c.Id }

type ctEmbedsItself struct {
	Id uint
	*ctEmbedsItself
}

func (c ctEmbedsItself) GetID() uint { return c.Id }

// A model whose type leads back to itself, a tree or a relation that points
// back, stopped the app as it started. Its records are checked on each request
// instead (modelcycle).
func TestPrecomputeModelCycleSafety_LetsAModelReachItself(t *testing.T) {
	PrecomputeModelCycleSafety[ctParent]()
	PrecomputeModelCycleSafety[ctChild]()
	PrecomputeModelCycleSafety[ctFlat]()
	PrecomputeModelCycleSafety[ctAuditEntryTagged]()
}

// ctIface is an interface model type (satisfies core.Model). A bare interface
// can't be analysed structurally, so the check must skip it rather than flag it.
type ctIface interface {
	GetID() uint
}

func TestPrecomputeModelCycleSafety_SkipsInterfaceType(t *testing.T) {
	PrecomputeModelCycleSafety[ctIface]()
}

func TestPrecomputeModelCycleSafety_PanicsOnInterfaceField(t *testing.T) {
	refused := func(check func(), says string) {
		t.Helper()
		defer func() {
			t.Helper()
			if msg, _ := recover().(string); !strings.Contains(msg, says) {
				t.Errorf("the start-up check said %q, want %q", msg, says)
			}
		}()
		check()
	}
	refused(PrecomputeModelCycleSafety[ctAuditEntry], "interface field at ctAuditEntry.Before")
	refused(PrecomputeModelCycleSafety[ctAuditedNode], "interface field at ctAuditedNode.Last.Before")
	refused(PrecomputeModelCycleSafety[ctEmbedsItself], "embeds itself at ctEmbedsItself.ctEmbedsItself")
}
