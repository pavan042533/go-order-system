package models

import (
	"time"
	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusSuccess PaymentStatus = "SUCCESS"
	PaymentStatusFailed  PaymentStatus = "FAILED"
)

type Payment struct {
	ID                   uint          `gorm:"primaryKey" json:"id"`
	OrderID              uuid.UUID     `gorm:"type:uuid" json:"order_id"`
	TransactionReference string        `gorm:"uniqueIndex" json:"transaction_reference"` 
	Status               PaymentStatus `json:"status"`
	Amount               float64       `json:"amount"`
	CreatedAt            time.Time     `json:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at"`
}
