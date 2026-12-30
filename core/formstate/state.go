// Package formstate owns the request-independent draft carried by an Iridium
// form. It deliberately knows nothing about fields, models, drivers, or
// rendering so the same state contract can be used by every form surface.
package formstate

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/unicode"
)

// ValueKind identifies the lossless states a field can have in a draft.
type ValueKind uint8

const (
	KindMissing ValueKind = iota
	KindPresent
	KindNull
	KindInvalid
)

// Value is an immutable field value. Present values include an explicit empty
// slice; missing is represented by the absence of a field entry and is not a
// valid value to store in State.
type Value struct {
	kind    ValueKind
	values  []string
	raw     []string
	message string
	// before is set on input refused for its length (SetTooLong): the value it
	// replaced, KindMissing when there was none.
	before *Value
}

// Present constructs a canonical present value. Calling it without values is
// an explicit empty collection or scalar, depending on the field codec.
func Present(values ...string) Value {
	return Value{kind: KindPresent, values: cloneStrings(values)}
}

// PresentValues constructs a canonical present value from a slice.
func PresentValues(values []string) Value {
	return Value{kind: KindPresent, values: cloneStrings(values)}
}

// Null constructs an explicit null value.
func Null() Value {
	return Value{kind: KindNull}
}

// Invalid constructs a value whose newest browser input could not be parsed.
// The raw input remains available for a subsequent render while the previous
// valid value is intentionally not restored as the effective value.
func Invalid(raw []string, err error) Value {
	message := "invalid field input"
	if err != nil && strings.TrimSpace(err.Error()) != "" {
		message = err.Error()
	}
	return Value{kind: KindInvalid, raw: cloneStrings(raw), message: message}
}

// InvalidMessage constructs invalid input with an explicit stable error
// message. It is useful when a field codec exposes an error code rather than
// an error value.
func InvalidMessage(raw []string, message string) Value {
	if strings.TrimSpace(message) == "" {
		message = "invalid field input"
	}
	return Value{kind: KindInvalid, raw: cloneStrings(raw), message: message}
}

func (v Value) Kind() ValueKind {
	return v.kind
}

func (v Value) IsPresent() bool {
	return v.kind == KindPresent
}

func (v Value) IsNull() bool {
	return v.kind == KindNull
}

func (v Value) IsInvalid() bool {
	return v.kind == KindInvalid
}

// IsTooLong reports whether the value is input refused for its length
// (SetTooLong).
func (v Value) IsTooLong() bool {
	return v.before != nil
}

// Values returns canonical values for a present value. It returns a defensive
// copy and an empty slice for null or invalid values.
func (v Value) Values() []string {
	if v.kind != KindPresent {
		return []string{}
	}
	return cloneStrings(v.values)
}

// Raw returns the unparsed browser input for an invalid value.
func (v Value) Raw() []string {
	if v.kind != KindInvalid {
		return []string{}
	}
	return cloneStrings(v.raw)
}

func (v Value) ErrorMessage() string {
	if v.kind != KindInvalid {
		return ""
	}
	return v.message
}

func (v Value) clone() Value {
	v.values = cloneStrings(v.values)
	v.raw = cloneStrings(v.raw)
	return v
}

func (v Value) equal(other Value) bool {
	return v.kind == other.kind && v.message == other.message &&
		slices.Equal(v.values, other.values) && slices.Equal(v.raw, other.raw)
}

// Identity binds a state instance to the authenticated form lifecycle. FEID
// and DraftID identify a rendered instance and are never changed by Replace.
type Identity struct {
	FormID      string
	RouteFamily string
	Panel       string
	Tenant      string
	UserID      string
	SessionID   string
	Operation   string
	RecordID    string
	FEID        string
	DraftID     string
}

// Advisory contains record-change metadata observed by this form instance.
type Advisory struct {
	ObservedAt int64
	InstanceID string
}

// CheckpointMetadata describes the protected transport metadata. Timestamps
// are Unix seconds so the wire representation is stable across locations.
type CheckpointMetadata struct {
	Revision          uint64
	IssuedAt          int64
	ExpiresAt         int64
	AbsoluteExpiresAt int64
}

// FieldContract records the authenticated browser contract used to decode a
// previous render. Parameters are copied and never exposed as mutable state.
type FieldContract struct {
	Path                       string
	ControlName                string
	Omission                   string
	Codec                      string
	CodecVersion               string
	BrowserFingerprint         string
	AcceptedBrowserFingerprint string
	Parameters                 map[string]string
}

const (
	// OmissionAccept means the previous render exposed an editable control and
	// the server may decode a proposed value for it.
	OmissionAccept = "accept"
	// OmissionRetain means the draft may survive while the control is absent,
	// but the browser may not submit a replacement in this request.
	OmissionRetain = "retain"
	// OmissionReject means the control was disabled or read-only for the
	// previous render and browser replacement is never accepted.
	OmissionReject = "reject"
)

// SubmissionContract is a snapshot of all controls that the previous render
// permitted the browser to submit.
type SubmissionContract struct {
	SchemaVersion            uint16
	ApplicationSchemaVersion uint16
	Fields                   []FieldContract
}

const SubmissionContractVersion uint16 = 2

// Collection is the protected identity and order metadata for a supported
// repeater. Model indexes are derived from this order when the draft is
// projected; they are not the identity sent by the browser.
type Collection struct {
	Path    string
	ItemIDs []string
}

// RecordOrigin is the stored record row a repeater item was loaded from: its
// index in the stored collection, and a fingerprint of the row's own key
// ("" when it has none; lowercase hex otherwise).
type RecordOrigin struct {
	Index          int
	KeyFingerprint string
}

func (c Collection) IDs() []string {
	return cloneStrings(c.ItemIDs)
}

func (c Collection) Len() int {
	return len(c.ItemIDs)
}

func (c Collection) clone() Collection {
	return Collection{Path: c.Path, ItemIDs: cloneStrings(c.ItemIDs)}
}

func (c SubmissionContract) clone() SubmissionContract {
	copyContract := SubmissionContract{
		SchemaVersion:            c.SchemaVersion,
		ApplicationSchemaVersion: c.ApplicationSchemaVersion,
		Fields:                   make([]FieldContract, len(c.Fields)),
	}
	for i, f := range c.Fields {
		copyContract.Fields[i] = FieldContract{
			Path:                       f.Path,
			ControlName:                f.ControlName,
			Omission:                   f.Omission,
			Codec:                      f.Codec,
			CodecVersion:               f.CodecVersion,
			BrowserFingerprint:         f.BrowserFingerprint,
			AcceptedBrowserFingerprint: f.AcceptedBrowserFingerprint,
			Parameters:                 cloneStringMap(f.Parameters),
		}
	}
	return copyContract
}

// Baseline stores only semantic digests. It never retains hidden plaintext
// values, tokens, issuance metadata, or presentation formatting.
type Baseline struct {
	fieldDigests    map[string]string
	rootDigest      string
	order           []string
	collectionOrder map[string][]string
}

func (b Baseline) clone() Baseline {
	return Baseline{
		fieldDigests:    cloneStringMap(b.fieldDigests),
		rootDigest:      b.rootDigest,
		order:           cloneStrings(b.order),
		collectionOrder: cloneStringSliceMap(b.collectionOrder),
	}
}

func (b Baseline) IsSet() bool {
	return b.rootDigest != ""
}

func (b Baseline) RootDigest() string {
	return b.rootDigest
}

func (b Baseline) FieldDigest(path string) (string, bool) {
	digest, ok := b.fieldDigests[path]
	return digest, ok
}

func (b Baseline) FieldDigests() map[string]string {
	return cloneStringMap(b.fieldDigests)
}

func (b Baseline) Order() []string {
	return cloneStrings(b.order)
}

func (b Baseline) CollectionOrder(path string) ([]string, bool) {
	order, ok := b.collectionOrder[path]
	return cloneStrings(order), ok
}

func (b Baseline) CollectionOrders() map[string][]string {
	return cloneStringSliceMap(b.collectionOrder)
}

// ComputeBaseline computes deterministic semantic digests for the supplied
// draft and stable repeater order. Map iteration order never affects the
// result.
func ComputeBaseline(values map[string]Value, order []string) Baseline {
	return computeBaseline(values, order, nil)
}

// BrowserFingerprint returns a stable digest of the exact repeated browser
// values for one logical control. Length-prefixing keeps empty, repeated, and
// delimiter-containing values unambiguous without retaining their plaintext.
// A stored text has the digest of what a browser that shows it sends.
func BrowserFingerprint(values []string) string {
	h := sha256.New()
	writeLengthPrefixed(h, "iridium-browser-control-v1")
	for _, value := range values {
		writeLengthPrefixed(h, browserText(value))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// browserText returns value as a browser reads it in a page: imported data can
// hold a NUL or bytes that aren't UTF-8, and it takes each for a U+FFFD.
func browserText(value string) string {
	if !utf8.ValidString(value) {
		// It replaces what a browser does, and has no error to return.
		value, _ = unicode.UTF8.NewDecoder().String(value)
	}
	return strings.ReplaceAll(value, "\x00", "\uFFFD")
}

func computeBaseline(values map[string]Value, order []string, collectionOrder map[string][]string) Baseline {
	paths := make([]string, 0, len(values))
	for path := range values {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	fieldDigests := make(map[string]string, len(paths))
	for _, path := range paths {
		fieldDigests[path] = valueDigest(path, values[path])
	}

	return Baseline{
		fieldDigests:    fieldDigests,
		rootDigest:      baselineRootDigest(fieldDigests, order, collectionOrder),
		order:           cloneStrings(order),
		collectionOrder: cloneStringSliceMap(collectionOrder),
	}
}

func baselineRootDigest(fieldDigests map[string]string, order []string, collectionOrder map[string][]string) string {
	paths := make([]string, 0, len(fieldDigests))
	for path := range fieldDigests {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	root := sha256.New()
	writeLengthPrefixed(root, "iridium-form-baseline-v1")
	for _, path := range paths {
		writeLengthPrefixed(root, path)
		writeLengthPrefixed(root, fieldDigests[path])
	}
	for _, item := range order {
		writeLengthPrefixed(root, "order")
		writeLengthPrefixed(root, item)
	}
	collectionPaths := make([]string, 0, len(collectionOrder))
	for path := range collectionOrder {
		collectionPaths = append(collectionPaths, path)
	}
	sort.Strings(collectionPaths)
	for _, path := range collectionPaths {
		writeLengthPrefixed(root, "collection")
		writeLengthPrefixed(root, path)
		// The item count separates adjacent sections. Without it, the
		// length-prefixed item IDs are ambiguous against the next section's
		// tag and path, e.g. {A: ["collection", "B"]} hashes identically to
		// {A: [], B: []}.
		writeLengthPrefixed(root, strconv.Itoa(len(collectionOrder[path])))
		for _, itemID := range collectionOrder[path] {
			writeLengthPrefixed(root, itemID)
		}
	}
	return hex.EncodeToString(root.Sum(nil))
}

func valueDigest(path string, value Value) string {
	h := sha256.New()
	writeLengthPrefixed(h, path)
	h.Write([]byte{byte(value.kind)})
	switch value.kind {
	case KindPresent:
		for _, item := range value.values {
			writeLengthPrefixed(h, item)
		}
	case KindInvalid:
		for _, item := range value.raw {
			writeLengthPrefixed(h, item)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// View is an immutable snapshot of a State. Slices and maps returned by its
// methods are defensive copies, allowing views to cross rendering boundaries.
type View struct {
	values      map[string]Value
	collections map[string]Collection
	identity    Identity
	metadata    CheckpointMetadata
	touched     map[string]struct{}
	baseline    Baseline
	contract    SubmissionContract
	advisory    Advisory
	generation  uint64
}

func (v View) Get(path string) (Value, bool) {
	value, ok := v.values[path]
	if !ok {
		return Value{}, false
	}
	return value.clone(), true
}

func (v View) Values() map[string]Value {
	values := make(map[string]Value, len(v.values))
	for path, value := range v.values {
		values[path] = value.clone()
	}
	return values
}

func (v View) Collection(path string) (Collection, bool) {
	collection, ok := v.collections[path]
	if !ok {
		return Collection{}, false
	}
	return collection.clone(), true
}

func (v View) Collections() []Collection {
	paths := make([]string, 0, len(v.collections))
	for path := range v.collections {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	collections := make([]Collection, 0, len(paths))
	for _, path := range paths {
		collections = append(collections, v.collections[path].clone())
	}
	return collections
}

func (v View) Paths() []string {
	paths := make([]string, 0, len(v.values))
	for path := range v.values {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func (v View) Identity() Identity {
	return v.identity
}

func (v View) Metadata() CheckpointMetadata {
	return v.metadata
}

func (v View) Touched(path string) bool {
	_, ok := v.touched[path]
	return ok
}

func (v View) TouchedPaths() []string {
	paths := make([]string, 0, len(v.touched))
	for path := range v.touched {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

func (v View) Baseline() Baseline {
	return v.baseline.clone()
}

func (v View) SubmissionContract() SubmissionContract {
	return v.contract.clone()
}

func (v View) Advisory() Advisory {
	return v.advisory
}

func (v View) Generation() uint64 {
	return v.generation
}

func (v View) Dirty() bool {
	if !v.baseline.IsSet() {
		return false
	}
	return computeBaseline(v.values, v.baseline.order, collectionOrderMap(v.collections)).rootDigest != v.baseline.rootDigest
}

// State is the sole mutable draft instance for one form lifecycle.
type State struct {
	values      map[string]Value
	collections map[string]Collection
	// origins holds the stored row each item loaded from the record came
	// from, by item ID. Items added or duplicated in the draft have none.
	origins    map[string]RecordOrigin
	identity   Identity
	metadata   CheckpointMetadata
	touched    map[string]struct{}
	baseline   Baseline
	contract   SubmissionContract
	advisory   Advisory
	generation uint64
	// deferred holds the paths DeferReset marked for ApplyDeferredResets.
	deferred map[string]struct{}
}

func New() *State {
	return NewWithIdentity(Identity{})
}

func NewWithIdentity(identity Identity) *State {
	return &State{
		values:      make(map[string]Value),
		collections: make(map[string]Collection),
		identity:    identity,
		touched:     make(map[string]struct{}),
	}
}

func (s *State) View() View {
	if s == nil {
		return View{}
	}
	values := make(map[string]Value, len(s.values))
	for path, value := range s.values {
		values[path] = value.clone()
	}
	touched := make(map[string]struct{}, len(s.touched))
	for path := range s.touched {
		touched[path] = struct{}{}
	}
	collections := make(map[string]Collection, len(s.collections))
	for path, collection := range s.collections {
		collections[path] = collection.clone()
	}
	return View{
		values:      values,
		collections: collections,
		identity:    s.identity,
		metadata:    s.metadata,
		touched:     touched,
		baseline:    s.baseline.clone(),
		contract:    s.contract.clone(),
		advisory:    s.advisory,
		generation:  s.generation,
	}
}

func (s *State) clone() *State {
	if s == nil {
		return nil
	}
	copyState := NewWithIdentity(s.identity)
	copyState.metadata = s.metadata
	copyState.baseline = s.baseline.clone()
	copyState.contract = s.contract.clone()
	copyState.advisory = s.advisory
	copyState.generation = s.generation
	for path, value := range s.values {
		copyState.values[path] = value.clone()
	}
	for path, collection := range s.collections {
		copyState.collections[path] = collection.clone()
	}
	for itemID, origin := range s.origins {
		if copyState.origins == nil {
			copyState.origins = make(map[string]RecordOrigin, len(s.origins))
		}
		copyState.origins[itemID] = origin
	}
	for path := range s.touched {
		copyState.touched[path] = struct{}{}
	}
	for path := range s.deferred {
		if copyState.deferred == nil {
			copyState.deferred = make(map[string]struct{}, len(s.deferred))
		}
		copyState.deferred[path] = struct{}{}
	}
	return copyState
}

// Clone returns an independent draft candidate with the same authenticated
// identity, contract, baseline, and transport metadata. Request validation can
// apply untrusted submitted controls to the clone without changing the
// accepted state.
func (s *State) Clone() *State {
	return s.clone()
}

func (s *State) Get(path string) (Value, bool) {
	if s == nil {
		return Value{}, false
	}
	value, ok := s.values[path]
	if !ok {
		return Value{}, false
	}
	return value.clone(), true
}

func (s *State) Set(path string, value Value) error {
	if err := validatePath(path, 0); err != nil {
		return err
	}
	if value.kind == KindMissing {
		return errors.New("missing value cannot be stored")
	}
	if s.values == nil {
		s.values = make(map[string]Value)
	}
	s.values[path] = value.clone()
	delete(s.deferred, path)
	s.bump()
	return nil
}

func (s *State) SetPresent(path string, values []string) error {
	return s.Set(path, PresentValues(values))
}

func (s *State) SetNull(path string) error {
	return s.Set(path, Null())
}

func (s *State) SetInvalid(path string, raw []string, err error) error {
	return s.Set(path, Invalid(raw, err))
}

// SetTooLong records input longer than a browser may send (Limits.TooLong). It
// is invalid input for as long as the request lasts. A checkpoint keeps the
// path's value before it, and the browser, which still shows the input, sends it
// again with the next request.
func (s *State) SetTooLong(path string, raw []string) error {
	var before Value
	if held, ok := s.Get(path); ok {
		before = held
	}
	value := Invalid(raw, ErrTooLarge)
	value.before = &before
	return s.Set(path, value)
}

// TooLong returns the length in bytes of the longest value at path when it is
// input refused for its length (SetTooLong), and 0 for any other value.
func (s *State) TooLong(path string) int {
	if s == nil || !s.values[path].IsTooLong() {
		return 0
	}
	longest := 0
	for _, value := range s.values[path].raw {
		longest = max(longest, len(value))
	}
	return longest
}

// sealable returns the state as a checkpoint keeps it (SetTooLong).
func (s *State) sealable() *State {
	kept := s
	for path, value := range s.values {
		if !value.IsTooLong() {
			continue
		}
		if kept == s {
			kept = s.clone()
		}
		if value.before.kind == KindMissing {
			delete(kept.values, path)
		} else {
			kept.values[path] = value.before.clone()
		}
	}
	return kept
}

// Clear records an explicit empty value. A field codec that distinguishes
// empty from null should call SetNull for its null representation.
func (s *State) Clear(path string) error {
	return s.Set(path, Present())
}

// Reset removes initialization so the next lifecycle may source the record or
// field default again.
func (s *State) Reset(path string) error {
	if err := validatePath(path, 0); err != nil {
		return err
	}
	delete(s.deferred, path)
	if _, ok := s.values[path]; ok {
		delete(s.values, path)
		s.bump()
	}
	return nil
}

// DeferReset marks a value for ApplyDeferredResets to reset. Until then it
// stays readable, and a write to its path (Set, Reset, Initialize, or Replace
// with another value) cancels the reset.
func (s *State) DeferReset(path string) error {
	if err := validatePath(path, 0); err != nil {
		return err
	}
	if _, ok := s.values[path]; !ok {
		return nil
	}
	if s.deferred == nil {
		s.deferred = make(map[string]struct{})
	}
	s.deferred[path] = struct{}{}
	return nil
}

// ApplyDeferredResets resets every value DeferReset marked and returns their
// paths, sorted.
func (s *State) ApplyDeferredResets() []string {
	if s == nil || len(s.deferred) == 0 {
		return nil
	}
	var paths []string
	for path := range s.deferred {
		if _, ok := s.values[path]; ok {
			delete(s.values, path)
			paths = append(paths, path)
		}
	}
	s.deferred = nil
	if len(paths) > 0 {
		sort.Strings(paths)
		s.bump()
	}
	return paths
}

// SetCollection replaces the server-owned item identity/order for one
// repeater. Item IDs are opaque values generated by the server and must be
// unique within the collection.
func (s *State) SetCollection(path string, itemIDs []string) error {
	return s.setCollection(path, itemIDs, false)
}

// InitializeCollection establishes a server-created collection only when it
// is absent. When a dynamic branch first appears after a clean baseline, its
// initial item order becomes part of that baseline rather than a user edit.
func (s *State) InitializeCollection(path string, itemIDs []string) (bool, error) {
	if _, exists := s.Collection(path); exists {
		return false, nil
	}
	if err := s.setCollection(path, itemIDs, true); err != nil {
		return false, err
	}
	return true, nil
}

func (s *State) setCollection(path string, itemIDs []string, captureBaseline bool) error {
	if err := validatePath(path, 0); err != nil {
		return err
	}
	seen := make(map[string]struct{}, len(itemIDs))
	ids := make([]string, len(itemIDs))
	for index, itemID := range itemIDs {
		if err := validateItemID(itemID); err != nil {
			return err
		}
		if _, exists := seen[itemID]; exists {
			return errors.New("collection contains duplicate item IDs")
		}
		seen[itemID] = struct{}{}
		ids[index] = itemID
	}
	if s.collections == nil {
		s.collections = make(map[string]Collection)
	}
	s.collections[path] = Collection{Path: path, ItemIDs: ids}
	if captureBaseline && s.baseline.IsSet() {
		if s.baseline.collectionOrder == nil {
			s.baseline.collectionOrder = make(map[string][]string)
		}
		s.baseline.collectionOrder[path] = cloneStrings(ids)
		s.baseline.rootDigest = baselineRootDigest(s.baseline.fieldDigests, s.baseline.order, s.baseline.collectionOrder)
	}
	s.bump()
	return nil
}

func (s *State) Collection(path string) (Collection, bool) {
	if s == nil {
		return Collection{}, false
	}
	collection, ok := s.collections[path]
	if !ok {
		return Collection{}, false
	}
	return collection.clone(), true
}

// Collections lists the draft's repeaters, sorted by path. It copies only the
// repeaters, not the draft's values: forms ask for them for every field.
func (s *State) Collections() []Collection {
	if s == nil {
		return []Collection{}
	}
	return View{collections: s.collections}.Collections()
}

// RebaseCollectionPaths follows the same item IDs after structural commands
// change their positional indexes. Paths for removed items are discarded.
func (s *State) RebaseCollectionPaths(paths []string, previous []Collection) []string {
	if len(paths) == 0 || len(previous) == 0 {
		return paths
	}
	current := make(map[string]map[string]int, len(previous))
	for _, collection := range s.Collections() {
		indexes := make(map[string]int, len(collection.ItemIDs))
		for index, id := range collection.ItemIDs {
			indexes[id] = index
		}
		current[collection.Path] = indexes
	}
	rebased := make([]string, 0, len(paths))
	for _, path := range paths {
		keep := true
		for _, collection := range previous {
			start, end, oldIndex, matched := collectionIndexInPath(path, collection.Path)
			if !matched {
				continue
			}
			if oldIndex >= len(collection.ItemIDs) {
				keep = false
				break
			}
			newIndex, found := current[collection.Path][collection.ItemIDs[oldIndex]]
			if !found {
				keep = false
				break
			}
			path = path[:start] + collection.Path + "[" + strconv.Itoa(newIndex) + "]" + path[end:]
			break
		}
		if keep {
			rebased = append(rebased, path)
		}
	}
	return rebased
}

// SetItemOrigin records the stored row a repeater item is: the item keeps its
// ID when a save moves its stored row, and only its origin changes.
func (s *State) SetItemOrigin(itemID string, origin RecordOrigin) error {
	if err := validateItemID(itemID); err != nil {
		return err
	}
	if err := validateRecordOrigin(origin); err != nil {
		return err
	}
	if current, ok := s.origins[itemID]; ok && current == origin {
		return nil
	}
	if s.origins == nil {
		s.origins = make(map[string]RecordOrigin)
	}
	s.origins[itemID] = origin
	s.bump()
	return nil
}

// ItemOrigin reports the stored row a repeater item was loaded from. An item
// ID sealed before origins were stored beside the IDs carries its origin in
// itself (RecordItemOrigin), which is read when there is no stored origin.
func (s *State) ItemOrigin(itemID string) (RecordOrigin, bool) {
	if s == nil {
		return RecordOrigin{}, false
	}
	if origin, ok := s.origins[itemID]; ok {
		return origin, true
	}
	index, fingerprint, ok := RecordItemOrigin(itemID)
	if !ok {
		return RecordOrigin{}, false
	}
	return RecordOrigin{Index: index, KeyFingerprint: fingerprint}, true
}

// sealedOrigins lists the origins of the items in the draft's collections,
// sorted by item ID: an origin whose item was removed is not kept.
func (s *State) sealedOrigins() ([]string, []RecordOrigin) {
	itemIDs := make([]string, 0, len(s.origins))
	// An item ID may appear in more than one collection; its origin is
	// sealed once.
	sealed := make(map[string]struct{}, len(s.origins))
	for _, collection := range s.collections {
		for _, itemID := range collection.ItemIDs {
			if _, ok := s.origins[itemID]; !ok {
				continue
			}
			if _, done := sealed[itemID]; done {
				continue
			}
			sealed[itemID] = struct{}{}
			itemIDs = append(itemIDs, itemID)
		}
	}
	sortStrings(itemIDs)
	origins := make([]RecordOrigin, len(itemIDs))
	for index, itemID := range itemIDs {
		origins[index] = s.origins[itemID]
	}
	return itemIDs, origins
}

const maxRecordOriginIndex = 1<<31 - 1

func validateRecordOrigin(origin RecordOrigin) error {
	if origin.Index < 0 || origin.Index > maxRecordOriginIndex {
		return errors.New("record row index is out of range")
	}
	if len(origin.KeyFingerprint) > 64 || strings.Trim(origin.KeyFingerprint, "0123456789abcdef") != "" {
		return errors.New("record row key fingerprint must be lowercase hex")
	}
	return nil
}

func (s *State) AddCollectionItem(path string) (string, error) {
	collection, ok := s.Collection(path)
	if !ok {
		return "", errors.New("collection is not initialized")
	}
	itemID, err := NewItemID()
	if err != nil {
		return "", err
	}
	itemIDs := append(collection.IDs(), itemID)
	if err := s.SetCollection(path, itemIDs); err != nil {
		return "", err
	}
	return itemID, nil
}

func (s *State) RemoveCollectionItem(path, itemID string) error {
	collection, ok := s.Collection(path)
	if !ok {
		return errors.New("collection is not initialized")
	}
	index := indexOfItem(collection.ItemIDs, itemID)
	if index < 0 {
		return errors.New("collection item does not belong to the draft")
	}
	indexMap := make(map[int]int, len(collection.ItemIDs)-1)
	next := 0
	for oldIndex := range collection.ItemIDs {
		if oldIndex == index {
			continue
		}
		indexMap[oldIndex] = next
		next++
	}
	s.rewriteCollectionState(path, indexMap)
	itemIDs := append([]string(nil), collection.ItemIDs[:index]...)
	itemIDs = append(itemIDs, collection.ItemIDs[index+1:]...)
	if err := s.SetCollection(path, itemIDs); err != nil {
		return err
	}
	return nil
}

// DuplicateCollectionItem inserts a copy of the item after it, with every
// value of the item, and returns the copy's ID.
func (s *State) DuplicateCollectionItem(path, itemID string) (string, error) {
	return s.DuplicateCollectionItemCopying(path, itemID, nil)
}

// DuplicateCollectionItemCopying is DuplicateCollectionItem copying only the
// values whose path in the original item (such as "Items[0].Note") copies
// accepts. The copy has no value at the other paths, as an added item has
// none. A nil copies copies every value.
func (s *State) DuplicateCollectionItemCopying(path, itemID string, copies func(path string) bool) (string, error) {
	collection, ok := s.Collection(path)
	if !ok {
		return "", errors.New("collection is not initialized")
	}
	index := indexOfItem(collection.ItemIDs, itemID)
	if index < 0 {
		return "", errors.New("collection item does not belong to the draft")
	}
	newID, err := NewItemID()
	if err != nil {
		return "", err
	}
	originalValues := make(map[string]Value, len(s.values))
	for key, value := range s.values {
		if _, _, oldIndex, found := collectionIndexInPath(key, path); found && oldIndex == index {
			if copies != nil && !copies(key) {
				continue
			}
			originalValues[key] = value.clone()
		}
	}
	indexMap := make(map[int]int, len(collection.ItemIDs))
	for oldIndex := range collection.ItemIDs {
		if oldIndex > index {
			indexMap[oldIndex] = oldIndex + 1
		} else {
			indexMap[oldIndex] = oldIndex
		}
	}
	s.rewriteCollectionState(path, indexMap)
	for key, value := range originalValues {
		newKey, keep := rewriteCollectionIndex(key, path, index+1)
		if keep {
			s.values[newKey] = value
		}
	}
	itemIDs := make([]string, 0, len(collection.ItemIDs)+1)
	itemIDs = append(itemIDs, collection.ItemIDs[:index+1]...)
	itemIDs = append(itemIDs, newID)
	itemIDs = append(itemIDs, collection.ItemIDs[index+1:]...)
	if err := s.SetCollection(path, itemIDs); err != nil {
		return "", err
	}
	return newID, nil
}

// ReorderCollection puts the items that order names in its sequence, in the
// places they hold among the others. The order can be that of a page which
// doesn't show the last change to the items yet: an item that is gone is
// skipped, and one that order doesn't name stays where it is.
func (s *State) ReorderCollection(path string, order []string) error {
	collection, ok := s.Collection(path)
	if !ok {
		return errors.New("collection is not initialized")
	}
	oldIndexes := make(map[string]int, len(collection.ItemIDs))
	for index, itemID := range collection.ItemIDs {
		oldIndexes[itemID] = index
	}
	var moved []string
	named := make(map[string]bool, len(order))
	for _, itemID := range order {
		if named[itemID] {
			return errors.New("reorder contains a duplicate collection item")
		}
		named[itemID] = true
		if _, exists := oldIndexes[itemID]; exists {
			moved = append(moved, itemID)
		}
	}
	itemIDs := slices.Clone(collection.ItemIDs)
	indexMap := make(map[int]int, len(itemIDs))
	for index, itemID := range collection.ItemIDs {
		if named[itemID] {
			itemIDs[index], moved = moved[0], moved[1:]
		}
		indexMap[oldIndexes[itemIDs[index]]] = index
	}
	s.rewriteCollectionState(path, indexMap)
	return s.SetCollection(path, itemIDs)
}

func indexOfItem(itemIDs []string, itemID string) int {
	for index, current := range itemIDs {
		if current == itemID {
			return index
		}
	}
	return -1
}

func (s *State) rewriteCollectionState(path string, indexMap map[int]int) {
	// A deferred reset names its value by index: apply it before the indexes
	// move, as an immediate reset would have been.
	s.ApplyDeferredResets()
	values := make(map[string]Value, len(s.values))
	for key, value := range s.values {
		newKey, keep, matched := rewriteCollectionIndexMap(key, path, indexMap)
		if !matched {
			newKey = key
			keep = true
		}
		if keep {
			values[newKey] = value.clone()
		}
	}
	s.values = values

	touched := make(map[string]struct{}, len(s.touched))
	for key := range s.touched {
		newKey, keep, matched := rewriteCollectionIndexMap(key, path, indexMap)
		if !matched {
			newKey = key
			keep = true
		}
		if keep {
			touched[newKey] = struct{}{}
		}
	}
	s.touched = touched

	contract := s.contract.clone()
	for index := range contract.Fields {
		newPath, keep, matched := rewriteCollectionIndexMap(contract.Fields[index].Path, path, indexMap)
		if matched && !keep {
			contract.Fields[index].Path = ""
			continue
		}
		if matched {
			contract.Fields[index].Path = newPath
		}
		newControl, controlKeep, controlMatched := rewriteCollectionIndexMap(contract.Fields[index].ControlName, path, indexMap)
		if controlMatched && !controlKeep {
			contract.Fields[index].ControlName = ""
		} else if controlMatched {
			contract.Fields[index].ControlName = newControl
		}
	}
	filtered := contract.Fields[:0]
	for _, field := range contract.Fields {
		if field.Path != "" {
			filtered = append(filtered, field)
		}
	}
	contract.Fields = filtered
	s.contract = contract
	s.bump()
}

func rewriteCollectionIndexMap(key, path string, indexMap map[int]int) (string, bool, bool) {
	start, end, oldIndex, matched := collectionIndexInPath(key, path)
	if !matched {
		return key, true, false
	}
	newIndex, keep := indexMap[oldIndex]
	if !keep {
		return "", false, true
	}
	return key[:start] + path + "[" + strconv.Itoa(newIndex) + "]" + key[end:], true, true
}

func rewriteCollectionIndex(key, path string, newIndex int) (string, bool) {
	start, end, _, matched := collectionIndexInPath(key, path)
	if !matched {
		return "", false
	}
	return key[:start] + path + "[" + strconv.Itoa(newIndex) + "]" + key[end:], true
}

// collectionIndexInPath finds the row index in a key under the collection at
// path, e.g. "Items[2].Note" for "Items". Both are full data paths, so the key
// must start with the collection path: "Archive.Items[2].Note" belongs to a
// different collection.
func collectionIndexInPath(key, path string) (int, int, int, bool) {
	needle := path + "["
	if !strings.HasPrefix(key, needle) {
		return 0, 0, 0, false
	}
	end := strings.IndexByte(key[len(needle):], ']')
	if end < 1 {
		return 0, 0, 0, false
	}
	end += len(needle)
	digits := key[len(needle):end]
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return 0, 0, 0, false
		}
	}
	index, err := strconv.Atoi(digits)
	if err != nil {
		return 0, 0, 0, false
	}
	tail := key[end+1:]
	if tail != "" && !strings.HasPrefix(tail, ".") {
		return 0, 0, 0, false
	}
	return 0, end + 1, index, true
}

// Initialize sets a field only when its entry is absent, or due to be reset
// (DeferReset). The boolean reports whether initialization happened.
func (s *State) Initialize(path string, value Value) (bool, error) {
	if err := validatePath(path, 0); err != nil {
		return false, err
	}
	if _, exists := s.values[path]; exists {
		if _, deferred := s.deferred[path]; !deferred {
			return false, nil
		}
	}
	if value.kind == KindMissing {
		return false, errors.New("missing value cannot be stored")
	}
	if s.values == nil {
		s.values = make(map[string]Value)
	}
	s.values[path] = value.clone()
	delete(s.deferred, path)
	if s.baseline.IsSet() {
		if s.baseline.fieldDigests == nil {
			s.baseline.fieldDigests = make(map[string]string)
		}
		if _, exists := s.baseline.fieldDigests[path]; !exists {
			s.baseline.fieldDigests[path] = valueDigest(path, value)
			s.baseline.rootDigest = baselineRootDigest(s.baseline.fieldDigests, s.baseline.order, s.baseline.collectionOrder)
		}
	}
	s.bump()
	return true, nil
}

// Replace replaces draft entries only. Identity, transport metadata, touched
// state, and the clean baseline remain untouched.
func (s *State) Replace(values map[string]Value) error {
	newValues := make(map[string]Value, len(values))
	for path, value := range values {
		if err := validatePath(path, 0); err != nil {
			return err
		}
		if value.kind == KindMissing {
			return errors.New("missing value cannot be stored")
		}
		newValues[path] = value.clone()
	}
	// A value passed through unchanged keeps its deferred reset.
	for path := range s.deferred {
		if value, ok := newValues[path]; !ok || !value.equal(s.values[path]) {
			delete(s.deferred, path)
		}
	}
	s.values = newValues
	s.bump()
	return nil
}

func (s *State) Touch(path string) error {
	if err := validatePath(path, 0); err != nil {
		return err
	}
	if s.touched == nil {
		s.touched = make(map[string]struct{})
	}
	if _, ok := s.touched[path]; !ok {
		s.touched[path] = struct{}{}
		s.bump()
	}
	return nil
}

// ClearTouched forgets which fields were touched.
func (s *State) ClearTouched() {
	if len(s.touched) == 0 {
		return
	}
	s.touched = nil
	s.bump()
}

func (s *State) IsTouched(path string) bool {
	_, ok := s.touched[path]
	return ok
}

func (s *State) TouchedPaths() []string {
	return s.View().TouchedPaths()
}

func (s *State) SetBaseline(baseline Baseline) {
	s.baseline = baseline.clone()
	s.bump()
}

func (s *State) SetBaselineFromCurrent(order []string) {
	s.baseline = computeBaseline(s.values, order, collectionOrderMap(s.collections))
	s.bump()
}

func (s *State) Baseline() Baseline {
	return s.baseline.clone()
}

func (s *State) IsDirty() bool {
	return s.View().Dirty()
}

// IsUnchanged reports whether path still holds its value in the baseline.
func (s *State) IsUnchanged(path string) bool {
	if s == nil {
		return false
	}
	value, held := s.values[path]
	digest, known := s.baseline.fieldDigests[path]
	return held && known && digest == valueDigest(path, value)
}

func (s *State) Identity() Identity {
	if s == nil {
		return Identity{}
	}
	return s.identity
}

// BindIdentity binds a newly-created state to its trusted lifecycle. An
// already-bound state may only be rebound to the identical identity.
func (s *State) BindIdentity(identity Identity) error {
	if s == nil {
		return errors.New("state is nil")
	}
	if s.identity.FormID != "" && s.identity != identity {
		return errors.New("state identity cannot be replaced")
	}
	s.identity = identity
	s.bump()
	return nil
}

// TransitionRecord binds a recordless draft to the record created by a
// successful save. The transition is one-way; an existing record identity
// cannot be replaced by a different record.
func (s *State) TransitionRecord(recordID string) error {
	if s == nil {
		return errors.New("state is nil")
	}
	if err := validateString(recordID, DefaultLimits().MaxStringBytes); err != nil {
		return err
	}
	if strings.TrimSpace(recordID) == "" {
		return errors.New("record identity cannot be empty")
	}
	if s.identity.RecordID != "" && s.identity.RecordID != recordID {
		return errors.New("state record identity cannot be replaced")
	}
	if s.identity.RecordID == recordID {
		return nil
	}
	s.identity.RecordID = recordID
	s.bump()
	return nil
}

func (s *State) Metadata() CheckpointMetadata {
	if s == nil {
		return CheckpointMetadata{}
	}
	return s.metadata
}

func (s *State) SetSubmissionContract(contract SubmissionContract) error {
	if err := validateContract(contract, DefaultLimits()); err != nil {
		return err
	}
	s.contract = contract.clone()
	s.bump()
	return nil
}

func (s *State) SubmissionContract() SubmissionContract {
	return s.contract.clone()
}

func (s *State) SetAdvisory(advisory Advisory) error {
	if advisory.ObservedAt < 0 {
		return errors.New("advisory timestamp cannot be negative")
	}
	if err := validateString(advisory.InstanceID, DefaultLimits().MaxStringBytes); err != nil {
		return err
	}
	s.advisory = advisory
	s.bump()
	return nil
}

func (s *State) Advisory() Advisory {
	if s == nil {
		return Advisory{}
	}
	return s.advisory
}

func (s *State) Generation() uint64 {
	if s == nil {
		return 0
	}
	return s.generation
}

func (s *State) bump() {
	s.generation++
}

func (s *State) ensureDraftID() error {
	if s.identity.DraftID != "" {
		return nil
	}
	itemID, err := NewItemID()
	if err != nil {
		return errors.New("could not create form draft identity")
	}
	s.identity.DraftID = itemID
	return nil
}

// NewItemID returns an opaque server-generated identity suitable for a
// repeater item. It is intentionally independent from model indexes.
func NewItemID() (string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(random[:]), nil
}

// NewRecordItemID returns an item identity for a repeater row loaded from the
// stored record. Besides being unique, it remembers which record row the item
// came from: its index, and a fingerprint of the row's own key when it has
// one ("" when not). Item IDs are minted by the server and sealed in the
// checkpoint, so a request cannot change what they say. They are visible in
// the page, so the caller passes a keyed fingerprint that does not reveal the
// key; it must be lowercase hex.
//
// Deprecated: an ID that holds its origin has to change when a save moves
// its stored row. Mint a plain ID (NewItemID) and record the origin beside
// it with State.SetItemOrigin.
func NewRecordItemID(index int, keyFingerprint string) (string, error) {
	if index < 0 {
		return "", errors.New("record row index cannot be negative")
	}
	if len(keyFingerprint) > 64 || strings.Trim(keyFingerprint, "0123456789abcdef") != "" {
		return "", errors.New("record row key fingerprint must be lowercase hex")
	}
	random, err := NewItemID()
	if err != nil {
		return "", err
	}
	return "r" + strconv.Itoa(index) + "-" + keyFingerprint + "-" + random, nil
}

// RecordItemOrigin reports the record row an item ID from NewRecordItemID
// was loaded from. Items added or duplicated in the draft have no origin.
// State.ItemOrigin reads it for IDs sealed in that format.
func RecordItemOrigin(itemID string) (index int, keyFingerprint string, ok bool) {
	rest, found := strings.CutPrefix(itemID, "r")
	if !found {
		return 0, "", false
	}
	indexText, rest, found := strings.Cut(rest, "-")
	if !found {
		return 0, "", false
	}
	keyFingerprint, _, found = strings.Cut(rest, "-")
	if !found {
		return 0, "", false
	}
	index, err := strconv.Atoi(indexText)
	if err != nil || index < 0 {
		return 0, "", false
	}
	return index, keyFingerprint, true
}

func cloneStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return append([]string(nil), values...)
}

func cloneStringMap(values map[string]string) map[string]string {
	if values == nil {
		return map[string]string{}
	}
	copyValues := make(map[string]string, len(values))
	for key, value := range values {
		copyValues[key] = value
	}
	return copyValues
}

func cloneStringSliceMap(values map[string][]string) map[string][]string {
	if values == nil {
		return map[string][]string{}
	}
	copyValues := make(map[string][]string, len(values))
	for key, value := range values {
		copyValues[key] = cloneStrings(value)
	}
	return copyValues
}

func collectionOrderMap(values map[string]Collection) map[string][]string {
	if len(values) == 0 {
		return nil
	}
	orders := make(map[string][]string, len(values))
	for path, collection := range values {
		orders[path] = collection.IDs()
	}
	return orders
}

func validateItemID(itemID string) error {
	if strings.TrimSpace(itemID) == "" {
		return errors.New("collection item ID is required")
	}
	return validateString(itemID, maxItemIDBytes)
}

const maxItemIDBytes = 256

func writeLengthPrefixed(dst interface{ Write([]byte) (int, error) }, value string) {
	var length [8]byte
	length[0] = byte(len(value) >> 56)
	length[1] = byte(len(value) >> 48)
	length[2] = byte(len(value) >> 40)
	length[3] = byte(len(value) >> 32)
	length[4] = byte(len(value) >> 24)
	length[5] = byte(len(value) >> 16)
	length[6] = byte(len(value) >> 8)
	length[7] = byte(len(value))
	_, _ = dst.Write(length[:])
	_, _ = dst.Write([]byte(value))
}

func validatePath(path string, maxSegments int) error {
	if strings.TrimSpace(path) == "" || strings.IndexByte(path, 0) >= 0 {
		return errors.New("field path is invalid")
	}
	segments := 1
	for i := 0; i < len(path); i++ {
		switch path[i] {
		case '.', ':':
			if path[i] == ':' && (i+1 >= len(path) || path[i+1] != ':') {
				return errors.New("field path is invalid")
			}
			if path[i] == ':' {
				i++
			}
			segments++
		}
	}
	if strings.HasPrefix(path, ".") || strings.HasSuffix(path, ".") || strings.Contains(path, "..") || strings.Contains(path, ":::") {
		return errors.New("field path is invalid")
	}
	if maxSegments > 0 && segments > maxSegments {
		return errors.New("field path is too deep")
	}
	return nil
}

func validateString(value string, maxBytes int) error {
	if strings.IndexByte(value, 0) >= 0 {
		return errors.New("string value is invalid")
	}
	if maxBytes > 0 && len(value) > maxBytes {
		return errors.New("string value is too large")
	}
	return nil
}

func validateContract(contract SubmissionContract, limits Limits) error {
	if contract.SchemaVersion != SubmissionContractVersion {
		return errors.New("submission contract version is unsupported")
	}
	if len(contract.Fields) > limits.MaxContractFields {
		return errors.New("submission contract is too large")
	}
	seen := make(map[string]struct{}, len(contract.Fields))
	seenControls := make(map[string]struct{}, len(contract.Fields))
	for _, field := range contract.Fields {
		if err := validateString(field.Path, limits.MaxStringBytes); err != nil {
			return err
		}
		if err := validatePath(field.Path, limits.MaxPathSegments); err != nil {
			return err
		}
		if _, exists := seen[field.Path]; exists {
			return fmt.Errorf("duplicate field contract")
		}
		seen[field.Path] = struct{}{}
		if field.ControlName != "" {
			if _, exists := seenControls[field.ControlName]; exists {
				return errors.New("duplicate control contract")
			}
			seenControls[field.ControlName] = struct{}{}
		}
		if field.Omission != OmissionAccept && field.Omission != OmissionRetain && field.Omission != OmissionReject {
			return errors.New("field omission policy is unsupported")
		}
		for _, value := range []string{field.ControlName, field.Omission, field.Codec, field.CodecVersion} {
			if err := validateString(value, limits.MaxStringBytes); err != nil {
				return err
			}
		}
		if len(field.Parameters) > limits.MaxContractParameters {
			return errors.New("field contract parameters are too large")
		}
		if !validDigest(field.BrowserFingerprint) || !validDigest(field.AcceptedBrowserFingerprint) {
			return errors.New("field browser comparison fingerprint is invalid")
		}
		for key, value := range field.Parameters {
			if err := validateString(key, limits.MaxStringBytes); err != nil {
				return err
			}
			if err := validateString(value, limits.MaxStringBytes); err != nil {
				return err
			}
		}
	}
	return nil
}
