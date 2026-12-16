// Package registration lets new people create an account, unless an administrator turned
// registration off on the admin settings page.
package registration

import (
	"net/http"

	"github.com/crenspire/laravel-go-permission"
	"github.com/crenspire/laravel-go-settings"
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/appsettings"
	"app/models"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

// open fails with a 404 when registration is turned off.
func open(r *web.Request) *web.Response {
	general, err := settings.Get[appsettings.General](r)
	if err != nil {
		return web.Fail(err)
	}
	if !general.RegistrationEnabled {
		return web.Abort(http.StatusNotFound)
	}

	return nil
}

func Create(r *web.Request) *web.Response {
	if closed := open(r); closed != nil {
		return closed
	}

	return inertia.Render("auth/register")
}

func Store(r *web.Request) *web.Response {
	if closed := open(r); closed != nil {
		return closed
	}

	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := permission.AssignRole(r, &user, models.RoleUser); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	if err := auth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
