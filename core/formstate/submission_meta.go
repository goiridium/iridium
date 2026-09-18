package formstate

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

// SubmissionMetaProtocolVersion is the version of the small, optional
// browser-intent envelope. Ordinary controls are never carried here.
const SubmissionMetaProtocolVersion uint16 = 1

type StructuralCommandType string

const (
	StructuralCommandAdd       StructuralCommandType = "add"
	StructuralCommandRemove    StructuralCommandType = "remove"
	StructuralCommandDuplicate StructuralCommandType = "duplicate"
	StructuralCommandReorder   StructuralCommandType = "reorder"
)

// StructuralCommand carries an ordered repeater intent. Item identity and
// capability are authenticated and checked again by the form layer.
type StructuralCommand struct {
	Type      StructuralCommandType
	Path      string
	ItemID    string
	NewItemID string
	From      int
	To        int
	Order     []string
}

// SubmissionMeta is deliberately not a value transport. The complete form
// submission remains in ordinary url.Values; this envelope carries only
// touched-field hints and server-owned structural intent.
type SubmissionMeta struct {
	Version  uint16
	Touched  []string
	Commands []StructuralCommand
}

type wireSubmissionMeta struct {
	Version  uint16                  `json:"version"`
	Touched  []string                `json:"touched"`
	Commands []wireStructuralCommand `json:"commands"`
}

type wireStructuralCommand struct {
	Type      string   `json:"type"`
	Path      string   `json:"path"`
	ItemID    string   `json:"item_id,omitempty"`
	NewItemID string   `json:"new_item_id,omitempty"`
	From      int      `json:"from,omitempty"`
	To        int      `json:"to,omitempty"`
	Order     []string `json:"order,omitempty"`
}

func (m SubmissionMeta) Validate(limits Limits) error {
	limits = limits.withDefaults()
	if m.Version != SubmissionMetaProtocolVersion {
		return errors.New("submission metadata protocol version is unsupported")
	}
	if len(m.Touched) > limits.MaxSubmissionMetaTouched || len(m.Commands) > limits.MaxSubmissionMetaCommands {
		return errors.New("submission metadata is too large")
	}
	seenTouched := make(map[string]struct{}, len(m.Touched))
	for _, path := range m.Touched {
		if err := validateString(path, limits.MaxStringBytes); err != nil {
			return err
		}
		if err := validatePath(path, limits.MaxPathSegments); err != nil {
			return err
		}
		if _, exists := seenTouched[path]; exists {
			return errors.New("submission metadata contains duplicate touched paths")
		}
		seenTouched[path] = struct{}{}
	}
	for _, command := range m.Commands {
		switch command.Type {
		case StructuralCommandAdd, StructuralCommandRemove, StructuralCommandDuplicate, StructuralCommandReorder:
		default:
			return errors.New("structural command is unsupported")
		}
		if err := validateString(command.Path, limits.MaxStringBytes); err != nil {
			return err
		}
		if err := validatePath(command.Path, limits.MaxPathSegments); err != nil {
			return err
		}
		for _, value := range []string{command.ItemID, command.NewItemID} {
			if err := validateString(value, minPositive(limits.MaxStringBytes, maxItemIDBytes)); err != nil {
				return err
			}
		}
		switch command.Type {
		case StructuralCommandAdd:
			if command.ItemID != "" || command.NewItemID != "" || len(command.Order) != 0 || command.From != 0 || command.To != 0 {
				return errors.New("add command contains unsupported fields")
			}
		case StructuralCommandRemove, StructuralCommandDuplicate:
			if command.ItemID == "" || command.NewItemID != "" || len(command.Order) != 0 || command.From != 0 || command.To != 0 {
				return errors.New("item command is invalid")
			}
		case StructuralCommandReorder:
			if command.ItemID != "" || command.NewItemID != "" || command.From != 0 || command.To != 0 || len(command.Order) == 0 || len(command.Order) > limits.MaxCommandOrder {
				return errors.New("reorder command is invalid")
			}
			seenItems := make(map[string]struct{}, len(command.Order))
			for _, itemID := range command.Order {
				if err := validateString(itemID, minPositive(limits.MaxStringBytes, maxItemIDBytes)); err != nil {
					return err
				}
				if strings.TrimSpace(itemID) == "" {
					return errors.New("reorder command contains an empty item ID")
				}
				if _, exists := seenItems[itemID]; exists {
					return errors.New("reorder command contains duplicate item IDs")
				}
				seenItems[itemID] = struct{}{}
			}
		}
	}
	return nil
}

func (m SubmissionMeta) MarshalJSON() ([]byte, error) {
	wire := wireSubmissionMeta{
		Version:  m.Version,
		Touched:  append([]string(nil), m.Touched...),
		Commands: make([]wireStructuralCommand, len(m.Commands)),
	}
	for index, command := range m.Commands {
		wire.Commands[index] = wireStructuralCommand{
			Type: string(command.Type), Path: command.Path, ItemID: command.ItemID,
			NewItemID: command.NewItemID, From: command.From, To: command.To,
			Order: append([]string(nil), command.Order...),
		}
	}
	return json.Marshal(wire)
}

func EncodeSubmissionMeta(meta SubmissionMeta, limits Limits) ([]byte, error) {
	limits = limits.withDefaults()
	if err := meta.Validate(limits); err != nil {
		return nil, err
	}
	encoded, err := meta.MarshalJSON()
	if err != nil {
		return nil, err
	}
	if len(encoded) > limits.MaxSubmissionMetaBytes {
		return nil, errors.New("submission metadata is too large")
	}
	return encoded, nil
}

func ParseSubmissionMeta(data []byte, limits Limits) (SubmissionMeta, error) {
	limits = limits.withDefaults()
	if len(data) == 0 || len(data) > limits.MaxSubmissionMetaBytes {
		return SubmissionMeta{}, errors.New("submission metadata is too large or empty")
	}
	if err := rejectDuplicateJSONMembers(data); err != nil {
		return SubmissionMeta{}, errors.New("submission metadata is malformed")
	}
	var wire wireSubmissionMeta
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&wire); err != nil {
		return SubmissionMeta{}, errors.New("submission metadata is malformed")
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return SubmissionMeta{}, errors.New("submission metadata is malformed")
	}
	meta := SubmissionMeta{
		Version:  wire.Version,
		Touched:  append([]string(nil), wire.Touched...),
		Commands: make([]StructuralCommand, len(wire.Commands)),
	}
	for index, command := range wire.Commands {
		meta.Commands[index] = StructuralCommand{
			Type: StructuralCommandType(command.Type), Path: command.Path,
			ItemID: command.ItemID, NewItemID: command.NewItemID,
			From: command.From, To: command.To, Order: append([]string(nil), command.Order...),
		}
	}
	if err := meta.Validate(limits); err != nil {
		return SubmissionMeta{}, err
	}
	return meta, nil
}

func (m SubmissionMeta) IsEmpty() bool {
	return len(m.Touched) == 0 && len(m.Commands) == 0
}

func (t StructuralCommandType) String() string {
	return strings.TrimSpace(string(t))
}
