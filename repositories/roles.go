package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type RoleRepository interface {
	Repository[models.Role, int64]
	Options(ctx context.Context) ([]models.Role, error)
	FindOrCreate(ctx context.Context, name string) (models.Role, error)
	CreateWithPermissions(ctx context.Context, role *models.Role, permissionIDs []int64) error
	UpdateWithPermissions(ctx context.Context, role *models.Role, values db.Values, permissionIDs []int64) error
	SyncPermissions(ctx context.Context, role *models.Role, permissionIDs []int64) error
}

var errSuperAdminRole = UserMessageError{Message: "The super-admin role holds every permission and cannot be changed or deleted."}

type roles struct {
	CRUD[models.Role, int64]
}

func NewRoles() RoleRepository {
	return roles{CRUD[models.Role, int64]{
		With:  []string{"permissions"},
		Sorts: []string{"id", "name", "created_at", "updated_at"},
		Filters: map[string]Filter[models.Role]{
			"name":   Partial[models.Role]("name"),
			"search": Partial[models.Role]("name"),
		},
	}}
}

func (r roles) Options(ctx context.Context) ([]models.Role, error) {
	return model.Query[models.Role]().OrderBy("name").Get(ctx)
}

func (r roles) FindOrCreate(ctx context.Context, name string) (models.Role, error) {
	role, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": name}, nil)

	return role, err
}

func (r roles) CreateWithPermissions(ctx context.Context, role *models.Role, permissionIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, role); err != nil {
			return err
		}

		if err := r.SyncPermissions(ctx, role, permissionIDs); err != nil {
			return err
		}

		attributes, err := attributesOf(role)
		if err != nil {
			return err
		}
		attributes["permissions"] = permissionNames(role.Permissions)

		return record(ctx, "created", role, map[string]any{"attributes": attributes})
	})
}

// UpdateWithPermissions always records the permission set, changed or not: who can do what is the
// most valuable thing in the audit trail.
func (r roles) UpdateWithPermissions(ctx context.Context, role *models.Role, values db.Values, permissionIDs []int64) error {
	if role.Name == models.SuperAdmin {
		return errSuperAdminRole
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Load(ctx, role, "permissions"); err != nil {
			return err
		}
		permissionsBefore := permissionNames(role.Permissions)

		before, err := attributesOf(role)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, role, values); err != nil {
			return err
		}

		if err := r.SyncPermissions(ctx, role, permissionIDs); err != nil {
			return err
		}

		after, err := attributesOf(role)
		if err != nil {
			return err
		}

		old, changed := changes(before, after)
		old["permissions"] = permissionsBefore
		changed["permissions"] = permissionNames(role.Permissions)

		return record(ctx, "updated", role, map[string]any{"old": old, "attributes": changed})
	})
}

func (r roles) SyncPermissions(ctx context.Context, role *models.Role, permissionIDs []int64) error {
	if _, err := model.Sync(ctx, role, "permissions", permissionIDs); err != nil {
		return err
	}

	return model.Load(ctx, role, "permissions")
}

func (r roles) Delete(ctx context.Context, id any) error {
	role, err := r.Find(ctx, id)
	if err != nil {
		return err
	}
	if role.Name == models.SuperAdmin {
		return errSuperAdminRole
	}

	return r.CRUD.Delete(ctx, id)
}

func (r roles) DeleteMany(ctx context.Context, ids []int64) (int64, error) {
	protected, err := r.Query(ctx).WhereIn("id", ids).WhereEq("name", models.SuperAdmin).Exists(ctx)
	if err != nil {
		return 0, err
	}
	if protected {
		return 0, errSuperAdminRole
	}

	return r.CRUD.DeleteMany(ctx, ids)
}

func permissionNames(permissions []models.Permission) []string {
	names := make([]string, len(permissions))
	for i, permission := range permissions {
		names[i] = permission.Name
	}

	return names
}
