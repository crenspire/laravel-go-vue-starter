package seeders

import (
	"context"

	"github.com/crenspire/laravel-go-permission"
	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

// All lists the seeders, which db:seed runs in order. `db:seed roles` runs only the roles.
var All = []laravel.Seeder{
	{Name: "roles", Run: Roles, WithoutEvents: true},
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if err := Roles(ctx); err != nil {
		return err
	}

	admin, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Admin"
		user.Email = "admin@example.com"
	})
	if err != nil {
		return err
	}
	if err := permission.AssignRole(ctx, &admin, models.RoleSuperAdmin); err != nil {
		return err
	}

	user, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	return permission.AssignRole(ctx, &user, models.RoleUser)
}

// Roles creates the starter kit's permissions and roles. It's safe to run again, such as in
// production with `laravel db:seed roles`.
func Roles(ctx context.Context) error {
	for _, name := range models.Permissions {
		if _, err := permission.CreatePermission(ctx, name); err != nil {
			return err
		}
	}

	for _, role := range []string{models.RoleSuperAdmin, models.RoleAdmin, models.RoleUser} {
		if _, err := permission.CreateRole(ctx, role); err != nil {
			return err
		}
	}

	var admin []string
	for _, name := range models.Permissions {
		if name != models.PermissionBackupsManage {
			admin = append(admin, name)
		}
	}

	return permission.SyncRolePermissions(ctx, models.RoleAdmin, admin...)
}
