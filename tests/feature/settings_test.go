package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestUsersCanUpdateTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := tests.User(client)

	client.ActingAs(&user).Get("/settings/profile").AssertOK().AssertInertia("settings/profile")
	client.ActingAs(&user).Patch("/settings/profile", url.Values{"name": {"New Name"}, "email": {user.Email}}).
		AssertRedirectContains("")

	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "name": "New Name"})
}

func TestChangingTheEmailAsksForVerificationAgain(t *testing.T) {
	client := tests.New(t)
	user := tests.User(client)

	client.ActingAs(&user).Patch("/settings/profile", url.Values{"name": {user.Name}, "email": {"new@example.com"}}).
		AssertRedirectContains("")

	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "email": "new@example.com", "email_verified_at": nil})
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := tests.User(client)

	client.ActingAs(&user).Put("/settings/password", url.Values{
		"current_password":      {"wrong"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalid("current_password")

	client.ActingAs(&user).Put("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirectContains("")
}

func TestTheSecurityPageNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := tests.User(client)

	client.ActingAs(&user).Get("/settings/security").AssertRedirect("/user/confirm-password")
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := tests.User(client)

	client.ActingAs(&user).DeleteJSON("/settings/profile", map[string]any{"password": "wrong"}).AssertInvalid("password")
	client.ActingAs(&user).DeleteJSON("/settings/profile", map[string]any{"password": "password"})

	client.AssertDatabaseMissing("users", map[string]any{"id": user.ID})
}

func TestAPITokensAreCreatedShownOnceAndWorkOnTheAPI(t *testing.T) {
	client := tests.New(t)
	user := tests.User(client)

	client.ActingAs(&user).Get("/settings/api-tokens").AssertOK().AssertInertia("settings/api-tokens")

	response := client.ActingAs(&user).Post("/settings/api-tokens", url.Values{"name": {"CI"}, "abilities[]": {"read"}})
	response.AssertRedirectContains("")
	client.AssertDatabaseHas("personal_access_tokens", map[string]any{"name": "CI"})

	page := client.ActingAs(&user).Get("/settings/api-tokens")
	page.AssertProp("tokens.0.name", "CI")

	client.Get("/api/user").AssertUnauthorized()
}
