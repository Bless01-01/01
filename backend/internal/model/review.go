package model

// Review 评价表
type Review struct {
	BaseModel
	TripID          uint   `gorm:"not null;uniqueIndex" json:"trip_id"`
	UserID          uint   `gorm:"not null" json:"user_id"`
	ButlerID        *uint  `json:"butler_id"`
	OverallScore    int8   `gorm:"type:smallint" json:"overall_score"`        // 1-5 行程整体体验
	ButlerScore     int8   `gorm:"type:smallint" json:"butler_score"`         // 1-5 管家服务
	DimensionScores JSONB  `gorm:"type:jsonb" json:"dimension_scores"`        // 各维度细分评分
	Content         string `gorm:"type:text" json:"content"`
	Status          int8   `gorm:"type:smallint;default:0" json:"status"`     // 0待评价 1已评价 2已申诉
	AppealReason    string `gorm:"type:text" json:"appeal_reason"`
	AppealStatus    int8   `gorm:"type:smallint" json:"appeal_status"`        // 0待处理 1已通过 2已驳回
}

func (Review) TableName() string {
	return "reviews"
}
