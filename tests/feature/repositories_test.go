package feature_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/repositories"
	"app/services"
	"app/tests"
)

func TestListFiltersSortsAndPagesIntoTheEnvelope(t *testing.T) {
	client := tests.New(t)
	createRoles(t, client, "editor", "author", "viewer", "auditor")
	roles := services.From(client.Context()).Roles

	first, err := roles.List(client.Context(), repositories.ListQuery{
		Filter:  map[string]string{"name": "or"},
		Sort:    "-name",
		PerPage: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := roleNames(first.Items); !slices.Equal(got, []string{"editor", "author"}) {
		t.Fatalf("page 1 holds %v", got)
	}
	if first.CurrentPage != 1 || first.TotalPage != 2 || first.PrevPage != nil || first.NextPage == nil || *first.NextPage != 2 {
		t.Fatalf("page 1 envelope is %+v", first)
	}

	second, err := roles.List(client.Context(), repositories.ListQuery{
		Filter:  map[string]string{"name": "or"},
		Sort:    "-name",
		Page:    2,
		PerPage: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := roleNames(second.Items); !slices.Equal(got, []string{"auditor"}) {
		t.Fatalf("page 2 holds %v", got)
	}
	if second.Items[0].OrderNo != 3 || second.PrevPage == nil || *second.PrevPage != 1 || second.NextPage != nil {
		t.Fatalf("page 2 envelope is %+v", second)
	}
}

func TestListDefaultsToTenPerPageInIDOrderAndSkipsBlankFilters(t *testing.T) {
	client := tests.New(t)
	created := createRoles(t, client, "k", "j", "i", "h", "g", "f", "e", "d", "c", "b", "a")

	page, err := services.From(client.Context()).Roles.List(client.Context(), repositories.ListQuery{
		Filter: map[string]string{"name": ""},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(page.Items) != 10 || page.TotalPage != 2 || page.PerPage != 10 {
		t.Fatalf("got %d items over %d pages of %d", len(page.Items), page.TotalPage, page.PerPage)
	}
	if page.Items[0].Item.ID != created[0].ID || page.Items[0].OrderNo != 1 {
		t.Fatalf("first row is %+v, want role %d numbered 1", page.Items[0], created[0].ID)
	}
}

func TestListRejectsFiltersAndSortsOutsideTheAllowList(t *testing.T) {
	client := tests.New(t)
	roles := services.From(client.Context()).Roles

	for _, query := range []repositories.ListQuery{
		{Filter: map[string]string{"guard_name": "web"}},
		{Sort: "-guard_name"},
	} {
		_, err := roles.List(client.Context(), query)

		var invalid repositories.InvalidQueryError
		if !errors.As(err, &invalid) || invalid.StatusCode() != http.StatusBadRequest {
			t.Fatalf("List(%+v) returned %v, want a 400 InvalidQueryError", query, err)
		}
	}
}

func TestPageEncodesEachRowsOrderNumberInsideTheItem(t *testing.T) {
	page := repositories.Page[models.Role]{
		Items:       []repositories.Row[models.Role]{{Item: models.Role{ID: 7, Name: "editor"}, OrderNo: 11}},
		PrevPage:    new(1),
		CurrentPage: 2,
		TotalPage:   2,
		PerPage:     10,
	}

	encoded, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}

	var decoded struct {
		Items []struct {
			ID      int64  `json:"id"`
			Name    string `json:"name"`
			OrderNo int    `json:"order_no"`
		} `json:"items"`
		PrevPage *int `json:"prev_page"`
		NextPage *int `json:"next_page"`
	}
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}

	item := decoded.Items[0]
	if item.ID != 7 || item.Name != "editor" || item.OrderNo != 11 {
		t.Fatalf("item decoded as %+v from %s", item, encoded)
	}
	if decoded.PrevPage == nil || *decoded.PrevPage != 1 || decoded.NextPage != nil {
		t.Fatalf("page links decoded as prev=%v next=%v from %s", decoded.PrevPage, decoded.NextPage, encoded)
	}
}

func TestDeleteManyDeletesOnlyTheGivenIDs(t *testing.T) {
	client := tests.New(t)
	created := createRoles(t, client, "a", "b", "c")

	deleted, err := services.From(client.Context()).Roles.DeleteMany(client.Context(), []int64{created[0].ID, created[2].ID})
	if err != nil {
		t.Fatal(err)
	}

	if deleted != 2 {
		t.Fatalf("deleted %d roles, want 2", deleted)
	}
	client.AssertDatabaseMissing("roles", db.Values{"name": "a"})
	client.AssertDatabaseHas("roles", db.Values{"name": "b"})
	client.AssertDatabaseMissing("roles", db.Values{"name": "c"})
}

func TestUsersListFiltersByRoleNameWithRolesLoaded(t *testing.T) {
	client := tests.New(t)
	editor := client.Create(factories.User)
	client.Create(factories.User)
	assignRole(t, client, &editor, "editor")

	page, err := services.From(client.Context()).Users.List(client.Context(), repositories.ListQuery{
		Filter: map[string]string{"role": "editor"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(page.Items) != 1 || page.Items[0].Item.ID != editor.ID {
		t.Fatalf("got %+v, want only user %d", page.Items, editor.ID)
	}
	if roles := page.Items[0].Item.Roles; len(roles) != 1 || roles[0].Name != "editor" {
		t.Fatalf("loaded roles %+v, want [editor]", roles)
	}
}

func createRoles(t *testing.T, client *laraveltest.Client, names ...string) []models.Role {
	t.Helper()

	roles := make([]models.Role, len(names))
	for i, name := range names {
		roles[i] = models.Role{Name: name}
		if err := services.From(client.Context()).Roles.Create(client.Context(), &roles[i]); err != nil {
			t.Fatal(err)
		}
	}

	return roles
}

func roleNames(rows []repositories.Row[models.Role]) []string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.Item.Name
	}

	return names
}

func TestScopeKeepsRowsOutsideItFromEveryRead(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	public := repositories.CRUD[models.Setting, int64]{
		Sorts: []string{"id"},
		Scope: func(ctx context.Context, q *model.Builder[models.Setting]) *model.Builder[models.Setting] {
			return q.WhereLike("key", "public.%", false)
		},
	}

	shown, hidden := models.Setting{Key: "public.name"}, models.Setting{Key: "secret.token"}
	for _, setting := range []*models.Setting{&shown, &hidden} {
		if err := public.Create(ctx, setting); err != nil {
			t.Fatal(err)
		}
	}

	page, err := public.List(ctx, repositories.ListQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].Item.Key != "public.name" {
		t.Fatalf("listed %v, want only public.name", page.Items)
	}
	if count, err := public.Count(ctx); err != nil || count != 1 {
		t.Fatalf("counted %d (%v), want 1", count, err)
	}
	if _, err := public.Find(ctx, hidden.ID); !db.IsNotFound(err) {
		t.Fatalf("finding the hidden setting returned %v, want not found", err)
	}

	deleted, err := public.DeleteMany(ctx, []int64{shown.ID, hidden.ID})
	if err != nil || deleted != 1 {
		t.Fatalf("deleted %d (%v), want 1", deleted, err)
	}
	client.AssertModelExists(&hidden)
}
