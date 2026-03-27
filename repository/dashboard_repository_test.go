package repository

import "testing"

func TestRepositoryType(t *testing.T) {
	var _ DashboardRepository = (*DashboardMySQLRepository)(nil)
}
