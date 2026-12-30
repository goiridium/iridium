package formstate

import (
	"errors"
	"slices"
)

// Limits are explicit protocol bounds. They protect both token parsing and
// the form lifecycle from unexpectedly large authenticated input.
type Limits struct {
	MaxEncodedTokenBytes int
	// MaxPlaintextBytes is the most bytes a form's draft may take, 768 KB by
	// default: the values of all its fields together. A form over it is refused.
	MaxPlaintextBytes int
	MaxFields         int
	MaxValuesPerField int
	// MaxStringBytes is the most bytes a browser may send of one value, 64 KB by
	// default. It counts bytes, not characters: an accented letter takes two, a
	// Chinese character three. A longer value is refused on its field (TooLong),
	// unless it is the text the field already had: a record's stored text, and
	// one that a callback sets, may be longer.
	MaxStringBytes  int
	MaxPathSegments int

	MaxSubmissionMetaBytes    int
	MaxSubmissionMetaTouched  int
	MaxSubmissionMetaCommands int
	MaxCommandOrder           int
	MaxContractFields         int
	MaxContractParameters     int
	MaxCollections            int
	MaxCollectionItems        int
}

func DefaultLimits() Limits {
	return Limits{
		MaxEncodedTokenBytes:      1 << 20,
		MaxPlaintextBytes:         768 << 10,
		MaxFields:                 2000,
		MaxValuesPerField:         1000,
		MaxStringBytes:            64 << 10,
		MaxPathSegments:           64,
		MaxSubmissionMetaBytes:    64 << 10,
		MaxSubmissionMetaTouched:  2000,
		MaxSubmissionMetaCommands: 1000,
		MaxCommandOrder:           2000,
		MaxContractFields:         2000,
		MaxContractParameters:     32,
		MaxCollections:            256,
		MaxCollectionItems:        2000,
	}
}

// StringBytes is the most bytes a browser may send of one value:
// MaxStringBytes, or its default when it isn't set.
func (l Limits) StringBytes() int {
	return l.withDefaults().MaxStringBytes
}

// TooLong reports whether one of values is longer than StringBytes.
func (l Limits) TooLong(values []string) bool {
	limit := l.StringBytes()
	return slices.ContainsFunc(values, func(value string) bool { return len(value) > limit })
}

func (l Limits) withDefaults() Limits {
	d := DefaultLimits()
	if l.MaxEncodedTokenBytes <= 0 {
		l.MaxEncodedTokenBytes = d.MaxEncodedTokenBytes
	}
	if l.MaxPlaintextBytes <= 0 {
		l.MaxPlaintextBytes = d.MaxPlaintextBytes
	}
	if l.MaxFields <= 0 {
		l.MaxFields = d.MaxFields
	}
	if l.MaxValuesPerField <= 0 {
		l.MaxValuesPerField = d.MaxValuesPerField
	}
	if l.MaxStringBytes <= 0 {
		l.MaxStringBytes = d.MaxStringBytes
	}
	if l.MaxPathSegments <= 0 {
		l.MaxPathSegments = d.MaxPathSegments
	}
	if l.MaxSubmissionMetaBytes <= 0 {
		l.MaxSubmissionMetaBytes = d.MaxSubmissionMetaBytes
	}
	if l.MaxSubmissionMetaTouched <= 0 {
		l.MaxSubmissionMetaTouched = d.MaxSubmissionMetaTouched
	}
	if l.MaxSubmissionMetaCommands <= 0 {
		l.MaxSubmissionMetaCommands = d.MaxSubmissionMetaCommands
	}
	if l.MaxCommandOrder <= 0 {
		l.MaxCommandOrder = d.MaxCommandOrder
	}
	if l.MaxContractFields <= 0 {
		l.MaxContractFields = d.MaxContractFields
	}
	if l.MaxContractParameters <= 0 {
		l.MaxContractParameters = d.MaxContractParameters
	}
	if l.MaxCollections <= 0 {
		l.MaxCollections = d.MaxCollections
	}
	if l.MaxCollectionItems <= 0 {
		l.MaxCollectionItems = d.MaxCollectionItems
	}
	return l
}

func (l Limits) validate() error {
	if l.MaxEncodedTokenBytes < 128 || l.MaxPlaintextBytes < 128 {
		return errors.New("form-state limits are too small")
	}
	if l.MaxPlaintextBytes >= l.MaxEncodedTokenBytes {
		return errors.New("encoded token limit must exceed plaintext limit")
	}
	if l.MaxFields <= 0 || l.MaxValuesPerField <= 0 || l.MaxStringBytes <= 0 || l.MaxPathSegments <= 0 {
		return errors.New("form-state limits must be positive")
	}
	if l.MaxSubmissionMetaBytes <= 0 || l.MaxSubmissionMetaTouched <= 0 || l.MaxSubmissionMetaCommands <= 0 || l.MaxCollections <= 0 || l.MaxCollectionItems <= 0 {
		return errors.New("submission metadata limits must be positive")
	}
	return nil
}
