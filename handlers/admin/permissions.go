package admin

import (
	"github.com/crenspire/laravel-go-permission"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type permissionRow struct {
	ID    int64    `json:"id"`
	Name  string   `json:"name"`
	Roles []string `json:"roles"`
}

type PermissionForm struct {
	Name string `json:"name"`
}

func (f *PermissionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), rule.Regex(`^[a-z0-9_.*-]+$`),
			model.Unique[permission.Permission]("name")),
	)
}

func Permissions(r *web.Request) *web.Response {
	all, err := permission.AllPermissions(r)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := permission.AllRoles(r)
	if err != nil {
		return web.Fail(err)
	}

	holders := map[string][]string{}
	for _, role := range roles {
		names, err := permission.RolePermissions(r, role.Name)
		if err != nil {
			return web.Fail(err)
		}
		for _, name := range names {
			holders[name] = append(holders[name], role.Name)
		}
	}

	rows := make([]permissionRow, 0, len(all))
	for _, p := range all {
		roles := holders[p.Name]
		if roles == nil {
			roles = []string{}
		}
		rows = append(rows, permissionRow{ID: p.ID, Name: p.Name, Roles: roles})
	}

	return inertia.Render("admin/permissions/index", inertia.Props{"permissions": rows})
}

func StorePermission(r *web.Request) *web.Response {
	form, err := r.Validate[PermissionForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := permission.CreatePermission(r, form.Name); err != nil {
		return web.Fail(err)
	}

	toast(r, "Permission added.")

	return web.Back()
}

func DestroyPermission(r *web.Request) *web.Response {
	p, err := model.FromRoute[permission.Permission](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if err := permission.DeletePermission(r, p.Name); err != nil {
		return web.Fail(err)
	}

	toast(r, "Permission deleted.")

	return web.Back()
}
