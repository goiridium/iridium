package id

import (
	"math/rand"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

const idPrefix = "iridium-"

// shortTailLen is how many characters of randomness PrefixedCmpId appends after
// the caller's prefix. Short enough to stay readable in the DOM, long enough to
// make collisions between sibling components vanishingly unlikely.
const shortTailLen = 8

// GetRandCmpId Generates unique identifier required in particular scenarios for Iridium's components.
//
//	For example, it allows for sse events to target specific components with update requests, or to enable alpine's persist
//	plugin, we need some way to identify different form components.
//	This is rudimentary, but it gets the job done
func GetRandCmpId() string {
	uid, err := uuid.NewUUID()
	var uuidStr string
	if err != nil {
		// We don't care about proper randomness here. It's just for iding elements.
		// Don't use this for security, obviously.
		uuidStr = strconv.FormatUint(rand.Uint64(), 10)
	} else {
		uuidStr = uid.String()
	}
	return idPrefix + uuidStr[0:min(len(uuidStr), 24)]
}

// shortRandTail returns a short, lowercase, alphanumeric random string used to
// disambiguate component ids that intentionally share a common prefix. Like
// GetRandCmpId it is NOT cryptographically secure — it only needs to be unique
// enough to keep sibling DOM ids from colliding.
func shortRandTail() string {
	uid, err := uuid.NewRandom()
	if err != nil {
		// Fall back to a math/rand value; randomness quality is irrelevant here.
		return strconv.FormatUint(rand.Uint64(), 16)
	}
	s := strings.ReplaceAll(uid.String(), "-", "")
	return s[0:min(len(s), shortTailLen)]
}

// PrefixedCmpId builds a component id from a caller-supplied prefix plus a short
// random tail, e.g. PrefixedCmpId("events") -> "events-1a2b3c4d". Many
// components can share the same prefix yet remain individually addressable in
// the DOM, while a single SSE UpdateByFeIDPrefix("events") refreshes them all at
// once — without sibling components tripping over each other's ids (e.g. when
// the same table is rendered many times under the layout manager). An empty
// prefix falls back to a fully random GetRandCmpId.
func PrefixedCmpId(prefix string) string {
	if prefix == "" {
		return GetRandCmpId()
	}
	return prefix + "-" + shortRandTail()
}

type IFEIdable interface {
	GetFEId() string
}

// FEIdable see GetRandCmpId
type FEIdable struct {
	FeId string
}

func NewFEIdable() *FEIdable {
	return &FEIdable{
		FeId: GetRandCmpId(),
	}
}

func (f *FEIdable) GetFEId() string {
	return f.FeId
}
