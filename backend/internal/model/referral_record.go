package model

// ReferralRecord 分销推荐记录表
type ReferralRecord struct {
	BaseModel
	ReferrerID   uint    `gorm:"not null" json:"referrer_id"`
	RefereeID    uint    `gorm:"not null" json:"referee_id"`
	CardID       *uint   `json:"card_id"`
	RewardAmount float64 `gorm:"type:decimal(10,2);default:0" json:"reward_amount"`
	Status       int8    `gorm:"type:smallint;default:0" json:"status"` // 0待结算 1已结算
}

func (ReferralRecord) TableName() string {
	return "referral_records"
}
