package models

import (
	"time"
	"github.com/google/uuid"
)

type OrderStatus string

const (
	StatusPendingPayment   OrderStatus = "PENDING_PAYMENT"
	StatusFailed           OrderStatus = "FAILED"
	StatusReadyForDispatch OrderStatus = "READY_FOR_DISPATCH"
)

type Order struct {
	ID                uuid.UUID   `gorm:"type:uuid;primary_key;" json:"id"`
	CustomerID        uint        `json:"customer_id"`
	Customer          Customer    `json:"customer"`
	Items             []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
	Payments          []Payment   `gorm:"foreignKey:OrderID" json:"payments"`
	TotalPrice        float64     ` json:"total_price"`
	Status            OrderStatus `json:"status"`
	IdempotencyKey    string      `gorm:"uniqueIndex" json:"idempotency_key"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
}


type OrderItem struct {
	ID        uint `gorm:"primaryKey" json:"id"`
	OrderID   uuid.UUID `json:"-"`
	ProductID uint      `json:"product_id"`
	Product   Product   `json:"product"`
	Quantity  int       `json:"quantity"`
	UnitPrice  float64   `json:"unit_price"`
}
