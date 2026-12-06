package me

import (
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Show is the API client's own user and what its token may do.
func Show(r *web.Request) *web.Response {
	token, _ := policies.TokenOf(r)

	return web.JSON(map[string]any{"user": models.CurrentUser(r), "abilities": token.Abilities.V})
}
