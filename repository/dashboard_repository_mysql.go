package repository

import (
	"context"

	"github.com/KOMKZ/go-yogan-domain-dashboard/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DashboardMySQLRepository struct {
	db *gorm.DB
}

func NewDashboardMySQLRepository(db *gorm.DB) *DashboardMySQLRepository {
	return &DashboardMySQLRepository{db: db}
}

func (r *DashboardMySQLRepository) CreateDashboard(ctx context.Context, entity *model.Dashboard) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

func (r *DashboardMySQLRepository) UpdateDashboard(ctx context.Context, entity *model.Dashboard) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

func (r *DashboardMySQLRepository) DeleteDashboard(ctx context.Context, id uint64, adminID uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("dashboard_id = ?", id).Delete(&model.DashboardLayout{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ? AND admin_id = ?", id, adminID).Delete(&model.Dashboard{}).Error
	})
}

func (r *DashboardMySQLRepository) GetDashboardByID(ctx context.Context, id uint64, adminID uint) (*model.Dashboard, error) {
	var item model.Dashboard
	err := r.db.WithContext(ctx).Where("id = ? AND admin_id = ?", id, adminID).First(&item).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *DashboardMySQLRepository) GetDashboardByCode(ctx context.Context, code string, adminID uint) (*model.Dashboard, error) {
	var item model.Dashboard
	err := r.db.WithContext(ctx).Where("dashboard_code = ? AND admin_id = ?", code, adminID).First(&item).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *DashboardMySQLRepository) ListDashboards(ctx context.Context, adminID uint) ([]model.Dashboard, error) {
	var items []model.Dashboard
	err := r.db.WithContext(ctx).Where("admin_id = ?", adminID).Order("sort_order ASC, id ASC").Find(&items).Error
	return items, err
}

func (r *DashboardMySQLRepository) CountEntryDashboards(ctx context.Context, adminID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Dashboard{}).
		Where("admin_id = ? AND is_entry = ? AND status = ?", adminID, true, "published").
		Count(&count).Error
	return count, err
}

func (r *DashboardMySQLRepository) BatchUpdateSortOrder(ctx context.Context, adminID uint, items []model.Dashboard) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			if err := tx.Model(&model.Dashboard{}).
				Where("id = ? AND admin_id = ?", item.ID, adminID).
				Updates(map[string]any{"sort_order": item.SortOrder}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *DashboardMySQLRepository) SaveLayout(ctx context.Context, layout *model.DashboardLayout) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "dashboard_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"layout_json", "updated_by", "updated_at"}),
	}).Create(layout).Error
}

func (r *DashboardMySQLRepository) GetLayout(ctx context.Context, dashboardID uint64) (*model.DashboardLayout, error) {
	var item model.DashboardLayout
	err := r.db.WithContext(ctx).Where("dashboard_id = ?", dashboardID).First(&item).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}
