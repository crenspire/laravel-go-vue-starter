package tests

import (
	"testing"

	"github.com/crenspire/laravel-go-permission"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"DATABASE_URL":         "sqlite::memory:",
			"FEATURE_STORE":        "memory",
			"HONEYPOT_SECONDS":     "0",
			"INERTIA_SSR":          "false",
			"DEBUGBAR_ENABLED":     "false",
			"INSIGHT_ENABLED":      "false",
			"MAIL_MAILER":          "log",
			"MEDIA_DISK":           "public",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// User creates a verified user with the user role.
func User(client *laraveltest.Client, configure ...func(*models.User)) models.User {
	client.Seed("roles")
	user := client.Create(factories.User, configure...)
	if err := permission.AssignRole(client.Context(), &user, models.RoleUser); err != nil {
		panic(err)
	}

	return user
}

// Admin creates a verified user with the given role, the super admin role by default.
func Admin(client *laraveltest.Client, role ...string) models.User {
	client.Seed("roles")
	name := models.RoleSuperAdmin
	if len(role) > 0 {
		name = role[0]
	}
	user := client.Create(factories.User)
	if err := permission.AssignRole(client.Context(), &user, name); err != nil {
		panic(err)
	}

	return user
}
