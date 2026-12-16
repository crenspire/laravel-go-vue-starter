package admin

import (
	"strings"

	"github.com/crenspire/laravel-go-activitylog"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/present"
)

func Activity(r *web.Request) *web.Response {
	log := r.URL.Query().Get("log")
	search := strings.TrimSpace(r.URL.Query().Get("search"))

	query := model.Query[activitylog.Activity]()
	if log != "" {
		query = query.Scope(activitylog.InLog(log))
	}
	if search != "" {
		query = query.WhereLike("description", "%"+search+"%", false)
	}

	page := r.Page(20)
	activities, err := query.Latest("id").Paginate(r, page)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := present.Activities(r, activities.Items())
	if err != nil {
		return web.Fail(err)
	}

	logs, err := db.Table("activity_log").Distinct().OrderBy("log_name").Pluck[string](r, "log_name")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/activity/index", inertia.Props{
		"activities": pagination.New(rows, activities.Total(), page),
		"logs":       logs,
		"filters":    map[string]any{"log": nilIfEmpty(log), "search": nilIfEmpty(search)},
	})
}
