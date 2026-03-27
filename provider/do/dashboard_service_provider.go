package do

import (
	"github.com/KOMKZ/go-yogan-domain-dashboard/repository"
	"github.com/KOMKZ/go-yogan-domain-dashboard/service"
	"github.com/KOMKZ/go-yogan-framework/logger"
	"github.com/samber/do/v2"
	"gorm.io/gorm"
)

func ProvideDashboardRepository(i do.Injector) (repository.DashboardRepository, error) {
	db, err := do.Invoke[*gorm.DB](i)
	if err != nil {
		return nil, err
	}

	return repository.NewDashboardMySQLRepository(db), nil
}

func ProvideDashboardService(i do.Injector) (*service.DashboardService, error) {
	repo, err := do.Invoke[repository.DashboardRepository](i)
	if err != nil {
		return nil, err
	}
	log := do.MustInvokeNamed[*logger.CtxZapLogger](i, "dashboard")

	return service.NewDashboardService(repo, log), nil
}
