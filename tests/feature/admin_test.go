package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"github.com/crenspire/laravel-go-permission"

	"app/models"
	"app/tests"
)

func TestGuestsAndUsersCantEnterTheAdminArea(t *testing.T) {
	client := tests.New(t)
	user := tests.User(client)

	client.Get("/admin").AssertRedirect("/login")
	client.ActingAs(&user).Get("/admin").AssertForbidden()
	client.ActingAs(&user).Get("/admin/users").AssertForbidden()
}

func TestAdminsSeeTheDashboard(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client)

	client.ActingAs(&admin).Get("/admin").AssertOK().AssertInertia("admin/dashboard").AssertProp("counts.users", 1)
}

func TestTheAdminRoleCantManageBackups(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client, models.RoleAdmin)

	client.ActingAs(&admin).Get("/admin/users").AssertOK()
	client.ActingAs(&admin).Get("/admin/backups").AssertForbidden()
}

func TestAdminsListAndSearchUsers(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client)
	tests.User(client, func(u *models.User) { u.Name = "Grace Hopper" })

	client.ActingAs(&admin).Get("/admin/users?search=grace").
		AssertOK().
		AssertInertia("admin/users/index").
		AssertProp("users.total", 1).
		AssertProp("users.data.0.name", "Grace Hopper").
		AssertProp("users.data.0.roles", []string{models.RoleUser})
}

func TestAdminsCreateUpdateAndDeleteUsers(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client)

	client.ActingAs(&admin).Post("/admin/users", url.Values{
		"name":                  {"Ada"},
		"email":                 {"ada@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
		"roles[]":               {models.RoleAdmin},
		"verified":              {"true"},
	}).AssertRedirect("/admin/users")
	client.AssertDatabaseHas("users", map[string]any{"email": "ada@example.com"})

	page := client.ActingAs(&admin).Get("/admin/users?search=ada").AssertProp("users.data.0.roles", []string{models.RoleAdmin})
	ada := struct{ ID int64 }{ID: page.Prop[int64]("users.data.0.id")}

	client.ActingAs(&admin).Put(fmt.Sprintf("/admin/users/%d", ada.ID), url.Values{
		"name":     {"Ada Lovelace"},
		"email":    {"ada@example.com"},
		"roles[]":  {models.RoleUser},
		"verified": {"true"},
	}).AssertRedirect("/admin/users")
	client.AssertDatabaseHas("users", map[string]any{"id": ada.ID, "name": "Ada Lovelace"})

	client.ActingAs(&admin).Delete(fmt.Sprintf("/admin/users/%d", ada.ID)).AssertRedirectContains("")
	client.AssertDatabaseMissing("users", map[string]any{"id": ada.ID})
}

func TestAdminsCantDeleteThemselves(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client)

	client.ActingAs(&admin).Delete(fmt.Sprintf("/admin/users/%d", admin.ID)).AssertForbidden()
}

func TestAdminsManageRolesAndPermissions(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client)

	client.ActingAs(&admin).Post("/admin/permissions", url.Values{"name": {"posts.publish"}}).AssertRedirectContains("")
	client.ActingAs(&admin).Post("/admin/roles", url.Values{
		"name":          {"editor"},
		"permissions[]": {"posts.publish"},
	}).AssertRedirect("/admin/roles")

	names, err := permission.RolePermissions(client.Context(), "editor")
	if err != nil || len(names) != 1 || names[0] != "posts.publish" {
		t.Fatalf("editor permissions = %v, %v", names, err)
	}

	client.ActingAs(&admin).Get("/admin/roles").AssertOK().AssertInertia("admin/roles/index")
	client.ActingAs(&admin).Get("/admin/permissions").AssertOK().AssertInertia("admin/permissions/index")
}

func TestTheActivityLogRecordsUserChanges(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client)

	client.ActingAs(&admin).Patch("/settings/profile", url.Values{"name": {"Renamed"}, "email": {admin.Email}})

	client.ActingAs(&admin).Get("/admin/activity").
		AssertOK().
		AssertInertia("admin/activity/index").
		AssertProp("activities.data.0.event", "updated").
		AssertProp("activities.data.0.causer.name", "Renamed")
}

func TestAdminsCanImpersonateAndLeave(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client)
	user := tests.User(client)

	client.Post("/login", url.Values{"email": {admin.Email}, "password": {"password"}}).AssertAuthenticatedAs(&admin)

	client.Post(fmt.Sprintf("/admin/users/%d/impersonate", user.ID), nil).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
	client.Get("/dashboard").AssertProp("auth.impersonating", true)

	client.Delete("/impersonate").AssertRedirect("/admin/users").AssertAuthenticatedAs(&admin)
}

func TestAdminSettingsAreSaved(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client)

	client.ActingAs(&admin).Put("/admin/settings", url.Values{
		"site_name":            {"Acme"},
		"registration_enabled": {"true"},
		"announcement":         {"Maintenance tonight"},
	}).AssertRedirectContains("")

	client.ActingAs(&admin).Get("/admin/settings").
		AssertProp("settings.site_name", "Acme").
		AssertProp("settings.announcement", "Maintenance tonight")
	client.ActingAs(&admin).Get("/dashboard").
		AssertProp("name", "Acme").
		AssertProp("features.announcement", "Maintenance tonight")
}
