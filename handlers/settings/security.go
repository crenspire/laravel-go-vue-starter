package settings

import (
	"github.com/crenspire/laravel-go-twofactor"
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type ConfirmPassword struct {
	Password string `json:"password"`
}

func (f *ConfirmPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Security(r *web.Request) *web.Response {
	enabled, err := twofactor.IsEnabled(r, r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("settings/security", inertia.Props{
		"canManageTwoFactor":   true,
		"twoFactorEnabled":     enabled,
		"requiresConfirmation": true,
	})
}

func UpdatePasswordInfo(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Password updated."})

	return web.Back()
}

// LogoutOtherDevices stores the password again, which logs out every other session and
// "remember me" cookie of the user.
func LogoutOtherDevices(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "You're logged out on your other devices."})

	return web.Back()
}

func Appearance(r *web.Request) *web.Response {
	return inertia.Render("settings/appearance")
}
