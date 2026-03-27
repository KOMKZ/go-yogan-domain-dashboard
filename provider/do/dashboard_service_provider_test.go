package do

import "testing"

func TestProviderFuncsExist(t *testing.T) {
	_ = ProvideDashboardRepository
	_ = ProvideDashboardService
}
