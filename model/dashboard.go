package model

import (
	"time"

	"gorm.io/gorm"
)

type Dashboard struct {
	ID            uint64         `gorm:"primarykey" json:"id"`
	DashboardCode string         `gorm:"size:64;not null;uniqueIndex" json:"dashboard_code"`
	Name          string         `gorm:"size:128;not null" json:"name"`
	Description   string         `gorm:"size:255" json:"description"`
	Status        string         `gorm:"size:16;not null;default:draft" json:"status"`
	SortOrder     int            `gorm:"not null;default:0" json:"sort_order"`
	IsEntry       bool           `gorm:"not null;default:false" json:"is_entry"`
	AdminID       uint           `gorm:"not null;index" json:"admin_id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Dashboard) TableName() string {
	return "dashboards"
}
