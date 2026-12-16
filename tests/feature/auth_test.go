package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("welcome").AssertProp("canRegister", true)
}

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("auth/login").AssertProp("canResetPassword", true)
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := tests.User(client)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK().AssertInertia("dashboard")

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := tests.User(client)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestNewUsersCanRegister(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")

	client.Post("/register", url.Values{
		"name":                  {"Taylor"},
		"email":                 {"Taylor@Example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", map[string]any{"email": "taylor@example.com"})
	client.Get("/dashboard").AssertRedirect("/verify-email")
}

func TestRegistrationCanBeTurnedOff(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client)

	client.ActingAs(&admin).Put("/admin/settings", url.Values{
		"site_name":            {"Acme"},
		"registration_enabled": {"false"},
	}).AssertRedirectContains("")

	client.Post("/logout", nil)
	client.Get("/register").AssertNotFound()
	client.Get("/login").AssertProp("canRegister", false)
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := tests.User(client)

	client.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirectContains("")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	link, _ := url.Parse(sent[0].Mailable.URL)
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get("/reset-password/" + token + "?email=" + url.QueryEscape(user.Email)).
		AssertOK().
		AssertInertia("auth/reset-password")

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).
		AssertAuthenticatedAs(&user)
}

func TestUnverifiedUsersAreAskedToVerify(t *testing.T) {
	client := tests.New(t)
	client.Seed("roles")
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/verify-email")
	client.ActingAs(&user).Get("/verify-email").AssertOK().AssertInertia("auth/verify-email")
}

func TestSharedPropsDescribeTheUser(t *testing.T) {
	client := tests.New(t)
	admin := tests.Admin(client)

	client.ActingAs(&admin).Get("/dashboard").
		AssertOK().
		AssertProp("auth.user.email", admin.Email).
		AssertProp("auth.roles", []string{models.RoleSuperAdmin}).
		AssertProp("auth.impersonating", false).
		AssertProp("features.registration", true)
}
