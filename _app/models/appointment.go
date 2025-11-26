package models

import "time"
import "github.com/lib/pq"

type Appointment struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      uint           `gorm:"not null;index" json:"user_id"`
	User        User           `gorm:"foreignKey:UserID" json:"user"`
	Title       string         `gorm:"not null" json:"title"`
	Description string         `json:"description"`
	StartTime   time.Time      `gorm:"not null;index" json:"start_time"`
	EndTime     time.Time      `gorm:"not null" json:"end_time"`
	Status      string         `gorm:"default:'scheduled'" json:"status"` // scheduled, completed, cancelled
	MultiStatus pq.StringArray `gorm:"type:text[]"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

func (a Appointment) GetId() uint {
	return a.ID
}
