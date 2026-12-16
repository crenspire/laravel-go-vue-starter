package bootstrap

import (
	"context"

	"github.com/crenspire/laravel-go-activitylog"
	"github.com/crenspire/laravel-go-apitoken"
	"github.com/crenspire/laravel-go-backup"
	"github.com/crenspire/laravel-go-debugbar"
	"github.com/crenspire/laravel-go-honeypot"
	"github.com/crenspire/laravel-go-impersonate"
	"github.com/crenspire/laravel-go-insight"
	"github.com/crenspire/laravel-go-medialibrary"
	"github.com/crenspire/laravel-go-permission"
	"github.com/crenspire/laravel-go-settings"
	"github.com/crenspire/laravel-go-sitemap"
	"github.com/crenspire/laravel-go-twofactor"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/appsettings"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/present"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// impersonate.Middleware must run right after auth.Session. The
			// debugbar's RecordUser then shows the user the request acts as.
			m.Web.Append(auth.Session[models.User]{}, impersonate.Middleware[models.User]{}, debugbar.RecordUser[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			}, honeypot.ShareWithInertia{})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Packages: Packages(),

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// Packages lists crenspire's packages with the settings this starter kit uses.
func Packages() []laravel.Package {
	return []laravel.Package{
		permission.New(func(cfg *permission.Config) {
			cfg.SuperAdminRole = models.RoleSuperAdmin
		}),

		twofactor.New(twofactor.ForUser[models.User], func(cfg *twofactor.Config) {
			cfg.Views.Challenge = func(r *web.Request) *web.Response {
				return inertia.Render("auth/two-factor-challenge")
			}
			cfg.Views.ConfirmPassword = func(r *web.Request) *web.Response {
				return inertia.Render("auth/confirm-password")
			}
		}),

		impersonate.New[models.User](func(cfg *impersonate.Config[models.User]) {
			cfg.CanImpersonate = permission.Can[models.User](models.PermissionUsersImpersonate)
			cfg.CanBeImpersonated = func(target *models.User) auth.Ability[models.User] {
				return func(ctx context.Context, _ *models.User) error {
					superAdmin, err := permission.HasRole(ctx, target, models.RoleSuperAdmin)
					if err != nil {
						return err
					}
					if superAdmin {
						return auth.Deny("Super admins can't be impersonated.")
					}

					return nil
				}
			}
		}),

		activitylog.New(func(cfg *activitylog.Config) {
			cfg.Causer = activitylog.AuthUser[models.User]
			cfg.Models = []activitylog.Tracking{
				activitylog.Track[models.User]().In("users").Except("updated_at").OnlyDirty().SkipEmpty(),
			}
		}),

		medialibrary.New(func(cfg *medialibrary.Config) {
			medialibrary.Define[models.User](cfg, medialibrary.ModelMedia{
				Collections: []medialibrary.Collection{
					{
						Name:             "avatar",
						SingleFile:       true,
						AcceptsMimeTypes: []string{"image/jpeg", "image/png", "image/gif", "image/webp"},
						MaxFileSize:      2 << 20,
					},
				},
				Conversions: []medialibrary.Conversion{
					{Name: "thumb", Width: 256, Height: 256, Fit: medialibrary.FitCrop, NonQueued: true},
				},
			})
		}),

		settings.New(func(cfg *settings.Config) {
			cfg.Groups = []settings.Definition{settings.Define[appsettings.General]()}
		}),

		apitoken.New(),

		honeypot.New(),

		insight.New(func(cfg *insight.Config) {
			cfg.Gate = insight.Ability(permission.Can[models.User](models.PermissionInsightView))
			// The debugbar's toolbar reads its data from /_debugbar.
			cfg.IgnorePaths = append(cfg.IgnorePaths, "/_debugbar/*")
		}),

		// The debug toolbar at the bottom of each page, on while APP_DEBUG is
		// true outside production.
		debugbar.New(),

		backup.New(),

		sitemap.New(func(cfg *sitemap.Config) {
			cfg.Sources = []sitemap.Source{sitemap.Paths("/", "/login", "/register")}
		}),
	}
}

// share returns the props every page receives. See CONTRACT.md.
func share(r *web.Request) (inertia.Props, error) {
	general, err := settings.Get[appsettings.General](r)
	if err != nil {
		return nil, err
	}

	user, err := present.CurrentUser(r)
	if err != nil {
		return nil, err
	}

	roles, permissions := []string{}, []string{}
	if current := models.CurrentUser(r); current != nil {
		if roles, permissions, err = present.Access(r, current); err != nil {
			return nil, err
		}
	}

	var announcement any
	if general.Announcement != "" {
		announcement = general.Announcement
	}

	return inertia.Props{
		"name":               general.SiteName,
		"auth.user":          user,
		"auth.roles":         roles,
		"auth.permissions":   permissions,
		"auth.impersonating": impersonate.IsImpersonating(r),
		"features": map[string]any{
			"registration": general.RegistrationEnabled,
			"announcement": announcement,
		},
		"status": r.Session().Get("status"),
	}, nil
}
