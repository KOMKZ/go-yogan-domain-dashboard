package permissions

type DeclaredPermission struct {
	PermissionCode string
	PermissionName string
	PermissionType string
	ResourceCode   string
	GroupCode      string
	Description    string
}

func DeclaredPermissions() []DeclaredPermission {
	return []DeclaredPermission{
		{
			PermissionCode: "dashboard:read",
			PermissionName: "查看仪表盘",
			PermissionType: "READ",
			ResourceCode:   "dashboard",
			GroupCode:      "SYSTEM",
			Description:    "仪表盘指标与统计查看",
		},
	}
}
