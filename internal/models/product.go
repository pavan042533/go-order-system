package models

import (
	"time"
)

type Product struct {
	ID        uint   ` gorm:"primaryKey" json:"id"`
	Name      string  `json:"name"`
	Price float64     `json:"price"`
	Stock     int     `json:"stock"`
	Reserved  int     `json:"reserved"`
	CreatedAt time.Time
	UpdatedAt time.Time 
}
