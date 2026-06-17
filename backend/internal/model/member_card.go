package model

import "time"

// MemberCard 会员卡表
type MemberCard struct {
	BaseModel
	CardType    string     `gorm:"type:varchar(20);default:'joy'" json:"card_type"` // 乐享卡
	UserID      uint       `gorm:"not null" json:"user_id"`
	Price       float64    `gorm:"type:decimal(10,2);default:8000.00" json:"price"`
	TotalTrips  int        `gorm:"default:3" json:"total_trips"`
	UsedTrips   int        `gorm:"default:0" json:"used_trips"`
	Status      int8       `gorm:"type:smallint;default:0" json:"status"` // 0未激活 1激活 2已过期 3已退款
	ActivatedAt *time.Time `json:"activated_at"`
	ExpiredAt   *time.Time `json:"expired_at"`
}

func (MemberCard) TableName() string {
	return "member_cards"
}
