package admin

import (
	"sort"
	"time"

	"github.com/crenspire/laravel-go-backup"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
)

type backupRow struct {
	Disk      string    `json:"disk"`
	Path      string    `json:"path"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

func Backups(r *web.Request) *web.Response {
	rows := []backupRow{}
	for _, disk := range backup.From(r).List(r) {
		for _, file := range disk.Backups {
			rows = append(rows, backupRow{Disk: file.Disk, Path: file.Path, Size: file.Size, CreatedAt: file.Date})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].CreatedAt.After(rows[j].CreatedAt) })

	return inertia.Render("admin/backups", inertia.Props{"backups": rows})
}

// RunBackup queues a backup, which a queue worker makes.
func RunBackup(r *web.Request) *web.Response {
	if _, err := queue.Dispatch(r, jobs.RunBackup{}); err != nil {
		return web.Fail(err)
	}

	toast(r, "A backup has been queued. It appears here once a queue worker has made it.")

	return web.Back()
}
