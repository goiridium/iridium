package models

import "gorm.io/gorm"

type Job struct {
	gorm.Model
	Name           string
	Role           string
	YearsOfService int
}

func (j Job) GetId() uint {
	return j.ID
}
