package model

import "time"

// Trip 行程订单表
type Trip struct {
	BaseModel
	OrderNo      string     `gorm:"type:varchar(32);uniqueIndex" json:"order_no"`
	UserID       uint       `gorm:"not null" json:"user_id"`
	ButlerID     *uint      `json:"butler_id"`
	Type         string     `gorm:"type:varchar(20)" json:"type"` // fixed_route / free_route
	City         string     `gorm:"type:varchar(50);not null" json:"city"`
	Destination  string     `gorm:"type:varchar(100)" json:"destination"`
	Days         int        `json:"days"`
	PeopleCount  int        `gorm:"default:1" json:"people_count"`
	Status       int8       `gorm:"type:smallint;default:0" json:"status"` // 0待接单 1待出行 2进行中 3已完成 4已取消
	StartDate    *time.Time `gorm:"type:date" json:"start_date"`
	EndDate      *time.Time `gorm:"type:date" json:"end_date"`
	SpecialNeeds JSONB      `gorm:"type:jsonb" json:"special_needs"`      // 饮食禁忌、健康注意、工具借用
	PickupInfo   JSONB      `gorm:"type:jsonb" json:"pickup_info"`        // 接站信息
	DropoffInfo  JSONB      `gorm:"type:jsonb" json:"dropoff_info"`       // 送站信息
	CompanionInfo JSONB     `gorm:"type:jsonb" json:"companion_info"`     // 同行人信息
}

func (Trip) TableName() string {
	return "trips"
}
