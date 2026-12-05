package repositories

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type UserRepository interface {
	Repository[models.User]
	FindByEmail(ctx context.Context, email string) (models.User, error)
	HasTrashedEmail(ctx context.Context, email string) (bool, error)
	CreateWithRoles(ctx context.Context, user *models.User, roleIDs []int64) error
	UpdateWithRoles(ctx context.Context, user *models.User, values db.Values, roleIDs []int64) error
	AssignRole(ctx context.Context, user *models.User, role models.Role) error
	SyncRoles(ctx context.Context, user *models.User, roleIDs []int64) error
	Access(ctx context.Context, user *models.User) (Access, error)
	PermissionNames(ctx context.Context, user *models.User) ([]string, error)
}

// Access is what a user may do: a super-admin may do anything, like Spatie's Gate::before recipe, and
// everyone else holds Permissions, granted directly or through a role.
type Access struct {
	SuperAdmin  bool
	Permissions []string
}

func (a Access) Can(permission string) bool {
	return a.SuperAdmin || slices.Contains(a.Permissions, permission)
}

type users struct {
	CRUD[models.User]
}

func NewUsers() UserRepository {
	return users{CRUD[models.User]{
		With:        []string{"roles"},
		Sorts:       []string{"id", "name", "email", "created_at", "updated_at"},
		SoftDeletes: true,
		Filters: map[string]Filter[models.User]{
			"name":   Partial[models.User]("name"),
			"email":  Partial[models.User]("email"),
			"search": searchUsers,
			"role":   withRole,
		},
	}}
}

func (u users) FindByEmail(ctx context.Context, email string) (models.User, error) {
	return u.Query().WhereEq("email", email).First(ctx)
}

// HasTrashedEmail reports whether a soft-deleted user still reserves email, so two records never claim
// one identity.
func (u users) HasTrashedEmail(ctx context.Context, email string) (bool, error) {
	return model.Query[models.User]().WhereNotNull("deleted_at").WhereEq("email", email).Exists(ctx)
}

func (u users) CreateWithRoles(ctx context.Context, user *models.User, roleIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, user); err != nil {
			return err
		}

		if _, err := model.Sync(ctx, user, "roles", roleIDs); err != nil {
			return err
		}

		attributes, err := attributesOf(user)
		if err != nil {
			return err
		}

		if attributes["roles"], err = roleNamesOf(ctx, user); err != nil {
			return err
		}

		return record(ctx, "created", user, map[string]any{"attributes": attributes})
	})
}

func (u users) UpdateWithRoles(ctx context.Context, user *models.User, values db.Values, roleIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		before, err := attributesOf(user)
		if err != nil {
			return err
		}

		rolesBefore, err := roleNamesOf(ctx, user)
		if err != nil {
			return err
		}

		if err := u.SyncRoles(ctx, user, roleIDs); err != nil {
			return err
		}

		if err := model.Update(ctx, user, values); err != nil {
			return err
		}

		after, err := attributesOf(user)
		if err != nil {
			return err
		}

		old, changed := changes(before, after)
		old["roles"] = rolesBefore
		if changed["roles"], err = roleNamesOf(ctx, user); err != nil {
			return err
		}

		return record(ctx, "updated", user, map[string]any{"old": old, "attributes": changed})
	})
}

func (u users) AssignRole(ctx context.Context, user *models.User, role models.Role) error {
	held, err := model.Related[models.Role](user, "roles").WhereEq("id", role.ID).Exists(ctx)
	if err != nil || held {
		return err
	}

	return model.Attach(ctx, user, "roles", role.ID)
}

// SyncRoles refuses to take the role away from the last active super-admin.
func (u users) SyncRoles(ctx context.Context, user *models.User, roleIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		keepsSuperAdmin, err := model.Query[models.Role]().WhereIn("id", roleIDs).WhereEq("name", models.SuperAdmin).Exists(ctx)
		if err != nil {
			return err
		}

		if !keepsSuperAdmin {
			refusal := fmt.Sprintf("That would remove the last %s. Give another user the role first.", models.SuperAdmin)
			if err := guardSuperAdmins(ctx, []int64{user.ID}, refusal); err != nil {
				return err
			}
		}

		_, err = model.Sync(ctx, user, "roles", roleIDs)

		return err
	})
}

func (u users) Access(ctx context.Context, user *models.User) (Access, error) {
	roles, err := model.Related[models.Role](user, "roles").With("permissions").Get(ctx)
	if err != nil {
		return Access{}, err
	}

	if slices.ContainsFunc(roles, func(role models.Role) bool { return role.Name == models.SuperAdmin }) {
		all, err := model.Query[models.Permission]().OrderBy("name").Pluck[string](ctx, "name")

		return Access{SuperAdmin: true, Permissions: all}, err
	}

	direct, err := model.Related[models.Permission](user, "permissions").Pluck[string](ctx, "name")
	if err != nil {
		return Access{}, err
	}

	names := append([]string{}, direct...)
	for _, role := range roles {
		names = append(names, permissionNames(role.Permissions)...)
	}

	slices.Sort(names)

	return Access{Permissions: slices.Compact(names)}, nil
}

// PermissionNames is Spatie's getAllPermissions: a permission granted directly counts as much as one held
// through a role, and a super-admin holds every permission, including ones created after seeding.
func (u users) PermissionNames(ctx context.Context, user *models.User) ([]string, error) {
	access, err := u.Access(ctx, user)

	return access.Permissions, err
}

func (u users) Delete(ctx context.Context, id any) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		user, err := u.Find(ctx, id)
		if err != nil {
			return err
		}

		if err := guardDeleting(ctx, []int64{user.ID}); err != nil {
			return err
		}

		return u.CRUD.Delete(ctx, id)
	})
}

func (u users) DeleteMany(ctx context.Context, ids []int64) (int64, error) {
	var deleted int64

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := guardDeleting(ctx, ids); err != nil {
			return err
		}

		var err error
		deleted, err = u.CRUD.DeleteMany(ctx, ids)

		return err
	})

	return deleted, err
}

// guardDeleting blocks the two ways to lock everyone out: deleting yourself, or deleting the last super-admin.
func guardDeleting(ctx context.Context, ids []int64) error {
	if current, ok := signedInUserID(ctx); ok && slices.Contains(ids, current) {
		return UserMessageError{Message: "You cannot delete your own account."}
	}

	refusal := fmt.Sprintf("That would delete the last %s. Assign the role to another user first.", models.SuperAdmin)

	return guardSuperAdmins(ctx, ids, refusal)
}

// guardSuperAdmins refuses when no active super-admin would remain without the users in leaving. It locks
// the super-admin role's row first, so concurrent deletes and demotions take turns and each one counts
// what the one before it committed...
func guardSuperAdmins(ctx context.Context, leaving []int64, refusal string) error {
	superAdmin, err := model.Query[models.Role]().WhereEq("name", models.SuperAdmin).LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	holders, err := model.Query[models.User]().
		WhereNull("deleted_at").
		WhereHas("roles", func(q *model.Builder[models.Role]) *model.Builder[models.Role] {
			return q.WhereEq("id", superAdmin.ID)
		}).
		Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	if len(holders) == 0 {
		return nil
	}

	remaining := slices.DeleteFunc(holders, func(id int64) bool { return slices.Contains(leaving, id) })
	if len(remaining) == 0 {
		return UserMessageError{Message: refusal}
	}

	return nil
}

func roleNamesOf(ctx context.Context, user *models.User) ([]string, error) {
	return model.Related[models.Role](user, "roles").OrderBy("name").Pluck[string](ctx, "name")
}

func searchUsers(q *model.Builder[models.User], value string) *model.Builder[models.User] {
	return q.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
		return q.WhereLike("name", "%"+value+"%", false).OrWhereLike("email", "%"+value+"%", false)
	})
}

func withRole(q *model.Builder[models.User], value string) *model.Builder[models.User] {
	return q.WhereHas("roles", func(q *model.Builder[models.Role]) *model.Builder[models.Role] {
		return q.WhereEq("name", value)
	})
}

// AuthUsers keeps soft-deleted users out of logins, sessions, password resets, and email verification.
type AuthUsers struct {
	auth.ModelUsers[models.User]
}

func (AuthUsers) Find(ctx context.Context, id string) (*models.User, error) {
	user, err := model.Query[models.User]().WhereNull("deleted_at").Find(ctx, id)

	return auth.Found(&user, err)
}

func (AuthUsers) FindForLogin(ctx context.Context, email string) (*models.User, error) {
	user, err := model.Query[models.User]().WhereNull("deleted_at").WhereEq("email", email).First(ctx)

	return auth.Found(&user, err)
}
