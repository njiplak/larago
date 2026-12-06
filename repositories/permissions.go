package repositories

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/modules"
)

type PermissionRepository interface {
	Repository[models.Permission, int64]
	FindOrCreate(ctx context.Context, name string) (models.Permission, error)
	Grouped(ctx context.Context) ([]PermissionGroup, error)
}

// PermissionGroup holds one module's permissions, the module being the part of "role.view" before the dot.
type PermissionGroup struct {
	Module      string              `json:"module"`
	Permissions []models.Permission `json:"permissions"`
}

type permissions struct {
	CRUD[models.Permission, int64]
}

func NewPermissions() PermissionRepository {
	return permissions{CRUD[models.Permission, int64]{
		Sorts: []string{"id", "name", "created_at", "updated_at"},
		Filters: map[string]Filter[models.Permission]{
			"name":   Partial[models.Permission]("name"),
			"search": Partial[models.Permission]("name"),
		},
	}}
}

func (p permissions) FindOrCreate(ctx context.Context, name string) (models.Permission, error) {
	permission, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"name": name}, nil)

	return permission, err
}

func (p permissions) Grouped(ctx context.Context) ([]PermissionGroup, error) {
	all, err := p.Query(ctx).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	groups := []PermissionGroup{}
	positions := map[string]int{}
	for _, permission := range all {
		module, _, _ := strings.Cut(permission.Name, ".")

		position, ok := positions[module]
		if !ok {
			position = len(groups)
			positions[module] = position
			groups = append(groups, PermissionGroup{Module: module})
		}

		groups[position].Permissions = append(groups[position].Permissions, permission)
	}

	return groups, nil
}

func (p permissions) Update(ctx context.Context, permission *models.Permission, values db.Values) error {
	if modules.IsGuarded(permission.Name) {
		return guardedPermissionError(permission.Name)
	}

	return p.CRUD.Update(ctx, permission, values)
}

func (p permissions) Delete(ctx context.Context, id any) error {
	permission, err := p.Find(ctx, id)
	if err != nil {
		return err
	}
	if modules.IsGuarded(permission.Name) {
		return guardedPermissionError(permission.Name)
	}

	return p.CRUD.Delete(ctx, id)
}

func (p permissions) DeleteMany(ctx context.Context, ids []int64) (int64, error) {
	names, err := p.Query(ctx).WhereIn("id", ids).Pluck[string](ctx, "name")
	if err != nil {
		return 0, err
	}
	for _, name := range names {
		if modules.IsGuarded(name) {
			return 0, guardedPermissionError(name)
		}
	}

	return p.CRUD.DeleteMany(ctx, ids)
}

func guardedPermissionError(name string) UserMessageError {
	return UserMessageError{Message: fmt.Sprintf("The %s permission guards a route, so it cannot be renamed or deleted.", name)}
}
