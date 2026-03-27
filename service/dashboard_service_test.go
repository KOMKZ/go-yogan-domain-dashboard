package service

import (
	"context"
	"testing"

	"github.com/KOMKZ/go-yogan-domain-dashboard/model"
	"github.com/KOMKZ/go-yogan-domain-dashboard/repository"
	"github.com/KOMKZ/go-yogan-framework/logger"
)

type mockDashboardRepo struct {
	dashboards map[string]*model.Dashboard
	layouts    map[uint64]*model.DashboardLayout
}

func newMockDashboardRepo() *mockDashboardRepo {
	return &mockDashboardRepo{
		dashboards: map[string]*model.Dashboard{},
		layouts:    map[uint64]*model.DashboardLayout{},
	}
}

var _ repository.DashboardRepository = (*mockDashboardRepo)(nil)

func (m *mockDashboardRepo) CreateDashboard(_ context.Context, entity *model.Dashboard) error {
	entity.ID = uint64(len(m.dashboards) + 1)
	m.dashboards[entity.DashboardCode] = entity
	return nil
}

func (m *mockDashboardRepo) UpdateDashboard(_ context.Context, entity *model.Dashboard) error {
	m.dashboards[entity.DashboardCode] = entity
	return nil
}

func (m *mockDashboardRepo) DeleteDashboard(_ context.Context, _ uint64, _ uint) error { return nil }

func (m *mockDashboardRepo) GetDashboardByID(_ context.Context, id uint64, _ uint) (*model.Dashboard, error) {
	for _, item := range m.dashboards {
		if item.ID == id {
			return item, nil
		}
	}
	return nil, nil
}

func (m *mockDashboardRepo) GetDashboardByCode(_ context.Context, code string, _ uint) (*model.Dashboard, error) {
	return m.dashboards[code], nil
}

func (m *mockDashboardRepo) ListDashboards(_ context.Context, _ uint) ([]model.Dashboard, error) {
	items := make([]model.Dashboard, 0, len(m.dashboards))
	for _, item := range m.dashboards {
		items = append(items, *item)
	}
	return items, nil
}

func (m *mockDashboardRepo) CountEntryDashboards(_ context.Context, _ uint) (int64, error) {
	return 0, nil
}

func (m *mockDashboardRepo) BatchUpdateSortOrder(_ context.Context, _ uint, items []model.Dashboard) error {
	for _, item := range items {
		for _, current := range m.dashboards {
			if current.ID == item.ID {
				current.SortOrder = item.SortOrder
			}
		}
	}
	return nil
}

func (m *mockDashboardRepo) SaveLayout(_ context.Context, layout *model.DashboardLayout) error {
	m.layouts[layout.DashboardID] = layout
	return nil
}

func (m *mockDashboardRepo) GetLayout(_ context.Context, dashboardID uint64) (*model.DashboardLayout, error) {
	return m.layouts[dashboardID], nil
}

func TestDashboardServiceCreateAndFilter(t *testing.T) {
	repo := newMockDashboardRepo()
	svc := NewDashboardService(repo, logger.GetLogger("test-dashboard"))

	_, err := svc.CreateDashboard(context.Background(), CreateDashboardInput{
		Code: "db-a", Name: "A", AdminID: 1, IsEntry: false,
	})
	if err != nil {
		t.Fatalf("create draft failed: %v", err)
	}

	_, err = svc.CreateDashboard(context.Background(), CreateDashboardInput{
		Code: "db-b", Name: "B", AdminID: 1, IsEntry: true,
	})
	if err != nil {
		t.Fatalf("create published failed: %v", err)
	}

	all, err := svc.ListDashboards(context.Background(), 1, false)
	if err != nil {
		t.Fatalf("list all failed: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("unexpected all length: %d", len(all))
	}

	entry, err := svc.ListDashboards(context.Background(), 1, true)
	if err != nil {
		t.Fatalf("list entry failed: %v", err)
	}
	if len(entry) != 1 {
		t.Fatalf("unexpected entry length: %d", len(entry))
	}
}

func TestDashboardServiceSaveLayoutValidation(t *testing.T) {
	repo := newMockDashboardRepo()
	svc := NewDashboardService(repo, logger.GetLogger("test-dashboard"))

	created, err := svc.CreateDashboard(context.Background(), CreateDashboardInput{
		Code: "db-layout", Name: "布局", AdminID: 1,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	err = svc.SaveLayout(context.Background(), created.ID, 1, SaveLayoutInput{
		LayoutJSON: "{bad-json}",
		UpdatedBy:  1,
	})
	if err == nil {
		t.Fatal("expect invalid json error")
	}

	err = svc.SaveLayout(context.Background(), created.ID, 1, SaveLayoutInput{
		LayoutJSON: `[{"id":"a","type":"route-quick-actions","w":6,"h":3}]`,
		UpdatedBy:  1,
	})
	if err != nil {
		t.Fatalf("save layout failed: %v", err)
	}

	layout, err := svc.GetLayout(context.Background(), created.ID, 1)
	if err != nil {
		t.Fatalf("get layout failed: %v", err)
	}
	if layout.LayoutJSON == "" {
		t.Fatal("layout json should not be empty")
	}
}
