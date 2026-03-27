package service

import (
	"context"
	"encoding/json"
	"strings"

	domainerrors "github.com/KOMKZ/go-yogan-domain-dashboard/errors"
	"github.com/KOMKZ/go-yogan-domain-dashboard/model"
	"github.com/KOMKZ/go-yogan-domain-dashboard/repository"
	"github.com/KOMKZ/go-yogan-framework/logger"
)

const (
	DashboardStatusDraft     = "draft"
	DashboardStatusPublished = "published"
	DashboardStatusArchived  = "archived"
)

type DashboardService struct {
	repo   repository.DashboardRepository
	logger *logger.CtxZapLogger
}

func NewDashboardService(repo repository.DashboardRepository, log *logger.CtxZapLogger) *DashboardService {
	return &DashboardService{repo: repo, logger: log}
}

type CreateDashboardInput struct {
	Code        string
	Name        string
	Description string
	AdminID     uint
	IsEntry     bool
}

type UpdateDashboardInput struct {
	Name        *string
	Description *string
	Status      *string
	IsEntry     *bool
}

type ReorderItem struct {
	ID        uint64
	SortOrder int
}

type SaveLayoutInput struct {
	LayoutJSON string
	UpdatedBy  uint
}

func (s *DashboardService) CreateDashboard(ctx context.Context, in CreateDashboardInput) (*model.Dashboard, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, domainerrors.ErrDashboardNameEmpty
	}

	code := strings.TrimSpace(in.Code)
	if code == "" {
		return nil, domainerrors.ErrDashboardCodeExists.WithMsg("仪表盘编码不能为空")
	}

	existing, err := s.repo.GetDashboardByCode(ctx, code, in.AdminID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, domainerrors.ErrDashboardCodeExists
	}

	item := &model.Dashboard{
		DashboardCode: code,
		Name:          name,
		Description:   strings.TrimSpace(in.Description),
		Status:        DashboardStatusDraft,
		IsEntry:       in.IsEntry,
		AdminID:       in.AdminID,
	}
	if item.IsEntry {
		item.Status = DashboardStatusPublished
	}

	if err := s.repo.CreateDashboard(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *DashboardService) ListDashboards(ctx context.Context, adminID uint, onlyEntry bool) ([]model.Dashboard, error) {
	items, err := s.repo.ListDashboards(ctx, adminID)
	if err != nil {
		return nil, err
	}
	if !onlyEntry {
		return items, nil
	}

	filtered := make([]model.Dashboard, 0, len(items))
	for _, item := range items {
		if item.IsEntry && item.Status == DashboardStatusPublished {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

func (s *DashboardService) GetDashboardByCode(ctx context.Context, code string, adminID uint, forEntry bool) (*model.Dashboard, error) {
	item, err := s.repo.GetDashboardByCode(ctx, code, adminID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, domainerrors.ErrDashboardNotFound
	}
	if forEntry && (!item.IsEntry || item.Status != DashboardStatusPublished) {
		return nil, domainerrors.ErrDashboardEntryDisabled
	}
	return item, nil
}

func (s *DashboardService) UpdateDashboard(ctx context.Context, dashboardID uint64, adminID uint, in UpdateDashboardInput) (*model.Dashboard, error) {
	item, err := s.repo.GetDashboardByID(ctx, dashboardID, adminID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, domainerrors.ErrDashboardNotFound
	}

	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, domainerrors.ErrDashboardNameEmpty
		}
		item.Name = name
	}
	if in.Description != nil {
		item.Description = strings.TrimSpace(*in.Description)
	}
	if in.Status != nil {
		status := strings.TrimSpace(*in.Status)
		if !isValidStatus(status) {
			return nil, domainerrors.ErrDashboardStatusInvalid
		}
		item.Status = status
	}
	if in.IsEntry != nil {
		item.IsEntry = *in.IsEntry
	}

	if item.IsEntry && item.Status != DashboardStatusPublished {
		item.Status = DashboardStatusPublished
	}
	if !item.IsEntry && item.Status == DashboardStatusPublished {
		item.Status = DashboardStatusDraft
	}

	if err := s.repo.UpdateDashboard(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *DashboardService) ReorderDashboards(ctx context.Context, adminID uint, orders []ReorderItem) error {
	items := make([]model.Dashboard, 0, len(orders))
	for _, order := range orders {
		items = append(items, model.Dashboard{ID: order.ID, SortOrder: order.SortOrder})
	}
	return s.repo.BatchUpdateSortOrder(ctx, adminID, items)
}

func (s *DashboardService) DeleteDashboard(ctx context.Context, dashboardID uint64, adminID uint) error {
	item, err := s.repo.GetDashboardByID(ctx, dashboardID, adminID)
	if err != nil {
		return err
	}
	if item == nil {
		return domainerrors.ErrDashboardNotFound
	}
	return s.repo.DeleteDashboard(ctx, dashboardID, adminID)
}

func (s *DashboardService) SaveLayout(ctx context.Context, dashboardID uint64, adminID uint, in SaveLayoutInput) error {
	item, err := s.repo.GetDashboardByID(ctx, dashboardID, adminID)
	if err != nil {
		return err
	}
	if item == nil {
		return domainerrors.ErrDashboardNotFound
	}

	if strings.TrimSpace(in.LayoutJSON) == "" {
		in.LayoutJSON = "[]"
	}
	var check any
	if err := json.Unmarshal([]byte(in.LayoutJSON), &check); err != nil {
		return domainerrors.ErrDashboardStatusInvalid.WithMsg("布局 JSON 非法")
	}

	return s.repo.SaveLayout(ctx, &model.DashboardLayout{
		DashboardID: dashboardID,
		LayoutJSON:  in.LayoutJSON,
		UpdatedBy:   in.UpdatedBy,
	})
}

func (s *DashboardService) GetLayout(ctx context.Context, dashboardID uint64, adminID uint) (*model.DashboardLayout, error) {
	item, err := s.repo.GetDashboardByID(ctx, dashboardID, adminID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, domainerrors.ErrDashboardNotFound
	}

	layout, err := s.repo.GetLayout(ctx, dashboardID)
	if err != nil {
		return nil, err
	}
	if layout == nil {
		return &model.DashboardLayout{DashboardID: dashboardID, LayoutJSON: "[]"}, nil
	}
	return layout, nil
}

func isValidStatus(status string) bool {
	switch status {
	case DashboardStatusDraft, DashboardStatusPublished, DashboardStatusArchived:
		return true
	default:
		return false
	}
}
