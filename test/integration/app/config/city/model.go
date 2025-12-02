package city

import (
	"time"

	"gorm.io/gorm"
)

type City struct {
	gorm.Model
	Name       string
	Founded    time.Time
	Population uint
}

func (c City) GetId() uint {
	return c.ID
}
