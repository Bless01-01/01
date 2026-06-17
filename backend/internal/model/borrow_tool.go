package model

import "time"

// BorrowTool 辅助工具借用表
type BorrowTool struct {
	BaseModel
	TripID    uint       `gorm:"not null" json:"trip_id"`
	UserID    uint       `gorm:"not null" json:"user_id"`
	ToolType  string     `gorm:"type:varchar(20)" json:"tool_type"` // wheelchair / crutch / glasses
	Status    int8       `gorm:"type:smallint;default:0" json:"status"` // 0待领取 1已领取 2已归还
	BorrowAt  *time.Time `json:"borrow_at"`
	ReturnAt  *time.Time `json:"return_at"`
}

func (BorrowTool) TableName() string {
	return "borrow_tools"
}
