package model

import "time"

// Activity 活动表
type Activity struct {
	BaseModel
	Title           string     `gorm:"type:varchar(100)" json:"title"`
	Category        string     `gorm:"type:varchar(20)" json:"category"` // 康养休闲、节日专属、周边短途
	City            string     `gorm:"type:varchar(50)" json:"city"`
	CoverURL        string     `gorm:"type:varchar(500)" json:"cover_url"`
	Status          int8       `gorm:"type:smallint;default:1" json:"status"` // 1进行中 2已结束 3已下架
	StartDate       *time.Time `gorm:"type:date" json:"start_date"`
	EndDate         *time.Time `gorm:"type:date" json:"end_date"`
	MaxParticipants int        `json:"max_participants"`
	Description     string     `gorm:"type:text" json:"description"`
	Benefits        JSONB      `gorm:"type:jsonb" json:"benefits"`
}

func (Activity) TableName() string {
	return "activities"
}
