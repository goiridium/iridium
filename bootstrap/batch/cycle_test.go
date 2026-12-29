package batch

import (
	"encoding/json"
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

// ctDocument is shaped like gorm.io/datatypes' JSONMap: a map of any with JSON
// methods of its own.
type ctDocument map[string]any

func (d ctDocument) MarshalJSON() ([]byte, error) { return json.Marshal(map[string]any(d)) }

func (d *ctDocument) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, (*map[string]any)(d))
}

type ctDocumented struct {
	Id        uint
	Meta      ctDocument
	Previous  *ctDocument
	Revisions []ctDocument
}

func (c ctDocumented) GetID() uint { return c.Id }

// ctWriteOnly can't be read back from the JSON it writes.
type ctWriteOnly map[string]any

func (d ctWriteOnly) MarshalJSON() ([]byte, error) { return json.Marshal(map[string]any(d)) }

type ctWriteOnlyDocumented struct {
	Id   uint
	Meta ctWriteOnly
}

func (c ctWriteOnlyDocumented) GetID() uint { return c.Id }

type ctPlainMap struct {
	Id   uint
	Meta map[string]any
}

func (c ctPlainMap) GetID() uint { return c.Id }

// A map of any stops the app, whose forms can't read its values back, but one
// that reads and writes itself as JSON is that JSON to a form.
func TestPrecomputeModelCycleSafety_LetsAMapWriteItselfAsJSON(t *testing.T) {
	PrecomputeModelCycleSafety[ctDocumented]()

	for path, check := range map[string]func(){
		"ctPlainMap.Meta[]":            PrecomputeModelCycleSafety[ctPlainMap],
		"ctWriteOnlyDocumented.Meta[]": PrecomputeModelCycleSafety[ctWriteOnlyDocumented],
	} {
		func() {
			defer func() {
				if msg, _ := recover().(string); !strings.Contains(msg, "interface field at "+path+".") {
					t.Errorf("the start-up check said %q, want it to refuse %s", msg, path)
				}
			}()
			check()
		}()
	}
}
