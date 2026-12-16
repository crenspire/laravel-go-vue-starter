package admin

import (
	"github.com/crenspire/laravel-go-settings"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/appsettings"
)

type settingsForm struct {
	SiteName            string `json:"site_name"`
	RegistrationEnabled bool   `json:"registration_enabled"`
	Announcement        string `json:"announcement"`
}

func Settings(r *web.Request) *web.Response {
	general, err := settings.Get[appsettings.General](r)
	if err != nil {
		return web.Fail(err)
	}

	var announcement any
	if general.Announcement != "" {
		announcement = general.Announcement
	}

	return inertia.Render("admin/settings", inertia.Props{
		"settings": map[string]any{
			"site_name":            general.SiteName,
			"registration_enabled": general.RegistrationEnabled,
			"announcement":         announcement,
		},
	})
}

// UpdateSettings saves the group; its Rules method validates the values.
func UpdateSettings(r *web.Request) *web.Response {
	form, err := r.Bind[settingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	general := appsettings.General{
		SiteName:            form.SiteName,
		RegistrationEnabled: form.RegistrationEnabled,
		Announcement:        form.Announcement,
	}
	if err := settings.Save(r, general); err != nil {
		return web.Fail(err)
	}

	toast(r, "Settings saved.")

	return web.Back()
}
