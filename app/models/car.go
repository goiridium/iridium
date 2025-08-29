package models

import "gorm.io/gorm"

type Car struct {
	gorm.Model
	Make string
	Junk []string
}
