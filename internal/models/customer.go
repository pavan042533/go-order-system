package models

import (
	"time"
)

type Customer struct {
	ID        uint `gorm:"primaryKey" json:"id"`
	Name      string
	Email     string `gorm:"unique"`
	CreatedAt time.Time
	UpdatedAt time.Time
}