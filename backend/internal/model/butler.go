package model

// Butler 管家表
type Butler struct {
	BaseModel
	Phone         string `gorm:"type:varchar(11);not null;uniqueIndex" json:"phone"`
	Name          string `gorm:"type:varchar(50)" json:"name"`
	AvatarURL     string `gorm:"type:varchar(255)" json:"avatar_url"`
	EmployeeNo    string `gorm:"type:varchar(20);uniqueIndex" json:"employee_no"`  // 工号
	City          string `gorm:"type:varchar(50)" json:"city"`                     // 所属城市
	Status        int8   `gorm:"type:smallint;default:1" json:"status"`            // 1在职 2暂停 3禁用
	Certification JSONB  `gorm:"type:jsonb" json:"certification"`                  // 资质档案
	AvgScore      float64 `gorm:"type:decimal(3,2);default:5.00" json:"avg_score"`
	ServiceCount  int    `gorm:"default:0" json:"service_count"`
	CheckinRatio  float64 `gorm:"type:decimal(5,2);default:100.00" json:"checkin_ratio"`
}

func (Butler) TableName() string {
	return "butlers"
}
