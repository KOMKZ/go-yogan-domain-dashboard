package errors

import (
	"net/http"

	"github.com/KOMKZ/go-yogan-framework/errcode"
)

const ModuleDashboard = 38

var (
	ErrDashboardNotFound = errcode.Register(errcode.New(
		ModuleDashboard, 1001, "dashboard",
		"error.dashboard.not_found", "仪表盘不存在",
		http.StatusNotFound,
	))
	ErrDashboardCodeExists = errcode.Register(errcode.New(
		ModuleDashboard, 1002, "dashboard",
		"error.dashboard.code_exists", "仪表盘编码已存在",
		http.StatusConflict,
	))
	ErrDashboardNameEmpty = errcode.Register(errcode.New(
		ModuleDashboard, 1003, "dashboard",
		"error.dashboard.name_empty", "仪表盘名称不能为空",
		http.StatusBadRequest,
	))
	ErrDashboardStatusInvalid = errcode.Register(errcode.New(
		ModuleDashboard, 1004, "dashboard",
		"error.dashboard.status_invalid", "仪表盘状态非法",
		http.StatusBadRequest,
	))
	ErrDashboardEntryDisabled = errcode.Register(errcode.New(
		ModuleDashboard, 1005, "dashboard",
		"error.dashboard.entry_disabled", "仪表盘不可进入",
		http.StatusForbidden,
	))
)
