package routes

import (
	"net/http"

	"github.com/crenspire/laravel-go-honeypot"
	"github.com/crenspire/laravel-go-impersonate"
	"github.com/crenspire/laravel-go-permission"
	"github.com/crenspire/laravel-go-twofactor"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/dashboard"
	"app/handlers/passwords"
	"app/handlers/registration"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/verification"
	"app/handlers/welcome"
	"app/models"
)

// can lets through users who hold one of the permissions.
func can(permissions ...string) web.Middleware {
	return permission.RequirePermission[models.User]{Permissions: permissions}
}

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	// Pages for guests. The honeypot turns away bots that fill in the forms.
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Get("/register", registration.Create).Name("register")
		route.Get("/forgot-password", passwords.ShowForgotPassword).Name("password.request")
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword)

		route.Middleware(honeypot.ProtectAgainstSpam{}).Group(func(route *routing.Router) {
			route.Post("/login", sessions.Store)
			route.Post("/register", registration.Store)
			route.Post("/forgot-password", passwords.SendResetLink).
				Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset"))
		})
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Delete("/impersonate", admin.LeaveImpersonation).Name("impersonate.leave")

		route.Get("/verify-email", verification.Notice).Name("verification.notice")
		route.Post("/verify-email", verification.Resend).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/verify-email/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Middleware(auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
			route.Get("/dashboard", dashboard.Show).Name("dashboard")

			route.Redirect("/settings", "/settings/profile")
			route.Get("/settings/profile", settings.Profile).Name("profile.edit")
			route.Patch("/settings/profile", settings.UpdateProfileInfo)
			route.Post("/settings/avatar", settings.UpdateAvatar)
			route.Delete("/settings/avatar", settings.DestroyAvatar)
			route.Get("/settings/appearance", settings.Appearance)
			route.Get("/settings/api-tokens", settings.APITokens)
			route.Post("/settings/api-tokens", settings.StoreAPIToken)
			route.Delete("/settings/api-tokens/{id}", settings.DestroyAPIToken)

			route.Get("/settings/security", settings.Security).Middleware(twofactor.RequirePassword{})

			// Only the account's owner may change its password or delete it, not an
			// administrator who is impersonating them.
			route.Middleware(impersonate.ProtectFromImpersonation{}).Group(func(route *routing.Router) {
				route.Delete("/settings/profile", settings.DestroyAccount)
				route.Put("/settings/password", settings.UpdatePasswordInfo)
				route.Post("/settings/other-devices", settings.LogoutOtherDevices)
			})

			route.Prefix("/admin").Middleware(can(models.PermissionAdminAccess)).Group(func(route *routing.Router) {
				route.Get("/", admin.Dashboard).Name("admin.dashboard")

				route.Get("/users", admin.Users).Middleware(can(models.PermissionUsersView))
				route.Get("/users/create", admin.CreateUser).Middleware(can(models.PermissionUsersCreate))
				route.Post("/users", admin.StoreUser).Middleware(can(models.PermissionUsersCreate))
				route.Get("/users/{id}/edit", admin.EditUser).Middleware(can(models.PermissionUsersUpdate))
				route.Put("/users/{id}", admin.UpdateUser).Middleware(can(models.PermissionUsersUpdate))
				route.Delete("/users/{id}", admin.DestroyUser).Middleware(can(models.PermissionUsersDelete))
				route.Post("/users/{id}/impersonate", admin.Impersonate).Middleware(can(models.PermissionUsersImpersonate))

				route.Middleware(can(models.PermissionRolesManage)).Group(func(route *routing.Router) {
					route.Get("/roles", admin.Roles)
					route.Get("/roles/create", admin.CreateRole)
					route.Post("/roles", admin.StoreRole)
					route.Get("/roles/{id}/edit", admin.EditRole)
					route.Put("/roles/{id}", admin.UpdateRole)
					route.Delete("/roles/{id}", admin.DestroyRole)

					route.Get("/permissions", admin.Permissions)
					route.Post("/permissions", admin.StorePermission)
					route.Delete("/permissions/{id}", admin.DestroyPermission)
				})

				route.Get("/activity", admin.Activity).Middleware(can(models.PermissionActivityView))

				route.Get("/settings", admin.Settings).Middleware(can(models.PermissionSettingsManage))
				route.Put("/settings", admin.UpdateSettings).Middleware(can(models.PermissionSettingsManage))

				route.Get("/backups", admin.Backups).Middleware(can(models.PermissionBackupsManage))
				route.Post("/backups", admin.RunBackup).Middleware(can(models.PermissionBackupsManage))
			})
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
