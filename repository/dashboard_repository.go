package repository

import (
	"context"

	"github.com/KOMKZ/go-yogan-domain-dashboard/model"
)

type DashboardRepository interface {
	CreateDashboard(ctx context.Context, entity *model.Dashboard) error
	UpdateDashboard(ctx context.Context, entity *model.Dashboard) error
	DeleteDashboard(ctx context.Context, id uint64, adminID uint) error
	GetDashboardByID(ctx context.Context, id uint64, adminID uint) (*model.Dashboard, error)
	GetDashboardByCode(ctx context.Context, code string, adminID uint) (*model.Dashboard, error)
	ListDashboards(ctx context.Context, adminID uint) ([]model.Dashboard, error)
	CountEntryDashboards(ctx context.Context, adminID uint) (int64, error)
	BatchUpdateSortOrder(ctx context.Context, adminID uint, items []model.Dashboard) error
	SaveLayout(ctx context.Context, layout *model.DashboardLayout) error
	GetLayout(ctx context.Context, dashboardID uint64) (*model.DashboardLayout, error)
}
