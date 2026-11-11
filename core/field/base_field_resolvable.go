package field

import (
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field/fieldUtil"
	"github.com/goiridium/iridium/core/tools"
)

// BaseFieldResolvable is the common root struct of every form field.
// It contains general information all form field types need to share
type BaseFieldResolvable[T core.Model] struct {
	fieldNode
	*UserDefinedRules[T]
	fieldOptions[*ctxForm.Field[T]]
}

func NewBaseFieldResolvable[T core.Model](name string) *BaseFieldResolvable[T] {
	RegisterBaseFieldResolver[T]()
	bf := &BaseFieldResolvable[T]{
		fieldNode: fieldNode{
			IDStr:          fieldUtil.SanitizeNameToID(name),
			Name:           name,
			DataSegmentStr: name,
		},
		UserDefinedRules: NewUserDefinedRules[T](),
		fieldOptions:     newFieldOptions[*ctxForm.Field[T]](name),
	}
	bf.opts = &bf.fieldOptions
	return bf
}

// FieldNode returns the field's name and its place in its form.
func (bf *BaseFieldResolvable[T]) FieldNode() *FieldNode {
	return (*FieldNode)(&bf.fieldNode)
}

func (bf *BaseFieldResolvable[T]) Copy() *BaseFieldResolvable[T] {
	copied := &BaseFieldResolvable[T]{
		fieldNode:        copyFieldNode(&bf.fieldNode),
		UserDefinedRules: bf.UserDefinedRules.Copy(),
		fieldOptions:     bf.fieldOptions,
	}
	copied.opts = &copied.fieldOptions
	return copied
}

// DoNotRetainState excludes this field's value from encrypted draft state.
// The field may still accept its current request value, but that value is
// consumed during the request and is not echoed by a later form render.
func (r *BaseFieldResolvable[T]) DoNotRetainState() {
	tools.SetFieldValue(&r.StateRetainedBool, false)
}

// DoNotRetainStateFn makes state retention an authenticated, request-scoped
// field policy. The resolved policy is carried into the submission contract.
func (r *BaseFieldResolvable[T]) DoNotRetainStateFn(fn func(ctx *ctxForm.Field[T]) bool) {
	tools.SetFieldValue(&r.StateRetainedBool, func(ctx *ctxForm.Field[T]) bool {
		return !fn(ctx)
	})
}
