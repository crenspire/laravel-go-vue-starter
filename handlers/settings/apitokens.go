package settings

import (
	"strconv"

	"github.com/crenspire/laravel-go-apitoken"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CreateToken struct {
	Name      string   `json:"name"`
	Abilities []string `json:"abilities"`
}

func (f *CreateToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Abilities, rule.Required, rule.Each(rule.In(models.TokenAbilities...))),
	)
}

type apiToken struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	Abilities  []string `json:"abilities"`
	LastUsedAt any      `json:"last_used_at"`
	ExpiresAt  any      `json:"expires_at"`
	CreatedAt  any      `json:"created_at"`
}

func APITokens(r *web.Request) *web.Response {
	tokens, err := apitoken.Tokens(r, r.User[models.User]())
	if err != nil {
		return web.Fail(err)
	}

	list := make([]apiToken, 0, len(tokens))
	for _, t := range tokens {
		list = append(list, apiToken{
			ID:         t.ID,
			Name:       t.Name,
			Abilities:  t.Abilities.V,
			LastUsedAt: t.LastUsedAt,
			ExpiresAt:  t.ExpiresAt,
			CreatedAt:  t.CreatedAt,
		})
	}

	return inertia.Render("settings/api-tokens", inertia.Props{
		"tokens":    list,
		"abilities": models.TokenAbilities,
	})
}

// StoreAPIToken creates a token and flashes its plain text, which the page shows once.
func StoreAPIToken(r *web.Request) *web.Response {
	form, err := r.Validate[CreateToken]()
	if err != nil {
		return web.Fail(err)
	}

	token, err := apitoken.Create(r, r.User[models.User](), form.Name, form.Abilities...)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "token", token.PlainText)

	return web.Back()
}

func DestroyAPIToken(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}
	revoked, err := apitoken.Revoke(r, r.User[models.User](), id)
	if err != nil {
		return web.Fail(err)
	}
	if !revoked {
		return web.Abort(404)
	}

	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Token deleted."})

	return web.Back()
}
