package apitokens

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

type NewToken struct {
	Name      string   `json:"name"`
	Abilities []string `json:"abilities"`
}

// Rules lets a token hold only permissions its user holds, so a token never grants more than its owner has.
func (f *NewToken) Rules(r *web.Request) (validation.Rules, error) {
	access, err := policies.AccessOf(r, models.CurrentUser(r).ID)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Abilities, rule.Max(500), rule.Each(rule.In(access.Permissions...).Message("You don't hold this permission."))),
	), nil
}

func Index(r *web.Request) *web.Response {
	tokens, err := services.From(r).Tokens.Mine(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("settings/ApiTokens", inertia.Props{"tokens": tokens})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	if err != nil {
		return web.Fail(err)
	}

	abilities := form.Abilities
	if abilities == nil {
		abilities = []string{}
	}

	plain, err := services.From(r).Tokens.Issue(r, models.CurrentUser(r), form.Name, abilities)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "token", plain)
	inertia.Flash(r, "status", "Token created. Copy it now; it won't be shown again.")

	return web.RedirectRoute("api-tokens.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := services.From(r).Tokens.Revoke(r, r.PathValue("token")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Token revoked.")

	return web.RedirectRoute("api-tokens.index")
}
