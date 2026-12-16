package settings

import (
	"github.com/crenspire/laravel-go-medialibrary"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UploadAvatar struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *UploadAvatar) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Avatar, rule.Required, rule.Image, rule.Max(2048)))
}

// UpdateAvatar stores the picture in the user's avatar collection, which keeps one file, and
// saves its thumbnail's URL on the user so lists of users need no extra queries.
func UpdateAvatar(r *web.Request) *web.Response {
	form, err := r.Validate[UploadAvatar]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	media, err := medialibrary.Add(r, user, medialibrary.FromUpload(form.Avatar)).ToCollection("avatar").Save()
	if err != nil {
		return web.Fail(err)
	}
	url, err := medialibrary.URL(r, media, "thumb")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"avatar": url}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Avatar updated."})

	return web.Back()
}

func DestroyAvatar(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if _, err := medialibrary.ClearCollection(r, user, "avatar"); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"avatar": nil}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
