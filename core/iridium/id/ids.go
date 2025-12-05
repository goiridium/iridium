package id

import (
	"math/rand"
	"strconv"

	"github.com/google/uuid"
)

const idPrefix = "iridium-"

// GetRandCmpId Generates unique identifier required in particular scenarios for Iridium's components.
//
//	For example, it allows for sse events to target specific components with update requests, or to enable alpine's persist
//	plugin, we need some way to identify different form components.
//	This is rudimentary, but it gets the job done 🤷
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
