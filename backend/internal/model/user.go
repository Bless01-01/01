package model

import (
	"time"
)

// User 用户表
type User struct {
	BaseModel
	Phone          string `gorm:"type:varchar(11);not null;uniqueIndex" json:"phone"`
	Name           string `gorm:"type:varchar(50)" json:"name"`
	AvatarURL      string `gorm:"type:varchar(255)" json:"avatar_url"`
	Gender         int8   `gorm:"type:smallint;default:0" json:"gender"` // 0未知 1男 2女
	Birthday       *time.Time `gorm:"type:date" json:"birthday"`
	EmergencyContact JSONB `gorm:"type:jsonb" json:"emergency_contact"` // {name, phone, relation}
	MemberCardID   *uint  `json:"member_card_id"`
	RegisterSource string `gorm:"type:varchar(20);default:'miniapp'" json:"register_source"`
}

func (User) TableName() string {
	return "users"
}
