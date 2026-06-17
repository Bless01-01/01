package model

// TripPhoto 行程照片表
type TripPhoto struct {
	BaseModel
	TripID       uint   `gorm:"not null;index" json:"trip_id"`
	NodeID       *uint  `json:"node_id"`                        // NULL 则为影集照片
	ButlerID     uint   `gorm:"not null" json:"butler_id"`
	Type         string `gorm:"type:varchar(20)" json:"type"`  // checkin / album
	URL          string `gorm:"type:varchar(500);not null" json:"url"`
	ThumbnailURL string `gorm:"type:varchar(500)" json:"thumbnail_url"`
	Remark       string `gorm:"type:varchar(100)" json:"remark"`
	ReviewStatus int8   `gorm:"type:smallint;default:0" json:"review_status"` // 0待审核 1通过 2不通过
	SortOrder    int    `gorm:"default:0" json:"sort_order"`
}

func (TripPhoto) TableName() string {
	return "trip_photos"
}
