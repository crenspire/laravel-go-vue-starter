package admin

import (
	"net/http"
	"sort"

	"github.com/crenspire/laravel-go-permission"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type roleRow struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	UsersCount  int      `json:"users_count"`
}

type RoleForm struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`

	role        *permission.Role
	permissions []string
}

func (f *RoleForm) Rules() validation.Rules {
	unique := model.Unique[permission.Role]("name")
	if f.role != nil {
		unique = unique.Ignore(f.role)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), rule.AlphaDash, unique),
		rule.Field(&f.Permissions, rule.Each(rule.In(f.permissions...))),
	)
}

func permissionNames(r *web.Request) ([]string, error) {
	all, err := permission.AllPermissions(r)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(all))
	for _, p := range all {
		names = append(names, p.Name)
	}
	sort.Strings(names)

	return names, nil
}

func presentRole(r *web.Request, role permission.Role) (roleRow, error) {
	perms, err := permission.RolePermissions(r, role.Name)
	if err != nil {
		return roleRow{}, err
	}
	if perms == nil {
		perms = []string{}
	}
	count, err := model.Query[models.User]().Scope(permission.WithRole[models.User](role.Name)).Count(r)
	if err != nil {
		return roleRow{}, err
	}

	return roleRow{ID: role.ID, Name: role.Name, Permissions: perms, UsersCount: int(count)}, nil
}

func findRole(r *web.Request) (*permission.Role, *web.Response) {
	role, err := model.FromRoute[permission.Role](r, "id")
	if err != nil {
		return nil, web.Fail(err)
	}

	return &role, nil
}

func Roles(r *web.Request) *web.Response {
	roles, err := permission.AllRoles(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]roleRow, 0, len(roles))
	for _, role := range roles {
		row, err := presentRole(r, role)
		if err != nil {
			return web.Fail(err)
		}
		rows = append(rows, row)
	}

	return inertia.Render("admin/roles/index", inertia.Props{"roles": rows})
}

func CreateRole(r *web.Request) *web.Response {
	names, err := permissionNames(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/roles/form", inertia.Props{"role": nil, "permissions": names})
}

func StoreRole(r *web.Request) *web.Response {
	names, err := permissionNames(r)
	if err != nil {
		return web.Fail(err)
	}
	form := RoleForm{permissions: names}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if _, err := permission.CreateRole(r, form.Name); err != nil {
		return web.Fail(err)
	}
	if err := permission.SyncRolePermissions(r, form.Name, form.Permissions...); err != nil {
		return web.Fail(err)
	}

	toast(r, "Role created.")

	return web.Redirect("/admin/roles")
}

func EditRole(r *web.Request) *web.Response {
	role, fail := findRole(r)
	if fail != nil {
		return fail
	}
	row, err := presentRole(r, *role)
	if err != nil {
		return web.Fail(err)
	}
	names, err := permissionNames(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/roles/form", inertia.Props{"role": row, "permissions": names})
}

func UpdateRole(r *web.Request) *web.Response {
	role, fail := findRole(r)
	if fail != nil {
		return fail
	}
	names, err := permissionNames(r)
	if err != nil {
		return web.Fail(err)
	}
	form := RoleForm{role: role, permissions: names}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	// The super admin role keeps its name: the permission package looks it up by name.
	if form.Name != role.Name && role.Name != models.RoleSuperAdmin {
		if err := model.Update(r, role, db.Values{"name": form.Name}); err != nil {
			return web.Fail(err)
		}
	}
	if err := permission.SyncRolePermissions(r, role.Name, form.Permissions...); err != nil {
		return web.Fail(err)
	}

	toast(r, "Role updated.")

	return web.Redirect("/admin/roles")
}

func DestroyRole(r *web.Request) *web.Response {
	role, fail := findRole(r)
	if fail != nil {
		return fail
	}
	if role.Name == models.RoleSuperAdmin {
		return web.Abort(http.StatusForbidden)
	}
	if err := permission.DeleteRole(r, role.Name); err != nil {
		return web.Fail(err)
	}

	toast(r, "Role deleted.")

	return web.Back()
}
