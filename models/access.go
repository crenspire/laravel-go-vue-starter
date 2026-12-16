package models

// The permissions the starter kit checks. Add your own here, then give them to roles on the
// admin roles page (or in the seeder).
const (
	PermissionAdminAccess      = "admin.access"
	PermissionUsersView        = "users.view"
	PermissionUsersCreate      = "users.create"
	PermissionUsersUpdate      = "users.update"
	PermissionUsersDelete      = "users.delete"
	PermissionUsersImpersonate = "users.impersonate"
	PermissionRolesManage      = "roles.manage"
	PermissionActivityView     = "activity.view"
	PermissionSettingsManage   = "settings.manage"
	PermissionBackupsManage    = "backups.manage"
	PermissionInsightView      = "insight.view"
)

// The roles the seeder creates. Holders of RoleSuperAdmin pass every permission check.
const (
	RoleSuperAdmin = "super-admin"
	RoleAdmin      = "admin"
	RoleUser       = "user"
)

// Permissions lists every permission above, in the order the admin pages show them.
var Permissions = []string{
	PermissionAdminAccess,
	PermissionUsersView,
	PermissionUsersCreate,
	PermissionUsersUpdate,
	PermissionUsersDelete,
	PermissionUsersImpersonate,
	PermissionRolesManage,
	PermissionActivityView,
	PermissionSettingsManage,
	PermissionBackupsManage,
	PermissionInsightView,
}

// TokenAbilities are the abilities a user may give an API token.
var TokenAbilities = []string{"read", "write"}
