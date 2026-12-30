package formstate

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
)

// checkpointPayloadVersion 2 adds the repeater items' record origins after
// the collections; a version 1 payload has none (its item IDs hold them).
const checkpointPayloadVersion byte = 2

var (
	errCheckpointPayloadInvalid  = errors.New("invalid checkpoint payload")
	errCheckpointPayloadTooLarge = errors.New("checkpoint payload is too large")
)

// The payload uses fixed section ordering and length-prefixed values. It is
// authenticated by the outer checkpoint, while the binary representation
// avoids repeating JSON member names and stores digests in their raw form.
type checkpointPayloadWriter struct {
	data []byte
	err  error
}

func (w *checkpointPayloadWriter) writeByte(value byte) {
	if w.err == nil {
		w.data = append(w.data, value)
	}
}

func (w *checkpointPayloadWriter) writeUvarint(value uint64) {
	if w.err != nil {
		return
	}
	var encoded [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(encoded[:], value)
	w.data = append(w.data, encoded[:n]...)
}

func (w *checkpointPayloadWriter) writeVarint(value int64) {
	if w.err != nil {
		return
	}
	var encoded [binary.MaxVarintLen64]byte
	n := binary.PutVarint(encoded[:], value)
	w.data = append(w.data, encoded[:n]...)
}

func (w *checkpointPayloadWriter) writeBytes(value []byte) {
	if w.err != nil {
		return
	}
	w.writeUvarint(uint64(len(value)))
	if w.err == nil {
		w.data = append(w.data, value...)
	}
}

func (w *checkpointPayloadWriter) writeString(value string) {
	w.writeBytes([]byte(value))
}

func (w *checkpointPayloadWriter) writeDigest(value string) {
	if w.err != nil {
		return
	}
	decoded, err := hex.DecodeString(value)
	if err != nil || len(decoded) != sha256.Size {
		w.err = errCheckpointPayloadInvalid
		return
	}
	w.data = append(w.data, decoded...)
}

func (w *checkpointPayloadWriter) writeOptionalDigest(value string) {
	if value == "" {
		w.writeByte(0)
		return
	}
	w.writeByte(1)
	w.writeDigest(value)
}

func encodeCheckpointPayload(state *State) ([]byte, error) {
	return encodeCheckpointPayloadVersion(state, checkpointPayloadVersion)
}

func encodeCheckpointPayloadVersion(state *State, version byte) ([]byte, error) {
	var writer checkpointPayloadWriter
	writer.writeByte(version)
	for _, value := range []string{
		state.identity.FormID, state.identity.RouteFamily, state.identity.Panel, state.identity.Tenant,
		state.identity.UserID, state.identity.SessionID, state.identity.Operation, state.identity.RecordID,
		state.identity.FEID, state.identity.DraftID,
	} {
		writer.writeString(value)
	}
	writer.writeUvarint(state.metadata.Revision)
	writer.writeVarint(state.metadata.IssuedAt)
	writer.writeVarint(state.metadata.ExpiresAt)
	writer.writeVarint(state.metadata.AbsoluteExpiresAt)

	paths := make([]string, 0, len(state.values))
	for path := range state.values {
		paths = append(paths, path)
	}
	sortStrings(paths)
	writer.writeUvarint(uint64(len(paths)))
	for _, path := range paths {
		value := state.values[path]
		writer.writeString(path)
		writer.writeByte(byte(value.kind))
		switch value.kind {
		case KindPresent:
			writeCheckpointStrings(&writer, value.values)
		case KindNull:
		case KindInvalid:
			writeCheckpointStrings(&writer, value.raw)
			writer.writeString(value.message)
		default:
			writer.err = errCheckpointPayloadInvalid
		}
	}

	collectionPaths := make([]string, 0, len(state.collections))
	for path := range state.collections {
		collectionPaths = append(collectionPaths, path)
	}
	sortStrings(collectionPaths)
	writer.writeUvarint(uint64(len(collectionPaths)))
	for _, path := range collectionPaths {
		writer.writeString(path)
		writeCheckpointStrings(&writer, state.collections[path].ItemIDs)
	}
	if version >= 2 {
		itemIDs, origins := state.sealedOrigins()
		writer.writeUvarint(uint64(len(itemIDs)))
		for index, itemID := range itemIDs {
			writer.writeString(itemID)
			writer.writeUvarint(uint64(origins[index].Index))
			writer.writeString(origins[index].KeyFingerprint)
		}
	}

	touched := state.TouchedPaths()
	writeCheckpointStrings(&writer, touched)

	writer.writeOptionalDigest(state.baseline.rootDigest)
	baselinePaths := make([]string, 0, len(state.baseline.fieldDigests))
	for path := range state.baseline.fieldDigests {
		baselinePaths = append(baselinePaths, path)
	}
	sortStrings(baselinePaths)
	writer.writeUvarint(uint64(len(baselinePaths)))
	for _, path := range baselinePaths {
		writer.writeString(path)
		writer.writeDigest(state.baseline.fieldDigests[path])
	}
	writeCheckpointStrings(&writer, state.baseline.order)

	baselineCollectionPaths := make([]string, 0, len(state.baseline.collectionOrder))
	for path := range state.baseline.collectionOrder {
		baselineCollectionPaths = append(baselineCollectionPaths, path)
	}
	sortStrings(baselineCollectionPaths)
	writer.writeUvarint(uint64(len(baselineCollectionPaths)))
	for _, path := range baselineCollectionPaths {
		writer.writeString(path)
		writeCheckpointStrings(&writer, state.baseline.collectionOrder[path])
	}

	writer.writeUvarint(uint64(state.contract.SchemaVersion))
	writer.writeUvarint(uint64(state.contract.ApplicationSchemaVersion))
	writer.writeUvarint(uint64(len(state.contract.Fields)))
	for _, field := range state.contract.Fields {
		writer.writeString(field.Path)
		writer.writeString(field.ControlName)
		writer.writeString(field.Omission)
		writer.writeString(field.Codec)
		writer.writeString(field.CodecVersion)
		writer.writeDigest(field.BrowserFingerprint)
		writer.writeDigest(field.AcceptedBrowserFingerprint)

		parameterKeys := make([]string, 0, len(field.Parameters))
		for key := range field.Parameters {
			parameterKeys = append(parameterKeys, key)
		}
		sortStrings(parameterKeys)
		writer.writeUvarint(uint64(len(parameterKeys)))
		for _, key := range parameterKeys {
			writer.writeString(key)
			writer.writeString(field.Parameters[key])
		}
	}

	writer.writeVarint(state.advisory.ObservedAt)
	writer.writeString(state.advisory.InstanceID)
	if writer.err != nil {
		return nil, writer.err
	}
	return writer.data, nil
}

// readCheckpointOrigins reads the record origins of the collections' items:
// each for an item in a collection, once.
func readCheckpointOrigins(reader *checkpointPayloadReader, state *State, limits Limits) error {
	items := make(map[string]struct{})
	for _, collection := range state.collections {
		for _, itemID := range collection.ItemIDs {
			items[itemID] = struct{}{}
		}
	}
	count, err := reader.readCount(len(items))
	if err != nil {
		return err
	}
	seen := make(map[string]struct{}, count)
	for range count {
		itemID, err := reader.readString(maxItemIDBytes)
		if err != nil {
			return err
		}
		index, err := reader.readUvarint()
		if err != nil {
			return err
		}
		fingerprint, err := reader.readString(64)
		if err != nil {
			return err
		}
		if _, ok := items[itemID]; !ok {
			return errCheckpointPayloadInvalid
		}
		if _, ok := seen[itemID]; ok {
			return errCheckpointPayloadInvalid
		}
		seen[itemID] = struct{}{}
		if index > maxRecordOriginIndex {
			return errCheckpointPayloadInvalid
		}
		if err := state.SetItemOrigin(itemID, RecordOrigin{Index: int(index), KeyFingerprint: fingerprint}); err != nil {
			return errCheckpointPayloadInvalid
		}
	}
	return nil
}

func writeCheckpointStrings(writer *checkpointPayloadWriter, values []string) {
	writer.writeUvarint(uint64(len(values)))
	for _, value := range values {
		writer.writeString(value)
	}
}

type checkpointPayloadReader struct {
	data   []byte
	offset int
	limits Limits
}

func (r *checkpointPayloadReader) readByte() (byte, error) {
	if r.offset >= len(r.data) {
		return 0, errCheckpointPayloadInvalid
	}
	value := r.data[r.offset]
	r.offset++
	return value, nil
}

func (r *checkpointPayloadReader) readUvarint() (uint64, error) {
	if r.offset >= len(r.data) {
		return 0, errCheckpointPayloadInvalid
	}
	value, size := binary.Uvarint(r.data[r.offset:])
	if size <= 0 {
		return 0, errCheckpointPayloadInvalid
	}
	r.offset += size
	return value, nil
}

func (r *checkpointPayloadReader) readVarint() (int64, error) {
	if r.offset >= len(r.data) {
		return 0, errCheckpointPayloadInvalid
	}
	value, size := binary.Varint(r.data[r.offset:])
	if size <= 0 {
		return 0, errCheckpointPayloadInvalid
	}
	r.offset += size
	return value, nil
}

func (r *checkpointPayloadReader) readCount(maximum int) (int, error) {
	value, err := r.readUvarint()
	if err != nil {
		return 0, err
	}
	if maximum > 0 && value > uint64(maximum) {
		return 0, errCheckpointPayloadTooLarge
	}
	if value > uint64(len(r.data)-r.offset) {
		return 0, errCheckpointPayloadInvalid
	}
	return int(value), nil
}

func (r *checkpointPayloadReader) readBytes(maximum int) ([]byte, error) {
	length, err := r.readUvarint()
	if err != nil {
		return nil, err
	}
	if maximum > 0 && length > uint64(maximum) {
		return nil, errCheckpointPayloadTooLarge
	}
	if length > uint64(len(r.data)-r.offset) {
		return nil, errCheckpointPayloadInvalid
	}
	end := r.offset + int(length)
	value := r.data[r.offset:end]
	r.offset = end
	return value, nil
}

func (r *checkpointPayloadReader) readString(maximum int) (string, error) {
	value, err := r.readBytes(maximum)
	if err != nil {
		return "", err
	}
	return string(value), nil
}

func (r *checkpointPayloadReader) readStrings(maxCount, maxBytes int) ([]string, error) {
	count, err := r.readCount(maxCount)
	if err != nil {
		return nil, err
	}
	values := make([]string, count)
	for index := range values {
		values[index], err = r.readString(maxBytes)
		if err != nil {
			return nil, err
		}
	}
	return values, nil
}

func (r *checkpointPayloadReader) readDigest() (string, error) {
	if len(r.data)-r.offset < sha256.Size {
		return "", errCheckpointPayloadInvalid
	}
	value := hex.EncodeToString(r.data[r.offset : r.offset+sha256.Size])
	r.offset += sha256.Size
	return value, nil
}

func (r *checkpointPayloadReader) readOptionalDigest() (string, error) {
	present, err := r.readByte()
	if err != nil {
		return "", err
	}
	switch present {
	case 0:
		return "", nil
	case 1:
		return r.readDigest()
	default:
		return "", errCheckpointPayloadInvalid
	}
}

func (r *checkpointPayloadReader) readUint16() (uint16, error) {
	value, err := r.readUvarint()
	if err != nil {
		return 0, err
	}
	if value > 1<<16-1 {
		return 0, errCheckpointPayloadInvalid
	}
	return uint16(value), nil
}

func checkpointPayloadFailure(err error) error {
	if errors.Is(err, errCheckpointPayloadTooLarge) {
		return &Failure{kind: FailureTooLarge}
	}
	return &Failure{kind: FailureInvalid}
}

func decodeCheckpointPayload(data []byte, limits Limits) (*State, error) {
	reader := checkpointPayloadReader{data: data, limits: limits}
	version, err := reader.readByte()
	if err != nil || version < 1 || version > checkpointPayloadVersion {
		return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
	}
	identityValues := make([]string, 10)
	for index := range identityValues {
		identityValues[index], err = reader.readString(limits.MaxStringBytes)
		if err != nil {
			return nil, checkpointPayloadFailure(err)
		}
	}
	revision, err := reader.readUvarint()
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	issuedAt, err := reader.readVarint()
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	expiresAt, err := reader.readVarint()
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	absoluteExpiresAt, err := reader.readVarint()
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	state := NewWithIdentity(Identity{
		FormID: identityValues[0], RouteFamily: identityValues[1], Panel: identityValues[2], Tenant: identityValues[3],
		UserID: identityValues[4], SessionID: identityValues[5], Operation: identityValues[6], RecordID: identityValues[7],
		FEID: identityValues[8], DraftID: identityValues[9],
	})
	state.metadata = CheckpointMetadata{Revision: revision, IssuedAt: issuedAt, ExpiresAt: expiresAt, AbsoluteExpiresAt: absoluteExpiresAt}

	fieldCount, err := reader.readCount(limits.MaxFields)
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	seenFields := make(map[string]struct{}, fieldCount)
	for range fieldCount {
		path, readErr := reader.readString(limits.MaxStringBytes)
		if readErr != nil {
			return nil, checkpointPayloadFailure(readErr)
		}
		if _, exists := seenFields[path]; exists {
			return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
		}
		seenFields[path] = struct{}{}
		kindByte, readErr := reader.readByte()
		if readErr != nil {
			return nil, checkpointPayloadFailure(readErr)
		}
		var value Value
		switch ValueKind(kindByte) {
		case KindPresent:
			values, readErr := reader.readStrings(limits.MaxValuesPerField, limits.MaxPlaintextBytes)
			if readErr != nil {
				return nil, checkpointPayloadFailure(readErr)
			}
			value = PresentValues(values)
		case KindNull:
			value = Null()
		case KindInvalid:
			raw, readErr := reader.readStrings(limits.MaxValuesPerField, limits.MaxPlaintextBytes)
			if readErr != nil {
				return nil, checkpointPayloadFailure(readErr)
			}
			message, readErr := reader.readString(limits.MaxStringBytes)
			if readErr != nil {
				return nil, checkpointPayloadFailure(readErr)
			}
			value = InvalidMessage(raw, message)
		default:
			return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
		}
		if err := state.Set(path, value); err != nil {
			return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
		}
	}

	collectionCount, err := reader.readCount(limits.MaxCollections)
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	seenCollections := make(map[string]struct{}, collectionCount)
	for range collectionCount {
		path, readErr := reader.readString(limits.MaxStringBytes)
		if readErr != nil {
			return nil, checkpointPayloadFailure(readErr)
		}
		if _, exists := seenCollections[path]; exists {
			return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
		}
		seenCollections[path] = struct{}{}
		itemIDs, readErr := reader.readStrings(limits.MaxCollectionItems, 256)
		if readErr != nil {
			return nil, checkpointPayloadFailure(readErr)
		}
		if err := state.SetCollection(path, itemIDs); err != nil {
			return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
		}
	}
	if version >= 2 {
		if err := readCheckpointOrigins(&reader, state, limits); err != nil {
			return nil, checkpointPayloadFailure(err)
		}
	}

	touched, err := reader.readStrings(limits.MaxFields, limits.MaxStringBytes)
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	seenTouched := make(map[string]struct{}, len(touched))
	for _, path := range touched {
		if _, exists := seenTouched[path]; exists {
			return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
		}
		seenTouched[path] = struct{}{}
		if err := state.Touch(path); err != nil {
			return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
		}
	}

	rootDigest, err := reader.readOptionalDigest()
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	baselineFieldCount, err := reader.readCount(limits.MaxFields)
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	baseline := Baseline{
		fieldDigests:    make(map[string]string, baselineFieldCount),
		rootDigest:      rootDigest,
		collectionOrder: make(map[string][]string),
	}
	for range baselineFieldCount {
		path, readErr := reader.readString(limits.MaxStringBytes)
		if readErr != nil {
			return nil, checkpointPayloadFailure(readErr)
		}
		if _, exists := baseline.fieldDigests[path]; exists {
			return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
		}
		digest, readErr := reader.readDigest()
		if readErr != nil {
			return nil, checkpointPayloadFailure(readErr)
		}
		baseline.fieldDigests[path] = digest
	}
	baseline.order, err = reader.readStrings(limits.MaxCommandOrder, limits.MaxStringBytes)
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	if err := validateUniqueStrings(baseline.order); err != nil {
		return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
	}
	baselineCollectionCount, err := reader.readCount(limits.MaxCollections)
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	for range baselineCollectionCount {
		path, readErr := reader.readString(limits.MaxStringBytes)
		if readErr != nil {
			return nil, checkpointPayloadFailure(readErr)
		}
		if _, exists := baseline.collectionOrder[path]; exists {
			return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
		}
		itemIDs, readErr := reader.readStrings(limits.MaxCollectionItems, 256)
		if readErr != nil {
			return nil, checkpointPayloadFailure(readErr)
		}
		if err := validateUniqueItemIDs(itemIDs); err != nil {
			return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
		}
		baseline.collectionOrder[path] = itemIDs
	}
	state.baseline = baseline

	schemaVersion, err := reader.readUint16()
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	applicationSchemaVersion, err := reader.readUint16()
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	contractFieldCount, err := reader.readCount(limits.MaxContractFields)
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	contract := SubmissionContract{
		SchemaVersion:            schemaVersion,
		ApplicationSchemaVersion: applicationSchemaVersion,
		Fields:                   make([]FieldContract, contractFieldCount),
	}
	for index := range contract.Fields {
		field := &contract.Fields[index]
		field.Path, err = reader.readString(limits.MaxStringBytes)
		if err != nil {
			return nil, checkpointPayloadFailure(err)
		}
		field.ControlName, err = reader.readString(limits.MaxStringBytes)
		if err != nil {
			return nil, checkpointPayloadFailure(err)
		}
		field.Omission, err = reader.readString(limits.MaxStringBytes)
		if err != nil {
			return nil, checkpointPayloadFailure(err)
		}
		field.Codec, err = reader.readString(limits.MaxStringBytes)
		if err != nil {
			return nil, checkpointPayloadFailure(err)
		}
		field.CodecVersion, err = reader.readString(limits.MaxStringBytes)
		if err != nil {
			return nil, checkpointPayloadFailure(err)
		}
		field.BrowserFingerprint, err = reader.readDigest()
		if err != nil {
			return nil, checkpointPayloadFailure(err)
		}
		field.AcceptedBrowserFingerprint, err = reader.readDigest()
		if err != nil {
			return nil, checkpointPayloadFailure(err)
		}
		parameterCount, readErr := reader.readCount(limits.MaxContractParameters)
		if readErr != nil {
			return nil, checkpointPayloadFailure(readErr)
		}
		field.Parameters = make(map[string]string, parameterCount)
		for range parameterCount {
			key, readErr := reader.readString(limits.MaxStringBytes)
			if readErr != nil {
				return nil, checkpointPayloadFailure(readErr)
			}
			if _, exists := field.Parameters[key]; exists {
				return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
			}
			value, readErr := reader.readString(limits.MaxStringBytes)
			if readErr != nil {
				return nil, checkpointPayloadFailure(readErr)
			}
			field.Parameters[key] = value
		}
	}
	if err := validateContract(contract, limits); err != nil {
		return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
	}
	state.contract = contract

	observedAt, err := reader.readVarint()
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	instanceID, err := reader.readString(limits.MaxStringBytes)
	if err != nil {
		return nil, checkpointPayloadFailure(err)
	}
	state.advisory = Advisory{ObservedAt: observedAt, InstanceID: instanceID}
	if reader.offset != len(reader.data) {
		return nil, checkpointPayloadFailure(errCheckpointPayloadInvalid)
	}
	if err := state.validate(limits); err != nil {
		return nil, err
	}
	return state, nil
}

func validateUniqueStrings(values []string) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, exists := seen[value]; exists {
			return errCheckpointPayloadInvalid
		}
		seen[value] = struct{}{}
	}
	return nil
}

func validateUniqueItemIDs(values []string) error {
	for _, value := range values {
		if err := validateItemID(value); err != nil {
			return errCheckpointPayloadInvalid
		}
	}
	return validateUniqueStrings(values)
}
