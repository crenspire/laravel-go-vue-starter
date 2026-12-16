package admin

import (
	"net/http"
	"strings"
	"time"

	"github.com/crenspire/laravel-go-apitoken"
	"github.com/crenspire/laravel-go-impersonate"
	"github.com/crenspire/laravel-go-medialibrary"
	"github.com/crenspire/laravel-go-permission"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/present"
)

type UserForm struct {
	Name     string   `json:"name"`
	Email    string   `json:"email" transform:"lowercase"`
	Password string   `json:"password"`
	Roles    []string `json:"roles"`
	Verified bool     `json:"verified"`

	user  *models.User
	roles []string
}

func (f *UserForm) Rules() validation.Rules {
	password := []validation.Rule{rule.Min(8), hash.Password, rule.Confirmed}
	if f.user == nil {
		password = append([]validation.Rule{rule.Required}, password...)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(f.user)),
		rule.Field(&f.Password, password...),
		rule.Field(&f.Roles, rule.Each(rule.In(f.roles...))),
	)
}

func roleNames(r *web.Request) ([]string, error) {
	roles, err := permission.AllRoles(r)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(roles))
	for _, role := range roles {
		names = append(names, role.Name)
	}

	return names, nil
}

func findUser(r *web.Request) (*models.User, *web.Response) {
	user, err := model.FromRoute[models.User](r, "id")
	if err != nil {
		return nil, web.Fail(err)
	}

	return &user, nil
}

func Users(r *web.Request) *web.Response {
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	role := r.URL.Query().Get("role")

	query := model.Query[models.User]()
	if search != "" {
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", "%"+search+"%", false).OrWhereLike("email", "%"+search+"%", false)
		})
	}
	if role != "" {
		query = query.Scope(permission.WithRole[models.User](role))
	}

	page := r.Page(15)
	users, err := query.OrderBy("name").Paginate(r, page)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := present.AdminUsers(r, users.Items())
	if err != nil {
		return web.Fail(err)
	}
	roles, err := roleNames(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/users/index", inertia.Props{
		"users":   pagination.New(rows, users.Total(), page),
		"roles":   roles,
		"filters": map[string]any{"search": nilIfEmpty(search), "role": nilIfEmpty(role)},
	})
}

func CreateUser(r *web.Request) *web.Response {
	roles, err := roleNames(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/users/form", inertia.Props{"user": nil, "roles": roles})
}

func StoreUser(r *web.Request) *web.Response {
	roles, err := roleNames(r)
	if err != nil {
		return web.Fail(err)
	}
	form := UserForm{roles: roles}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if form.Verified {
		now := time.Now()
		user.EmailVerifiedAt = &now
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := permission.SyncRoles(r, &user, form.Roles...); err != nil {
		return web.Fail(err)
	}

	toast(r, "User created.")

	return web.Redirect("/admin/users")
}

func EditUser(r *web.Request) *web.Response {
	user, fail := findUser(r)
	if fail != nil {
		return fail
	}
	row, err := present.NewAdminUser(r, user)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := roleNames(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/users/form", inertia.Props{"user": row, "roles": roles})
}

func UpdateUser(r *web.Request) *web.Response {
	user, fail := findUser(r)
	if fail != nil {
		return fail
	}
	roles, err := roleNames(r)
	if err != nil {
		return web.Fail(err)
	}
	form := UserForm{user: user, roles: roles}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": form.Name, "email": form.Email}
	if form.Password != "" {
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		values["password"] = hashed
	}
	switch {
	case form.Verified && user.EmailVerifiedAt == nil:
		values["email_verified_at"] = time.Now()
	case !form.Verified:
		values["email_verified_at"] = nil
	}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	// Nobody may take the super admin role away from themselves, or they could lock everyone out.
	if user.ID == models.CurrentUser(r).ID && !contains(form.Roles, models.RoleSuperAdmin) {
		if had, _ := permission.HasRole(r, user, models.RoleSuperAdmin); had {
			form.Roles = append(form.Roles, models.RoleSuperAdmin)
		}
	}
	if err := permission.SyncRoles(r, user, form.Roles...); err != nil {
		return web.Fail(err)
	}

	toast(r, "User updated.")

	return web.Redirect("/admin/users")
}

func DestroyUser(r *web.Request) *web.Response {
	user, fail := findUser(r)
	if fail != nil {
		return fail
	}
	if user.ID == models.CurrentUser(r).ID {
		return web.Abort(http.StatusForbidden)
	}

	if _, err := medialibrary.Forget(r, user); err != nil {
		return web.Fail(err)
	}
	if err := permission.Forget(r, user); err != nil {
		return web.Fail(err)
	}
	if _, err := apitoken.RevokeAll(r, user); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	toast(r, "User deleted.")

	return web.Back()
}

// Impersonate logs in as the user. The impersonate package checks the abilities in
// bootstrap/app.go: the users.impersonate permission, and never a super admin.
func Impersonate(r *web.Request) *web.Response {
	user, fail := findUser(r)
	if fail != nil {
		return fail
	}
	if err := impersonate.Take(r, user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

// LeaveImpersonation logs the administrator back in.
func LeaveImpersonation(r *web.Request) *web.Response {
	if _, err := impersonate.Leave[models.User](r); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/users")
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}

	return s
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}

	return false
}
