// Package admin serves the administration pages. Routes check the permissions; see
// routes/web.go.
package admin

import (
	"github.com/crenspire/laravel-go-activitylog"
	"github.com/crenspire/laravel-go-permission"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/present"
)

func toast(r *web.Request, message string) {
	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": message})
}

func Dashboard(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := permission.AllRoles(r)
	if err != nil {
		return web.Fail(err)
	}
	permissions, err := permission.AllPermissions(r)
	if err != nil {
		return web.Fail(err)
	}
	activities, err := model.Query[activitylog.Activity]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	newest, err := model.Query[models.User]().Latest("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	recentUsers, err := present.AdminUsers(r, newest)
	if err != nil {
		return web.Fail(err)
	}

	latest, err := model.Query[activitylog.Activity]().Latest("id").Limit(8).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	recentActivity, err := present.Activities(r, latest)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/dashboard", inertia.Props{
		"counts": map[string]any{
			"users":       users,
			"roles":       len(roles),
			"permissions": len(permissions),
			"activities":  activities,
		},
		"recentUsers":    recentUsers,
		"recentActivity": recentActivity,
	})
}
