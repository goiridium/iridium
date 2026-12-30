package form

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/formstate"
)

// ownedPaths is a tree of the model paths a form writes, named the way the
// form decoder names them. A node marked whole is written as a unit: a leaf
// value, a slice or array, or a map.
type ownedPaths struct {
	whole    bool
	children map[string]*ownedPaths
}

func newOwnedPaths() *ownedPaths {
	return &ownedPaths{children: map[string]*ownedPaths{}}
}

func (o *ownedPaths) child(name string) *ownedPaths {
	next, ok := o.children[name]
	if !ok {
		next = newOwnedPaths()
		o.children[name] = next
	}
	return next
}

// add records a data path such as "Name", "Address.Street", "Tags[0]",
// "Items[2].Text" or "Meta[key]". Anything indexed is owned from its base
// name down, since the decoder rebuilds slices and maps from their keys.
func (o *ownedPaths) add(path string) {
	node := o
	for path != "" {
		cut := strings.IndexAny(path, ".[")
		if cut == -1 {
			node.child(path).whole = true
			return
		}
		if path[cut] == '[' {
			if cut > 0 {
				node.child(path[:cut]).whole = true
			}
			return
		}
		if cut == 0 {
			return
		}
		node = node.child(path[:cut])
		path = path[cut+1:]
	}
}

// covers reports whether key lies inside a path the form owns.
func (o *ownedPaths) covers(key string) bool {
	node := o
	for key != "" {
		cut := strings.IndexAny(key, ".[")
		name := key
		if cut != -1 {
			name = key[:cut]
		}
		next, ok := node.children[name]
		if !ok {
			return false
		}
		if next.whole {
			return true
		}
		if cut == -1 || key[cut] == '[' {
			return false
		}
		node = next
		key = key[cut+1:]
	}
	return false
}

// overlayOwnedFields returns a copy of record whose owned fields are taken
// from decoded. Every other field keeps the record's value as it is, rather
// than a copy rebuilt from form values: that rebuild turns a nil *time.Time
// into a zero time, drops fields tagged `form:"-"` and values kept in
// unexported fields (such as decimals), and truncates timestamps.
//
// record and decoded are pointers to the same model type, as is the result.
func overlayOwnedFields(record, decoded any, owned *ownedPaths) any {
	stored := reflect.ValueOf(record).Elem()
	result := reflect.New(stored.Type())
	result.Elem().Set(stored)
	overlayStruct(result.Elem(), reflect.ValueOf(decoded).Elem(), owned)
	return result.Interface()
}

func overlayStruct(dst, src reflect.Value, owned *ownedPaths) {
	typ := dst.Type()
	for i := range typ.NumField() {
		field := typ.Field(i)
		if !field.IsExported() && !field.Anonymous {
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("form"), ",")
		if name == "-" {
			continue
		}
		if name == "" {
			name = field.Name
		}
		if field.Anonymous {
			// The decoder flattens embedded structs into their parent.
			overlayEmbedded(dst.Field(i), src.Field(i), owned)
			continue
		}
		node, ok := owned.children[name]
		if !ok {
			continue
		}
		overlayField(dst.Field(i), src.Field(i), node)
	}
}

func overlayEmbedded(dst, src reflect.Value, owned *ownedPaths) {
	switch dst.Kind() {
	case reflect.Struct:
		overlayStruct(dst, src, owned)
	case reflect.Pointer:
		if dst.Type().Elem().Kind() != reflect.Struct {
			return
		}
		if dst.IsNil() {
			if !src.IsNil() && dst.CanSet() {
				dst.Set(src)
			}
			return
		}
		if !dst.CanSet() {
			// An unexported embedded pointer cannot be replaced by a copy, and
			// writing through it would change the record itself.
			return
		}
		overlayPointer(dst, src, owned)
	}
}

func overlayField(dst, src reflect.Value, owned *ownedPaths) {
	if !dst.CanSet() {
		return
	}
	if owned.whole {
		dst.Set(src)
		return
	}
	switch {
	case dst.Kind() == reflect.Struct:
		overlayStruct(dst, src, owned)
	case dst.Kind() == reflect.Pointer && dst.Type().Elem().Kind() == reflect.Struct:
		if dst.IsNil() {
			dst.Set(src)
			return
		}
		overlayPointer(dst, src, owned)
	default:
		dst.Set(src)
	}
}

// restoreRecordRows gives each repeater row loaded from the record the stored
// row it came from, with only the row fields the repeater writes for it
// (ownedFor, relative to the row, which is at an index of the draft and at an
// origin in the record) taken from the draft. Rows added or duplicated in the
// draft, and rows whose record row is gone, keep only their draft values.
func restoreRecordRows(secret []byte, record, model any, collection formstate.Collection, originOf func(string) (formstate.RecordOrigin, bool), ownedFor func(index, origin int) *ownedPaths) {
	stored, ok := fieldutil.ModelCollection(record, collection.Path)
	if !ok {
		return
	}
	rows, ok := fieldutil.ModelCollection(model, collection.Path)
	if !ok {
		return
	}
	for index, itemID := range collection.ItemIDs {
		if index >= rows.Len() {
			break
		}
		recordOrigin, ok := originOf(itemID)
		if !ok {
			continue
		}
		if origin, found := recordRowFor(secret, stored, recordOrigin); found {
			restoreRow(rows.Index(index), stored.Index(origin), ownedFor(index, origin))
		}
	}
}

// recordRowFor finds the stored row an item was loaded from: the row at its
// recorded index, or, when the record's rows changed meanwhile, the row with
// the same key (fingerprinted with secret).
func recordRowFor(secret []byte, stored reflect.Value, origin formstate.RecordOrigin) (int, bool) {
	index, fingerprint := origin.Index, origin.KeyFingerprint
	if index < stored.Len() && rowKeyFingerprint(secret, stored.Index(index)) == fingerprint {
		return index, true
	}
	if fingerprint == "" {
		return 0, false
	}
	for candidate := range stored.Len() {
		if rowKeyFingerprint(secret, stored.Index(candidate)) == fingerprint {
			return candidate, true
		}
	}
	return 0, false
}

// restoreRow replaces the draft row dst with a copy of the stored row src
// whose owned fields come from dst. The stored row keeps its key.
func restoreRow(dst, src reflect.Value, owned *ownedPaths) {
	switch dst.Kind() {
	case reflect.Struct:
		row := reflect.New(dst.Type()).Elem()
		row.Set(src)
		overlayStruct(row, dst, withoutRowKey(src, dst, owned))
		dst.Set(row)
	case reflect.Pointer:
		if dst.Type().Elem().Kind() != reflect.Struct || src.IsNil() {
			return
		}
		row := reflect.New(dst.Type().Elem())
		row.Elem().Set(src.Elem())
		from := reflect.New(dst.Type().Elem()).Elem()
		if !dst.IsNil() {
			from = dst.Elem()
		}
		overlayStruct(row.Elem(), from, withoutRowKey(src.Elem(), from, owned))
		dst.Set(row)
	}
}

// withoutRowKey returns owned without the row fields the stored row's key
// comes from, so a row loaded from the record keeps its key whatever the
// draft holds: a changed key would save the row over another one.
func withoutRowKey(stored, draft reflect.Value, owned *ownedPaths) *ownedPaths {
	key := recordRowKey(rowCopy(stored))
	if key == "" || owned == nil || owned.whole || len(owned.children) == 0 {
		return owned
	}
	kept := &ownedPaths{children: make(map[string]*ownedPaths, len(owned.children))}
	for name, node := range owned.children {
		if changesRowKey(stored, reflect.Zero(stored.Type()), name, key) || changesRowKey(stored, draft, name, key) {
			continue
		}
		kept.children[name] = node
	}
	return kept
}

// isRowKeyField reports whether the key of the stored row, or record, comes
// from its field name (as the form decoder names it): clearing that field
// changes the key.
func isRowKeyField(stored reflect.Value, name string) bool {
	key := recordRowKey(rowCopy(stored))
	return key != "" && changesRowKey(stored, reflect.Zero(stored.Type()), name, key)
}

// changesRowKey reports whether the stored row's key would differ from key
// with its field name taken from src.
func changesRowKey(stored, src reflect.Value, name, key string) bool {
	trial := rowCopy(stored)
	overlayStruct(trial, src, &ownedPaths{children: map[string]*ownedPaths{name: {whole: true}}})
	return recordRowKey(trial) != key
}

// rowCopy returns an addressable copy of a struct row, so a GetID method on
// its pointer answers for it.
func rowCopy(row reflect.Value) reflect.Value {
	copied := reflect.New(row.Type()).Elem()
	copied.Set(row)
	return copied
}

// rowKeySecret is the secret repeater row keys are fingerprinted with,
// derived from cfg's encryption key; nil without one.
func rowKeySecret(cfg *config.IridiumConfig) []byte {
	if cfg == nil || cfg.AppEncryptionKey == "" {
		return nil
	}
	secret := sha256.Sum256([]byte("iridium repeater row key v1\x00" + cfg.AppEncryptionKey))
	return secret[:]
}

// rowKeySecret is the secret the form's app fingerprints row keys with.
func (flm *formLifecycle) rowKeySecret() []byte {
	return rowKeySecret(erasedConfig(flm.FormCtx))
}

// rowKeyFingerprint is the fingerprint of a repeater row's own key that its
// item ID keeps, or "" for a row without a key. Item IDs are visible in the
// page, so it is keyed with secret (rowKeySecret), derived from the app's
// encryption key: a small integer key cannot be recovered from it.
func rowKeyFingerprint(secret []byte, row reflect.Value) string {
	key := recordRowKey(row)
	if key == "" || secret == nil {
		return ""
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(key))
	return hex.EncodeToString(mac.Sum(nil)[:8])
}

// recordRowKey returns a repeater row's own key, its GetID() or the value of
// a field named ID or Id, or "" when it has none or it is zero.
func recordRowKey(row reflect.Value) string {
	for row.Kind() == reflect.Pointer || row.Kind() == reflect.Interface {
		if row.IsNil() {
			return ""
		}
		row = row.Elem()
	}
	if row.Kind() != reflect.Struct {
		return ""
	}
	if row.CanAddr() {
		if identified, ok := row.Addr().Interface().(interface{ GetID() string }); ok {
			return identified.GetID()
		}
	}
	if identified, ok := row.Interface().(interface{ GetID() string }); ok {
		return identified.GetID()
	}
	for _, name := range []string{"ID", "Id"} {
		field, ok := row.Type().FieldByName(name)
		if !ok || !field.IsExported() {
			continue
		}
		value, err := row.FieldByIndexErr(field.Index)
		if err != nil || value.IsZero() {
			return ""
		}
		return fmt.Sprint(value.Interface())
	}
	return ""
}

// overlayPointer points dst at a copy of the record's struct before writing
// into it, so the record itself is never changed.
func overlayPointer(dst, src reflect.Value, owned *ownedPaths) {
	copied := reflect.New(dst.Type().Elem())
	copied.Elem().Set(dst.Elem())
	dst.Set(copied)
	from := reflect.New(dst.Type().Elem()).Elem()
	if !src.IsNil() {
		from = src.Elem()
	}
	overlayStruct(copied.Elem(), from, owned)
}

// lockStoredKeys makes the fields that the key of the record, or of a stored
// repeater row, comes from read-only.
func (flm *formLifecycle) lockStoredKeys(result *field.FormResolutionResult) {
	if flm == nil || flm.State == nil || flm.FormCtx == nil || result == nil {
		return
	}
	flm.lockRecordKey(result)
	flm.lockStoredRowKeys(result)
}

// lockRecordKey makes the fields the record's key comes from read-only in a
// form that saves into the record it loaded. The save keeps the record's key
// (currentFormModel), so the page must not offer to change it, and a browser
// change to it is refused like one to any read-only field.
func (flm *formLifecycle) lockRecordKey(result *field.FormResolutionResult) {
	if *flm.FormCtx.TargetID == "" || *flm.FormCtx.CreatesRecord {
		return
	}
	record, err := flm.FormCtx.Record()
	if err != nil || record == nil {
		return
	}
	stored := reflect.ValueOf(record).Elem()
	if stored.Kind() != reflect.Struct {
		return
	}
	for path, concrete := range result.FieldsMap {
		lockable, ok := concrete.(interface{ SetReadOnly(bool) })
		if _, isLayout := concrete.(field.IFormLayout); isLayout || !ok {
			continue
		}
		name := path
		if cut := strings.IndexAny(path, ".["); cut >= 0 {
			name = path[:cut]
		}
		isKey, known := flm.recordKeyFields[name]
		if !known {
			isKey = isRowKeyField(stored, name)
			if flm.recordKeyFields == nil {
				flm.recordKeyFields = map[string]bool{}
			}
			flm.recordKeyFields[name] = isKey
		}
		if isKey {
			lockable.SetReadOnly(true)
		}
	}
}

// lockStoredRowKeys makes the fields a repeater row's key comes from
// read-only on rows loaded from the record: saving keeps a stored row's key
// (restoreRow), so the page must not offer to change it, and a browser change
// to it is refused like one to any read-only field. Rows added in the draft
// keep their key fields editable.
func (flm *formLifecycle) lockStoredRowKeys(result *field.FormResolutionResult) {
	var record any
	for _, collection := range flm.State.Collections() {
		prefix := collection.Path + "["
		for path, concrete := range result.FieldsMap {
			rest, found := strings.CutPrefix(path, prefix)
			if !found {
				continue
			}
			indexText, relative, found := strings.Cut(rest, "].")
			if !found {
				continue
			}
			index, err := strconv.Atoi(indexText)
			if err != nil || index < 0 || index >= len(collection.ItemIDs) {
				continue
			}
			itemID := collection.ItemIDs[index]
			recordOrigin, fromRecord := flm.State.ItemOrigin(itemID)
			if !fromRecord {
				continue
			}
			lockable, ok := concrete.(interface{ SetReadOnly(bool) })
			if !ok {
				continue
			}
			if record == nil {
				loaded, err := flm.FormCtx.Record()
				if err != nil || loaded == nil {
					return
				}
				record = loaded
			}
			stored, ok := fieldutil.ModelCollection(record, collection.Path)
			if !ok {
				break
			}
			origin, found := recordRowFor(flm.rowKeySecret(), stored, recordOrigin)
			if !found {
				continue
			}
			row := stored.Index(origin)
			for (row.Kind() == reflect.Pointer || row.Kind() == reflect.Interface) && !row.IsNil() {
				row = row.Elem()
			}
			name := relative
			if cut := strings.IndexAny(relative, ".["); cut >= 0 {
				name = relative[:cut]
			}
			if row.Kind() == reflect.Struct && isRowKeyField(row, name) {
				lockable.SetReadOnly(true)
			}
		}
	}
}
