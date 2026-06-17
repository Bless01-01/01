package model

import "time"

// Settlement 结算表
type Settlement struct {
	BaseModel
	ButlerID    uint       `gorm:"not null" json:"butler_id"`
	Month       string     `gorm:"type:varchar(7);not null" json:"month"` // 2026-06
	OrderCount  int        `json:"order_count"`
	TotalAmount float64    `gorm:"type:decimal(12,2)" json:"total_amount"`
	Status      int8       `gorm:"type:smallint;default:0" json:"status"` // 0未结算 1已结算 2已到账
	PaidAt      *time.Time `json:"paid_at"`
}

func (Settlement) TableName() string {
	return "settlements"
}
