package model

import "time"

// TripNode 行程节点表
type TripNode struct {
	BaseModel
	TripID     uint       `gorm:"not null;index" json:"trip_id"`
	DayIndex   int        `json:"day_index"`                // 第几天
	SortOrder  int        `json:"sort_order"`               // 当日排序
	Name       string     `gorm:"type:varchar(100)" json:"name"`
	Location   JSONB      `gorm:"type:jsonb" json:"location"` // {lat, lng, address}
	Status     int8       `gorm:"type:smallint;default:0" json:"status"` // 0未完成 1进行中 2已完成
	CheckinAt  *time.Time `json:"checkin_at"`
}

func (TripNode) TableName() string {
	return "trip_nodes"
}
