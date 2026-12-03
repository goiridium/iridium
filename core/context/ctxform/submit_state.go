package ctxform

import (
	"errors"
	"net/url"

	"github.com/goiridium/iridium/core/formstate"
)

// SubmitState is a form request's draft: the part of FormSubmit that is the
// same for every model. The form lifecycle uses it directly, so its methods
// are compiled once rather than once per model.
type SubmitState struct {
	state                 *formstate.State
	stateWritesBlocked    bool
	stateAttachmentLocked bool
	formValuesOverride    url.Values
	stateMutationFn       func(string) (url.Values, error)
	stateCleanRequested   bool
	stateCodecParameters  map[string]string
}

var errStateReadOnly = errors.New("form state is read-only during definition resolution")

// State returns an immutable snapshot of the current draft. The snapshot is
// safe to retain across rendering and callback boundaries.
func (s *SubmitState) State() formstate.View {
	if s == nil || s.state == nil {
		return formstate.View{}
	}
	return s.state.View()
}

// SetState attaches the one mutable draft instance to this request lifecycle.
// The state pointer is intentionally shared with the lifecycle manager; a
// defensive copy here would create a second authority.
func (s *SubmitState) SetState(state *formstate.State) error {
	if s == nil {
		return errors.New("form state context is unavailable")
	}
	if state == nil {
		return errors.New("form state cannot be nil")
	}
	if s.stateWritesBlocked {
		return errStateReadOnly
	}
	if s.stateAttachmentLocked && s.state != state {
		return errors.New("form state attachment is already locked")
	}
	if s.state != state {
		s.stateCleanRequested = false
		s.formValuesOverride = nil
	}
	s.state = state
	return nil
}

// LockStateAttachment makes the current state pointer immutable for the rest
// of this lifecycle. Preflight work uses CloneForState so it cannot bypass
// this boundary by resolving against the live request context.
func (s *SubmitState) LockStateAttachment() {
	if s != nil {
		s.stateAttachmentLocked = true
	}
}

func (s *SubmitState) StateAttachmentLocked() bool {
	return s != nil && s.stateAttachmentLocked
}

// CanMutateState reports whether the current callback may change the draft.
// Definition preflight resolves the same field graph against an isolated,
// read-only state and must use render-only fallbacks when a value is stale.
func (s *SubmitState) CanMutateState() bool {
	return s != nil && !s.stateWritesBlocked
}

func (s *SubmitState) StatePointer() *formstate.State {
	if s == nil {
		return nil
	}
	return s.state
}

// cloneFor returns a copy of s attached to state, for an isolated preflight:
// unlocked, writable, without the live context's render projection or
// mutation handler.
func (s *SubmitState) cloneFor(state *formstate.State) SubmitState {
	return SubmitState{
		state:                state,
		stateCleanRequested:  s.stateCleanRequested,
		stateCodecParameters: cloneStringMap(s.stateCodecParameters),
	}
}

// SetStateCodecParameters supplies the authenticated previous-render context
// used by a state codec when decoding an unchanged browser representation.
// The values are metadata such as a timezone, never field values or secrets.
func (s *SubmitState) SetStateCodecParameters(parameters map[string]string) {
	if s == nil {
		return
	}
	s.stateCodecParameters = cloneStringMap(parameters)
}

func (s *SubmitState) StateCodecParameters() map[string]string {
	if s == nil {
		return map[string]string{}
	}
	return cloneStringMap(s.stateCodecParameters)
}

func (s *SubmitState) StateCodecParameter(name string) string {
	if s == nil {
		return ""
	}
	return s.stateCodecParameters[name]
}

// WithStateReadOnly runs a definition/configuration callback against the
// trusted draft without allowing that callback to mutate it. Lifecycle hooks
// use the normal mutation APIs after resolution has completed.
func (s *SubmitState) WithStateReadOnly(fn func()) {
	if s == nil || fn == nil {
		return
	}
	previous := s.stateWritesBlocked
	s.stateWritesBlocked = true
	defer func() {
		s.stateWritesBlocked = previous
	}()
	fn()
}

// ensure returns the draft, creating an empty one when there is none. A
// FormSubmit creates it first, with the request's operation and record.
func (s *SubmitState) ensure() *formstate.State {
	if s.state == nil {
		s.state = formstate.NewWithIdentity(formstate.Identity{})
	}
	return s.state
}

// ClearState records an explicit empty value through the state contract.
func (s *SubmitState) ClearState(path string) error {
	if s.stateWritesBlocked {
		return errStateReadOnly
	}
	if err := s.ensure().Clear(path); err != nil {
		return err
	}
	s.stateCleanRequested = false
	s.formValuesOverride = nil
	return nil
}

// SetStateValue stores an explicit canonical value in the current draft.
func (s *SubmitState) SetStateValue(path string, value formstate.Value) error {
	if s.stateWritesBlocked {
		return errStateReadOnly
	}
	if err := s.ensure().Set(path, value); err != nil {
		return err
	}
	s.stateCleanRequested = false
	s.formValuesOverride = nil
	if s.stateMutationFn != nil {
		values, err := s.stateMutationFn(path)
		if err != nil {
			return err
		}
		s.formValuesOverride = cloneURLValues(values)
	}
	return nil
}

// InitializeStateValue stores a value only when the field has not been
// initialized. Field defaults use this boundary so a newly materialized
// field becomes part of an existing clean baseline without overwriting a
// restored draft.
func (s *SubmitState) InitializeStateValue(path string, value formstate.Value) (bool, error) {
	if s.stateWritesBlocked {
		// Defaults are part of field resolution, not an explicit request
		// mutation. A read-only preflight must be able to resolve the field
		// graph without changing the accepted draft.
		return false, nil
	}
	initialized, err := s.ensure().Initialize(path, value)
	if initialized {
		s.stateCleanRequested = false
		s.formValuesOverride = nil
	}
	return initialized, err
}

// ResetState removes one or more initialized entries. With no paths it resets
// the entire draft while preserving the form identity and transport metadata.
func (s *SubmitState) ResetState(paths ...string) error {
	if s.stateWritesBlocked {
		return errStateReadOnly
	}
	state := s.ensure()
	if len(paths) == 0 {
		if err := state.Replace(map[string]formstate.Value{}); err != nil {
			return err
		}
	} else {
		for _, path := range paths {
			if err := state.Reset(path); err != nil {
				return err
			}
		}
	}
	s.stateCleanRequested = false
	s.formValuesOverride = nil
	return nil
}

// ReplaceState replaces draft values without allowing callers to change
// identity, touched state, or the clean baseline.
func (s *SubmitState) ReplaceState(values map[string]formstate.Value) error {
	if s.stateWritesBlocked {
		return errStateReadOnly
	}
	if err := s.ensure().Replace(values); err != nil {
		return err
	}
	s.stateCleanRequested = false
	s.formValuesOverride = nil
	return nil
}

// SetStateCollection records server-owned repeater identities and order in
// the current draft. The browser may reference these IDs in structural
// commands but cannot create or replace them.
func (s *SubmitState) SetStateCollection(path string, itemIDs []string) error {
	if s.stateWritesBlocked {
		return errStateReadOnly
	}
	if err := s.ensure().SetCollection(path, itemIDs); err != nil {
		return err
	}
	s.stateCleanRequested = false
	return nil
}

// MarkStateClean records an explicit completion boundary for the current
// draft. Persistence calls this after a successful save; custom actions may
// call it when their own durable completion has been confirmed. The clean
// baseline digest itself is captured during response finalization, after
// non-retained values have been pruned, so a retention-excluded value is
// never hashed into the baseline.
func (s *SubmitState) MarkStateClean() error {
	if s == nil || s.state == nil {
		return errors.New("form state is unavailable")
	}
	s.stateCleanRequested = true
	return nil
}

func (s *SubmitState) StateCleanRequested() bool {
	return s != nil && s.stateCleanRequested
}

func (s *SubmitState) StateCollection(path string) (formstate.Collection, bool) {
	if s == nil || s.state == nil {
		return formstate.Collection{}, false
	}
	return s.state.Collection(path)
}

// FormValues returns the current permitted browser representation as a
// defensive copy. It is an integration boundary; use State for lossless
// missing/null/invalid semantics.
func (s *SubmitState) FormValues() url.Values {
	if s == nil {
		return make(url.Values)
	}
	if s.state != nil {
		if s.formValuesOverride != nil {
			return cloneURLValues(s.formValuesOverride)
		}
		return stateToValues(s.state.View())
	}
	return make(url.Values)
}

// SetFormValuesOverride supplies a render-only browser projection. It never
// changes the canonical draft used by FormModel or checkpoint sealing.
func (s *SubmitState) SetFormValuesOverride(values url.Values) {
	if s == nil {
		return
	}
	s.formValuesOverride = cloneURLValues(values)
}

// SetStateMutationHandler connects explicit callback writes to the owning
// lifecycle manager. The handler returns the current display projection so a
// copied field context observes the same values as the form context.
func (s *SubmitState) SetStateMutationHandler(fn func(string) (url.Values, error)) {
	if s == nil {
		return
	}
	s.stateMutationFn = fn
}
