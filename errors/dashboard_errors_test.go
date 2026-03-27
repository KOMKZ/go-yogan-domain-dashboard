package errors

import "testing"

func TestModuleDashboard(t *testing.T) {
	if ModuleDashboard <= 0 {
		t.Fatal("module code must be positive")
	}
}
