package formstate

import (
	"bytes"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/chacha20poly1305"
)

const (
	checkpointVersion    byte = 1
	checkpointMagic           = "IRS"
	hkdfInfo                  = "iridium/form-state/v1/xchacha20-poly1305"
	maxKeyIDBytes             = 64
	maxBindingValueBytes      = 64 << 10
	clockSkew                 = 2 * time.Minute
)

var (
	ErrInvalidState  = errors.New("invalid form state")
	ErrExpired       = errors.New("form state expired")
	ErrTooLarge      = errors.New("form state is too large")
	ErrConfiguration = errors.New("form state configuration is invalid")
	ErrRefused       = errors.New("form change refused")
)

type FailureKind uint8

const (
	FailureInvalid FailureKind = iota + 1
	FailureExpired
	FailureTooLarge
	FailureConfiguration
	// FailureRefused answers a save with a structural change (adding,
	// removing, duplicating or moving a repeater row) that the form no longer
	// allows, such as a row past the maximum. Only that change is dropped:
	// the checkpoint is still valid and the form can continue. Another
	// request leaves such a change out and goes on.
	FailureRefused
)

// Failure is intentionally safe to return to a client. Cryptographic and
// parsing details are kept internal so tampering cannot become an oracle.
type Failure struct {
	kind FailureKind
}

// NewFailure lets integration layers return the same safe protocol errors
// without exposing parser or cryptographic details to the browser.
func NewFailure(kind FailureKind) error {
	return &Failure{kind: kind}
}

// Kind reports which safe protocol failure this is.
func (e *Failure) Kind() FailureKind {
	if e == nil {
		return FailureInvalid
	}
	switch e.kind {
	case FailureExpired, FailureTooLarge, FailureConfiguration, FailureRefused:
		return e.kind
	default:
		return FailureInvalid
	}
}

// Error returns the English message. Responses to a browser should use
// TranslationKey so the message follows the request's locale.
func (e *Failure) Error() string {
	if e == nil {
		return ""
	}
	switch e.Kind() {
	case FailureExpired:
		return "This form can no longer be continued. Reload it to continue."
	case FailureTooLarge:
		return "This form holds too much. Shorten or remove some of it and try again."
	case FailureConfiguration:
		return "Form state is unavailable. Contact an administrator."
	case FailureRefused:
		return "That change could not be applied."
	default:
		return "This form can no longer be continued. Reload it to continue."
	}
}

// TranslationKey returns the i18n key of the message shown to the user.
func (e *Failure) TranslationKey() string {
	switch e.Kind() {
	case FailureExpired:
		return "errors.form_state.expired"
	case FailureTooLarge:
		return "errors.form_state.too_large"
	case FailureConfiguration:
		return "errors.form_state.unavailable"
	case FailureRefused:
		return "errors.form_state.change_refused"
	default:
		return "errors.form_state.invalid"
	}
}

func (e *Failure) Unwrap() error {
	if e == nil {
		return nil
	}
	switch e.kind {
	case FailureExpired:
		return ErrExpired
	case FailureTooLarge:
		return ErrTooLarge
	case FailureConfiguration:
		return ErrConfiguration
	case FailureRefused:
		return ErrRefused
	default:
		return ErrInvalidState
	}
}

func (e *Failure) HTTPStatus() int {
	if e == nil {
		return http.StatusBadRequest
	}
	switch e.kind {
	case FailureTooLarge:
		return http.StatusRequestEntityTooLarge
	case FailureConfiguration:
		return http.StatusInternalServerError
	default:
		return http.StatusBadRequest
	}
}

type Key struct {
	ID       string
	Material []byte
}

type Config struct {
	Active   Key
	Previous []Key

	TokenLifetime time.Duration
	DraftLifetime time.Duration
	Limits        Limits
	Clock         func() time.Time
}

func DefaultConfig(active Key) Config {
	return Config{
		Active:        active,
		TokenLifetime: 8 * time.Hour,
		DraftLifetime: 24 * time.Hour,
		Limits:        DefaultLimits(),
	}
}

type Binding struct {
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

func (b Binding) identity() Identity {
	return Identity{
		FormID: b.FormID, RouteFamily: b.RouteFamily, Panel: b.Panel, Tenant: b.Tenant,
		UserID: b.UserID, SessionID: b.SessionID, Operation: b.Operation, RecordID: b.RecordID,
		FEID: b.FEID, DraftID: b.DraftID,
	}
}

func (b Binding) valid() bool {
	return b.FormID != "" && b.RouteFamily != "" && b.Operation != "" && b.SessionID != ""
}

func (b Binding) validForOpen() bool {
	return b.FormID != "" && b.RouteFamily != "" && b.SessionID != ""
}

func bindingBytes(binding Binding) []byte {
	var buffer bytes.Buffer
	buffer.WriteString("iridium-form-binding-v1")
	for _, value := range []string{
		binding.FormID, binding.RouteFamily, binding.Panel, binding.Tenant, binding.UserID,
		binding.SessionID, binding.Operation, binding.RecordID, binding.FEID, binding.DraftID,
	} {
		var length [4]byte
		binary.BigEndian.PutUint32(length[:], uint32(len(value)))
		buffer.Write(length[:])
		buffer.WriteString(value)
	}
	return buffer.Bytes()
}

type checkpointHeader struct {
	keyID     string
	operation string
	feid      string
	nonce     []byte
	length    int
}

func makeCheckpointHeader(keyID, operation, feid string, nonce []byte) ([]byte, error) {
	if len(keyID) == 0 || len(keyID) > 255 || len(nonce) != chacha20poly1305.NonceSizeX {
		return nil, ErrConfiguration
	}
	for _, value := range []string{keyID, operation, feid} {
		if err := validateString(value, maxBindingValueBytes); err != nil {
			return nil, err
		}
	}
	if len(keyID) > maxKeyIDBytes {
		return nil, ErrConfiguration
	}
	header := make([]byte, 0, len(checkpointMagic)+2+len(keyID)+4+len(operation)+4+len(feid)+len(nonce))
	header = append(header, checkpointMagic...)
	header = append(header, checkpointVersion, byte(len(keyID)))
	header = append(header, keyID...)
	appendLength := func(value string) {
		var length [4]byte
		binary.BigEndian.PutUint32(length[:], uint32(len(value)))
		header = append(header, length[:]...)
		header = append(header, value...)
	}
	appendLength(operation)
	appendLength(feid)
	header = append(header, nonce...)
	return header, nil
}

func parseCheckpointHeader(data []byte) (checkpointHeader, bool) {
	var header checkpointHeader
	if len(data) < len(checkpointMagic)+2 {
		return header, false
	}
	if string(data[:len(checkpointMagic)]) != checkpointMagic || data[len(checkpointMagic)] != checkpointVersion {
		return header, false
	}
	position := len(checkpointMagic) + 1
	keyIDLength := int(data[position])
	position++
	if keyIDLength == 0 || keyIDLength > maxKeyIDBytes || len(data)-position < keyIDLength {
		return header, false
	}
	header.keyID = string(data[position : position+keyIDLength])
	position += keyIDLength
	readString := func() (string, bool) {
		if len(data)-position < 4 {
			return "", false
		}
		length := binary.BigEndian.Uint32(data[position : position+4])
		position += 4
		if length > maxBindingValueBytes || uint64(length) > uint64(len(data)-position) {
			return "", false
		}
		value := string(data[position : position+int(length)])
		position += int(length)
		if err := validateString(value, maxBindingValueBytes); err != nil {
			return "", false
		}
		return value, true
	}
	var ok bool
	if header.operation, ok = readString(); !ok {
		return checkpointHeader{}, false
	}
	if header.feid, ok = readString(); !ok {
		return checkpointHeader{}, false
	}
	if len(data)-position < chacha20poly1305.NonceSizeX+chacha20poly1305.Overhead {
		return checkpointHeader{}, false
	}
	header.nonce = data[position : position+chacha20poly1305.NonceSizeX]
	header.length = position + chacha20poly1305.NonceSizeX
	return header, true
}

type Codec struct {
	config Config
	keys   map[string][]byte
}

func NewCodec(config Config) (*Codec, error) {
	if config.TokenLifetime <= 0 {
		config.TokenLifetime = 8 * time.Hour
	}
	if config.DraftLifetime <= 0 {
		config.DraftLifetime = 24 * time.Hour
	}
	config.Limits = config.Limits.withDefaults()
	if err := config.Limits.validate(); err != nil {
		return nil, &Failure{kind: FailureConfiguration}
	}
	if config.TokenLifetime > config.DraftLifetime {
		return nil, &Failure{kind: FailureConfiguration}
	}
	if config.Clock == nil {
		config.Clock = time.Now
	}
	if err := validateKey(config.Active); err != nil {
		return nil, &Failure{kind: FailureConfiguration}
	}
	if len(config.Previous) > 2 {
		return nil, &Failure{kind: FailureConfiguration}
	}
	keys := make(map[string][]byte, 3)
	keys[config.Active.ID] = append([]byte(nil), config.Active.Material...)
	for _, key := range config.Previous {
		if err := validateKey(key); err != nil {
			return nil, &Failure{kind: FailureConfiguration}
		}
		if _, exists := keys[key.ID]; exists {
			return nil, &Failure{kind: FailureConfiguration}
		}
		keys[key.ID] = append([]byte(nil), key.Material...)
	}
	return &Codec{config: config, keys: keys}, nil
}

func validateKey(key Key) error {
	if key.ID == "" || len(key.ID) > maxKeyIDBytes || strings.IndexByte(key.ID, 0) >= 0 {
		return errors.New("key ID is invalid")
	}
	if len(key.Material) != chacha20poly1305.KeySize {
		return errors.New("form-state key must be 32 bytes")
	}
	return nil
}

func (c *Codec) Seal(state *State, binding Binding) (string, error) {
	if c == nil {
		return "", &Failure{kind: FailureConfiguration}
	}
	return c.sealAt(state, binding, c.config.Clock())
}

func (c *Codec) SealAt(state *State, binding Binding, now time.Time) (string, error) {
	return c.sealAt(state, binding, now)
}

func (c *Codec) sealAt(state *State, binding Binding, now time.Time) (string, error) {
	if c == nil || state == nil || !binding.valid() {
		return "", &Failure{kind: FailureInvalid}
	}
	if err := validateBindingValues(binding, c.config.Limits); err != nil {
		return "", &Failure{kind: FailureInvalid}
	}
	candidate := state.clone()
	if candidate.identity.FormID == "" {
		candidate.identity = binding.identity()
	} else if !identityMatchesBinding(candidate.identity, binding) {
		return "", &Failure{kind: FailureInvalid}
	}
	if candidate.identity.DraftID == "" {
		if binding.DraftID != "" {
			candidate.identity.DraftID = binding.DraftID
		} else if err := candidate.ensureDraftID(); err != nil {
			return "", &Failure{kind: FailureConfiguration}
		}
	}
	if binding.DraftID != "" && candidate.identity.DraftID != binding.DraftID {
		return "", &Failure{kind: FailureInvalid}
	}
	if candidate.metadata.AbsoluteExpiresAt == 0 {
		candidate.metadata.AbsoluteExpiresAt = now.Add(c.config.DraftLifetime).Unix()
	}
	absoluteExpiry := time.Unix(candidate.metadata.AbsoluteExpiresAt, 0)
	if !now.Before(absoluteExpiry) {
		return "", &Failure{kind: FailureExpired}
	}
	expires := now.Add(c.config.TokenLifetime)
	if expires.After(absoluteExpiry) {
		expires = absoluteExpiry
	}
	candidate.metadata.Revision++
	candidate.metadata.IssuedAt = now.Unix()
	candidate.metadata.ExpiresAt = expires.Unix()

	payload, err := c.encodeState(candidate.sealable())
	if err != nil {
		return "", err
	}

	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	if _, err := rand.Read(nonce); err != nil {
		return "", &Failure{kind: FailureConfiguration}
	}
	header, err := makeCheckpointHeader(c.config.Active.ID, binding.Operation, binding.FEID, nonce)
	if err != nil {
		return "", &Failure{kind: FailureConfiguration}
	}
	if err := c.checkTokenSize(header, payload); err != nil {
		return "", err
	}

	aead, err := c.aeadFor(c.config.Active.ID)
	if err != nil {
		return "", &Failure{kind: FailureConfiguration}
	}
	sealed := aead.Seal(nil, nonce, payload, authenticatedData(header, binding))
	tokenBytes := append(header, sealed...)
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	*state = *candidate
	return token, nil
}

// draftTooLarge is the failure of a draft over one of the Limits. It names the
// limit for the log; the user is told only that the form is too large.
func draftTooLarge(size int, name string, limit int) error {
	return fmt.Errorf("the form's draft takes up %d bytes, and FormStateLimits.%s is %d: %w", size, name, limit, NewFailure(FailureTooLarge))
}

func (c *Codec) Open(token string, binding Binding) (*State, error) {
	if c == nil {
		return nil, &Failure{kind: FailureConfiguration}
	}
	return c.openAt(token, binding, c.config.Clock())
}

func (c *Codec) OpenAt(token string, binding Binding, now time.Time) (*State, error) {
	return c.openAt(token, binding, now)
}

func (c *Codec) openAt(token string, binding Binding, now time.Time) (*State, error) {
	if c == nil || !binding.validForOpen() || len(token) == 0 {
		return nil, &Failure{kind: FailureInvalid}
	}
	if len(token) > c.config.Limits.MaxEncodedTokenBytes {
		return nil, &Failure{kind: FailureTooLarge}
	}
	if err := validateBindingValues(binding, c.config.Limits); err != nil {
		return nil, &Failure{kind: FailureInvalid}
	}
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, &Failure{kind: FailureInvalid}
	}
	header, ok := parseCheckpointHeader(decoded)
	if !ok {
		return nil, &Failure{kind: FailureInvalid}
	}
	aadBinding := binding
	if aadBinding.Operation == "" {
		aadBinding.Operation = header.operation
	}
	if aadBinding.FEID == "" {
		aadBinding.FEID = header.feid
	}
	if err := validateBindingValues(aadBinding, c.config.Limits); err != nil {
		return nil, &Failure{kind: FailureInvalid}
	}
	sealed := decoded[header.length:]
	if len(sealed)-chacha20poly1305.Overhead > c.config.Limits.MaxPlaintextBytes {
		return nil, &Failure{kind: FailureTooLarge}
	}
	aead, err := c.aeadFor(header.keyID)
	if err != nil {
		return nil, &Failure{kind: FailureInvalid}
	}
	decodedPayload, err := aead.Open(nil, header.nonce, sealed, authenticatedData(decoded[:header.length], aadBinding))
	if err != nil {
		return nil, &Failure{kind: FailureInvalid}
	}
	if len(decodedPayload) > c.config.Limits.MaxPlaintextBytes {
		return nil, &Failure{kind: FailureTooLarge}
	}
	state, err := c.decodeState(decodedPayload)
	if err != nil {
		return nil, err
	}
	if !identityMatchesBinding(state.identity, binding) {
		return nil, &Failure{kind: FailureInvalid}
	}
	metadata := state.metadata
	if metadata.IssuedAt > now.Add(clockSkew).Unix() || metadata.ExpiresAt < metadata.IssuedAt || metadata.AbsoluteExpiresAt < metadata.ExpiresAt {
		return nil, &Failure{kind: FailureInvalid}
	}
	if now.Unix() >= metadata.ExpiresAt || now.Unix() >= metadata.AbsoluteExpiresAt {
		return nil, &Failure{kind: FailureExpired}
	}
	return state, nil
}

func identityMatchesBinding(identity Identity, binding Binding) bool {
	return identity.FormID == binding.FormID && identity.RouteFamily == binding.RouteFamily && identity.Panel == binding.Panel &&
		identity.Tenant == binding.Tenant && identity.UserID == binding.UserID && identity.SessionID == binding.SessionID &&
		(identity.Operation == binding.Operation || binding.Operation == "") && identity.RecordID == binding.RecordID &&
		(identity.FEID == binding.FEID || binding.FEID == "") && (identity.DraftID == binding.DraftID || binding.DraftID == "")
}

func authenticatedData(header []byte, binding Binding) []byte {
	data := make([]byte, 0, len(header)+len(bindingBytes(binding)))
	data = append(data, header...)
	data = append(data, bindingBytes(binding)...)
	return data
}

func validateBindingValues(binding Binding, limits Limits) error {
	for _, value := range []string{
		binding.FormID, binding.RouteFamily, binding.Panel, binding.Tenant, binding.UserID, binding.SessionID,
		binding.Operation, binding.RecordID, binding.FEID, binding.DraftID,
	} {
		if err := validateString(value, minPositive(limits.MaxStringBytes, maxBindingValueBytes)); err != nil {
			return err
		}
	}
	return nil
}

func minPositive(a, b int) int {
	if a <= 0 {
		return b
	}
	if a < b {
		return a
	}
	return b
}

func (c *Codec) aeadFor(keyID string) (cipherAEAD, error) {
	material, ok := c.keys[keyID]
	if !ok {
		return nil, errors.New("unknown key")
	}
	derived, err := hkdf.Key(sha256.New, material, nil, hkdfInfo, chacha20poly1305.KeySize)
	if err != nil {
		return nil, err
	}
	return newAEAD(derived)
}

type cipherAEAD interface {
	Open(dst, nonce, ciphertext, additionalData []byte) ([]byte, error)
	Seal(dst, nonce, plaintext, additionalData []byte) []byte
}

func newAEAD(key []byte) (cipherAEAD, error) {
	return chacha20poly1305.NewX(key)
}

func (c *Codec) encodeState(state *State) ([]byte, error) {
	if err := state.validate(c.config.Limits); err != nil {
		return nil, err
	}
	payload, err := encodeCheckpointPayload(state)
	if err != nil {
		return nil, err
	}
	if limit := c.config.Limits.MaxPlaintextBytes; len(payload) > limit {
		return nil, draftTooLarge(len(payload), "MaxPlaintextBytes", limit)
	}
	return payload, nil
}

// checkTokenSize refuses a payload whose token would be over the limit.
func (c *Codec) checkTokenSize(header, payload []byte) error {
	size := base64.RawURLEncoding.EncodedLen(len(header) + len(payload) + chacha20poly1305.Overhead)
	if limit := c.config.Limits.MaxEncodedTokenBytes; size > limit {
		return draftTooLarge(size, "MaxEncodedTokenBytes", limit)
	}
	return nil
}

// CheckSize returns the error that Seal has for a draft over a limit. A save
// asks before it stores the record, as its answer is sealed after.
func (c *Codec) CheckSize(state *State) error {
	if c == nil || state == nil {
		return &Failure{kind: FailureConfiguration}
	}
	payload, err := c.encodeState(state.sealable())
	if err != nil {
		return err
	}
	nonce := make([]byte, chacha20poly1305.NonceSizeX)
	header, err := makeCheckpointHeader(c.config.Active.ID, state.identity.Operation, state.identity.FEID, nonce)
	if err != nil {
		return &Failure{kind: FailureConfiguration}
	}
	return c.checkTokenSize(header, payload)
}

func (s *State) validate(limits Limits) error {
	if s == nil {
		return &Failure{kind: FailureInvalid}
	}
	if len(s.values) > limits.MaxFields {
		return &Failure{kind: FailureTooLarge}
	}
	if len(s.collections) > limits.MaxCollections {
		return &Failure{kind: FailureTooLarge}
	}
	for path, collection := range s.collections {
		if err := validatePath(path, limits.MaxPathSegments); err != nil || path != collection.Path {
			return &Failure{kind: FailureInvalid}
		}
		if len(collection.ItemIDs) > limits.MaxCollectionItems {
			return &Failure{kind: FailureTooLarge}
		}
		seenItems := make(map[string]struct{}, len(collection.ItemIDs))
		for _, itemID := range collection.ItemIDs {
			if err := validateItemID(itemID); err != nil {
				return &Failure{kind: FailureInvalid}
			}
			if _, exists := seenItems[itemID]; exists {
				return &Failure{kind: FailureInvalid}
			}
			seenItems[itemID] = struct{}{}
		}
	}
	for path, value := range s.values {
		if err := validatePath(path, limits.MaxPathSegments); err != nil {
			return &Failure{kind: FailureInvalid}
		}
		if len(value.values) > limits.MaxValuesPerField || len(value.raw) > limits.MaxValuesPerField {
			return &Failure{kind: FailureTooLarge}
		}
		// How long each may be is decided when a browser sends it (Limits.TooLong).
		// A value from the record or a callback has only the draft's own limit.
		for _, item := range append(cloneStrings(value.values), value.raw...) {
			if err := validateString(item, 0); err != nil {
				return &Failure{kind: FailureInvalid}
			}
		}
		if err := validateString(value.message, limits.MaxStringBytes); err != nil {
			return &Failure{kind: FailureTooLarge}
		}
	}
	for _, path := range rangeStrings(s.touched) {
		if err := validatePath(path, limits.MaxPathSegments); err != nil {
			return &Failure{kind: FailureInvalid}
		}
	}
	if len(s.touched) > limits.MaxFields {
		return &Failure{kind: FailureTooLarge}
	}
	if len(s.baseline.fieldDigests) > limits.MaxFields || len(s.baseline.order) > limits.MaxCommandOrder {
		return &Failure{kind: FailureTooLarge}
	}
	if len(s.baseline.collectionOrder) > limits.MaxCollections {
		return &Failure{kind: FailureTooLarge}
	}
	for path, itemIDs := range s.baseline.collectionOrder {
		if err := validatePath(path, limits.MaxPathSegments); err != nil || len(itemIDs) > limits.MaxCollectionItems {
			return &Failure{kind: FailureInvalid}
		}
		seenItems := make(map[string]struct{}, len(itemIDs))
		for _, itemID := range itemIDs {
			if err := validateItemID(itemID); err != nil {
				return &Failure{kind: FailureInvalid}
			}
			if _, exists := seenItems[itemID]; exists {
				return &Failure{kind: FailureInvalid}
			}
			seenItems[itemID] = struct{}{}
		}
	}
	if s.baseline.rootDigest != "" && !validDigest(s.baseline.rootDigest) {
		return &Failure{kind: FailureInvalid}
	}
	seenOrder := make(map[string]struct{}, len(s.baseline.order))
	for _, item := range s.baseline.order {
		if err := validateString(item, limits.MaxStringBytes); err != nil {
			return &Failure{kind: FailureInvalid}
		}
		if _, exists := seenOrder[item]; exists {
			return &Failure{kind: FailureInvalid}
		}
		seenOrder[item] = struct{}{}
	}
	for path, digest := range s.baseline.fieldDigests {
		if err := validatePath(path, limits.MaxPathSegments); err != nil || !validDigest(digest) {
			return &Failure{kind: FailureInvalid}
		}
	}
	if err := validateContract(s.contract, limits); err != nil {
		return &Failure{kind: FailureInvalid}
	}
	if err := validateString(s.advisory.InstanceID, limits.MaxStringBytes); err != nil {
		return &Failure{kind: FailureTooLarge}
	}
	return nil
}

func (c *Codec) decodeState(data []byte) (*State, error) {
	return decodeCheckpointPayload(data, c.config.Limits)
}
func validDigest(value string) bool {
	if len(value) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

func rangeStrings(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	return result
}
