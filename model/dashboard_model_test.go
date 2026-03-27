package model

import "testing"

func TestDashboardTableName(t *testing.T) {
	if (Dashboard{}).TableName() != "dashboards" {
		t.Fatal("unexpected dashboards table name")
	}
	if (DashboardLayout{}).TableName() != "dashboard_layouts" {
		t.Fatal("unexpected dashboard layouts table name")
	}
}
