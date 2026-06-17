package model

// Notification 通知表
type Notification struct {
	BaseModel
	UserID   *uint  `gorm:"index" json:"user_id"`
	ButlerID *uint  `gorm:"index" json:"butler_id"`
	Type     string `gorm:"type:varchar(30)" json:"type"` // trip_reminder / checkin / album / system
	Title    string `gorm:"type:varchar(100)" json:"title"`
	Content  string `gorm:"type:text" json:"content"`
	IsRead   bool   `gorm:"default:false" json:"is_read"`
	ExtraData JSONB `gorm:"type:jsonb" json:"extra_data"`
}

func (Notification) TableName() string {
	return "notifications"
}
