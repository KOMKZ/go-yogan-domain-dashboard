package model

import "time"

type DashboardLayout struct {
	ID          uint64    `gorm:"primarykey" json:"id"`
	DashboardID uint64    `gorm:"not null;uniqueIndex" json:"dashboard_id"`
	LayoutJSON  string    `gorm:"type:longtext;not null" json:"layout_json"`
	UpdatedBy   uint      `gorm:"not null;default:0" json:"updated_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (DashboardLayout) TableName() string {
	return "dashboard_layouts"
}
