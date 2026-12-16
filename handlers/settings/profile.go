// Package settings serves the logged-in user's settings pages.
package settings

import (
	"github.com/crenspire/laravel-go-apitoken"
	"github.com/crenspire/laravel-go-impersonate"
	"github.com/crenspire/laravel-go-medialibrary"
	"github.com/crenspire/laravel-go-permission"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`

	user *models.User
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(f.user)),
	)
}

type DeleteAccount struct {
	Password string `json:"password"`
}

func (f *DeleteAccount) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Profile(r *web.Request) *web.Response {
	return inertia.Render("settings/profile", inertia.Props{"mustVerifyEmail": true})
}

func UpdateProfileInfo(r *web.Request) *web.Response {
	user := r.User[models.User]()
	form := UpdateProfile{user: user}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": form.Name, "email": form.Email}
	emailChanged := form.Email != user.Email
	if emailChanged {
		values["email_verified_at"] = nil
	}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}
	if emailChanged {
		if err := auth.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Profile updated."})

	return web.Back()
}

// DestroyAccount deletes the user and everything the packages keep for them.
func DestroyAccount(r *web.Request) *web.Response {
	form, err := r.Validate[DeleteAccount]()
	if err != nil {
		return web.Fail(err)
	}
	_ = form

	user := r.User[models.User]()
	if _, err := medialibrary.Forget(r, user); err != nil {
		return web.Fail(err)
	}
	if err := permission.Forget(r, user); err != nil {
		return web.Fail(err)
	}
	if _, err := apitoken.RevokeAll(r, user); err != nil {
		return web.Fail(err)
	}
	if err := impersonate.Logout[models.User](r); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
