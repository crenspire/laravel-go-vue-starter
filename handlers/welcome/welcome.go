package welcome

import (
	"github.com/crenspire/laravel-go-settings"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/appsettings"
)

func Show(r *web.Request) *web.Response {
	general, err := settings.Get[appsettings.General](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("welcome", inertia.Props{"canRegister": general.RegistrationEnabled})
}
