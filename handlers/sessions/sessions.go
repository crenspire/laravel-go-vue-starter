// Package sessions logs users in and out.
package sessions

import (
	"errors"
	"strings"

	"github.com/crenspire/laravel-go-impersonate"
	"github.com/crenspire/laravel-go-settings"
	"github.com/crenspire/laravel-go-twofactor"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/appsettings"
	"app/models"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	general, err := settings.Get[appsettings.General](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("auth/login", inertia.Props{
		"canResetPassword": true,
		"canRegister":      general.RegistrationEnabled,
	})
}

// Store checks the password, sends users with two-factor authentication to the challenge,
// and logs everyone else in. Failed attempts are limited to five a minute per email and IP.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many login attempts. Please try again later."))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("email", "These credentials do not match our records.")
	}
	_ = rate.Clear(r, key)

	challenged, err := twofactor.Challenge(r, user, form.Remember)
	if err != nil {
		return web.Fail(err)
	}
	if challenged {
		return twofactor.ChallengeResponse(r)
	}

	if err := auth.Login(r, user, form.Remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

// Destroy logs the user out. While impersonating, it logs out only this device.
func Destroy(r *web.Request) *web.Response {
	if err := impersonate.Logout[models.User](r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
