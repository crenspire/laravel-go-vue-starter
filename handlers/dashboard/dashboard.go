package dashboard

import (
	"github.com/crenspire/laravel-go-activitylog"
	"github.com/crenspire/laravel-go-apitoken"
	"github.com/crenspire/laravel-go-twofactor"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/present"
)

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()

	mine := model.Query[activitylog.Activity]().Scope(activitylog.CausedBy(activitylog.Of(user)))
	count, err := mine.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	recent, err := model.Query[activitylog.Activity]().
		Scope(activitylog.CausedBy(activitylog.Of(user))).
		Latest("id").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	activities, err := present.Activities(r, recent)
	if err != nil {
		return web.Fail(err)
	}

	tokens, err := apitoken.Tokens(r, user)
	if err != nil {
		return web.Fail(err)
	}
	twoFactor, err := twofactor.IsEnabled(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("dashboard", inertia.Props{
		"stats": map[string]any{
			"activities": count,
			"tokens":     len(tokens),
			"twoFactor":  twoFactor,
		},
		"recentActivity": activities,
	})
}
