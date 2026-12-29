package field

import (
	"slices"
	"strings"

	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/form/formconfig"
	"github.com/goiridium/iridium/core/routes"
)

// fieldNode is a form field's name and its place in its form: the part of a
// field that is the same for every model. Every field embeds one, so its
// fields read as the field's own (f.Name).
//
// FieldNode is the same struct, carrying the methods. An embedded struct's
// methods would join the method set of every field type, and Go links a
// field type's method for every model once any interface declares a method
// of that name.
type fieldNode struct {
	RelationshipObj Relationship
	IDStr           string
	Name            string
	// DataSegmentStr is what this field contributes to its descendants'
	// data paths. For leaf fields it's the field's own name. For
	// presentational layouts it's empty (they're transparent - see
	// NewBaseFormFieldLayoutResolvable, which clears the segment).
	// For data-shaping layouts (repeater cards) it's "<RepeaterName>[<Index>]".
	DataSegmentStr string
	// DataPathStr / TreePathStr are lazy caches of the full path
	// computed by walking up the parent chain. Set on first read.
	DataPathStr string
	TreePathStr string
	// SlugResolver builds the routes of the form the field is in.
	SlugResolver routes.SlugResolver

	// parent is the layout the field is placed in.
	parent *FieldNode
	// children are the fields a layout passes its form route to: the fields
	// of its schema, or the template fields of a repeater's rows.
	children []*FieldNode
	// actionable holds the field's routes.
	actionable *traits.Actionable
	// layout marks a layout; dataShaping a layout that adds a segment to its
	// descendants' data paths, as a repeater's rows do.
	layout      bool
	dataShaping bool
	// relationships, when set, gives the relationships an edit form loads for
	// the field in place of the field's own.
	relationships func(n *FieldNode) map[string]any
	// base is the field's *BaseFormFieldResolvable[T]; opts and formOpts its
	// *fieldOptions[C] and *formFieldOptions[C], which the form lifecycle's
	// operations read without the model type.
	base     any
	opts     any
	formOpts any
	// state is what the field's typed callbacks ask of it.
	state stateTypes
	// unique marks a field that refuses a value another record has.
	unique bool
	// maxLength is the most characters the field takes, or 0 when it sets no
	// limit or works one out for each request.
	maxLength int
	// uploadLimit is the size limit an upload field was given, in bytes: 0
	// without one, or when a callback gives it.
	uploadLimit int64
}

// FieldNode is a form field's name and its place in its form. Reach it
// with the field's FieldNode method.
type FieldNode fieldNode

// DataPath returns the HTML form name for this field: the gorilla-shaped
// path that the browser POSTs and the gorilla/form decoder uses to project
// values back onto the model.
//
// Walks up the parent-layout chain. Each node contributes its
// DataSegmentStr (the field name for leaves, "" for transparent
// layouts, "<RepeaterName>[<i>]" for repeater cards); segments are
// joined with ".". Transparent layouts vanish from the path because
// their segment is empty and the join skips empties.
func (n *FieldNode) DataPath() string {
	if n.DataPathStr != "" {
		return n.DataPathStr
	}

	prefix := ""
	if n.parent != nil {
		prefix = n.parent.DataPath()
	}

	if n.DataSegmentStr == "" {
		// Transparent - pass through. Don't cache an empty result as
		// the final answer because that would prevent any future
		// SetCardPosition or similar pre-stamp from taking effect on
		// the same instance (defence in depth; the constructor sets
		// DataSegmentStr exactly once today).
		return prefix
	}

	if prefix == "" {
		n.DataPathStr = n.DataSegmentStr
	} else {
		n.DataPathStr = prefix + formconfig.DataPathDelimiter + n.DataSegmentStr
	}
	return n.DataPathStr
}

// TreePath returns this field's unique address in the form tree.
// Every layout contributes its name (or, for repeater cards, its "[i]"
// index) - so two fields named "Description" living in two different
// tabs end up with different tree paths. Used as the FieldsMap key,
// the live-update target identifier, and the Set/Get path navigator.
func (n *FieldNode) TreePath() string {
	if n.TreePathStr != "" {
		return n.TreePathStr
	}

	prefix := ""
	if n.parent != nil {
		prefix = n.parent.TreePath()
	}
	if prefix == "" {
		n.TreePathStr = n.Name
	} else {
		n.TreePathStr = prefix + formconfig.NestedDelimiter + n.Name
	}
	return n.TreePathStr
}

// FormIdentifier returns the canonical flat-form lookup key for the field.
// It uses the gorilla-shaped data path for leaf fields and data-shaping
// layouts, and the tree path for presentational layouts (which are
// data-transparent and would otherwise shadow their parent's key when nested
// inside a data-shaping layout like a repeater).
//
// Every site that keys into FlatForm, SchemaMap, or the form definition's
// FieldsMap should use this so the browser's live-update targets and the
// server's index stay in lockstep.
func (n *FieldNode) FormIdentifier() string {
	if n.layout && !n.dataShaping {
		return n.TreePath()
	}
	if dataPath := n.DataPath(); dataPath != "" {
		return dataPath
	}
	return n.TreePath()
}

// Relationships returns the names of the relationships the field needs an
// edit form to load. When a Relationship struct is set on the field, its
// Name is used directly. Otherwise a dotted field name names each
// relationship it may pass through: "Customer.Company.Name" names "Customer"
// and "Customer.Company", "Car[0].Make" names "Car". A driver loads those it
// knows as relationships; "Address" of "Address.City" may be an embedded
// struct. A layout needs those of its fields.
func (n *FieldNode) Relationships() map[string]any {
	if n.relationships != nil {
		return n.relationships(n)
	}
	out := make(map[string]any)

	// Prefer the explicit Relationship struct when it has been set.
	if n.RelationshipObj.Name != "" {
		out[n.RelationshipObj.Name] = nil
		return out
	}

	parts := strings.Split(n.Name, ".")
	for i := range parts {
		// Strip array index: Car[0] → Car
		if j := strings.Index(parts[i], "["); j != -1 {
			parts[i] = parts[i][:j]
		}
	}
	for i := 1; i < len(parts); i++ {
		out[strings.Join(parts[:i], ".")] = nil
	}
	return out
}

// SetRelationships makes fn give the relationships the field needs, in place
// of the field's own.
func (n *FieldNode) SetRelationships(fn func(n *FieldNode) map[string]any) {
	n.relationships = fn
}

// childRelationships are the relationships a presentational layout's fields
// need.
func childRelationships(n *FieldNode) map[string]any {
	out := make(map[string]any)
	for _, child := range n.children {
		for name := range child.Relationships() {
			out[name] = nil
		}
	}
	return out
}

// SetFormRoute sets the slug resolver of the form the field is in, and of the
// fields beneath it.
func (n *FieldNode) SetFormRoute(fn routes.SlugResolver) {
	n.SlugResolver = fn
	for _, child := range n.children {
		child.SetFormRoute(fn)
	}
}

// Actionable returns the routes of the field and of the fields beneath it.
func (n *FieldNode) Actionable() *traits.Actionable {
	return n.actionable
}

// Parent returns the layout the field is placed in, or nil.
func (n *FieldNode) Parent() *FieldNode {
	return n.parent
}

// SetParent places the field in a layout, so its paths begin with the
// layout's.
func (n *FieldNode) SetParent(parent *FieldNode) {
	n.parent = parent
}

// Children returns the fields the layout passes its form route to.
func (n *FieldNode) Children() []*FieldNode {
	return n.children
}

// SetChildren sets the fields the layout passes its form route to, and whose
// relationships a presentational layout needs.
func (n *FieldNode) SetChildren(children []*FieldNode) {
	n.children = children
}

// IsLayout reports whether the field is a layout.
func (n *FieldNode) IsLayout() bool {
	return n.layout
}

// IsDataShaping reports whether the field is a layout that adds a segment to
// its descendants' data paths, as a repeater's rows do.
func (n *FieldNode) IsDataShaping() bool {
	return n.dataShaping
}

// SetDataShaping marks the field as a layout that adds a segment to its
// descendants' data paths.
func (n *FieldNode) SetDataShaping() {
	n.layout = true
	n.dataShaping = true
}

// SetMaxLength records the most characters the field takes (its builder's
// MaxLength), so its form checks that it can hold them.
func (n *FieldNode) SetMaxLength(characters int) {
	n.maxLength = characters
}

// MaxLength returns what SetMaxLength recorded, or 0.
func (n *FieldNode) MaxLength() int {
	return n.maxLength
}

// SetUnique marks the field as one that refuses a value another record has (its
// builder's Unique), so its form checks that it can look for one.
func (n *FieldNode) SetUnique() {
	n.unique = true
}

// IsUnique reports whether the field refuses a value another record has.
func (n *FieldNode) IsUnique() bool {
	return n.unique
}

// SetUploadLimit records the size limit an upload field was given, in bytes, so
// its form can say when a request can't carry files that big.
func (n *FieldNode) SetUploadLimit(bytes int64) {
	n.uploadLimit = bytes
}

// UploadLimit returns the size limit an upload field was given, in bytes: 0
// without one, or when a callback gives it.
func (n *FieldNode) UploadLimit() int64 {
	return n.uploadLimit
}

// copyFieldNode returns the parts of a node a copy of its field keeps: its name,
// segment, relationship and form route. The copy is placed somewhere new, so
// its paths, parent and children are its own, and its field sets base and
// actionable.
//
// DataPathStr and TreePathStr are intentionally NOT copied - they're
// lazy caches of the field's address in its tree. The copy is going
// to be placed somewhere new (typically a fresh repeater card), so
// its paths must be recomputed from the new parent chain. Carrying
// the source's cached paths would produce the wrong answer in the
// destination tree.
//
// DataSegmentStr IS copied - it's a per-field declaration of what
// this node contributes to the data path (its own name for leaves,
// "" for transparent layouts, "<RepeaterName>[<i>]" for opaque
// cards) and stays valid in the new tree position.
func copyFieldNode(n *fieldNode) fieldNode {
	return fieldNode{
		RelationshipObj: n.RelationshipObj,
		IDStr:           n.IDStr,
		Name:            n.Name,
		DataSegmentStr:  n.DataSegmentStr,
		SlugResolver:    n.SlugResolver,
		layout:          n.layout,
		dataShaping:     n.dataShaping,
		relationships:   n.relationships,
		state: stateTypes{
			model: n.state.model,
			holds: slices.Clone(n.state.holds),
			uses:  slices.Clone(n.state.uses),
			many:  n.state.many,
		},
		unique:      n.unique,
		maxLength:   n.maxLength,
		uploadLimit: n.uploadLimit,
	}
}
