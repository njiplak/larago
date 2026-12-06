package repositories

import (
	"cmp"
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/modules"
)

type UserRepository interface {
	Repository[models.User, int64]
	FindByEmail(ctx context.Context, email string) (models.User, error)
	HasTrashedEmail(ctx context.Context, email string) (bool, error)
	CreateWithRoles(ctx context.Context, user *models.User, roleIDs []int64) error
	Register(ctx context.Context, user *models.User, roleName string) error
	SuperAdmins(ctx context.Context) ([]models.User, error)
	DeleteAccount(ctx context.Context, user *models.User) error
	FromProvider(ctx context.Context, profile *social.Profile, signUp SocialSignUp) (user *models.User, created bool, err error)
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
	CRUD[models.User, int64]
}

func NewUsers() UserRepository {
	return users{CRUD[models.User, int64]{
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
	return u.Query(ctx).WhereEq("email", email).First(ctx)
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

// Register creates a user who signed themselves up, with the role named roleName when one exists. It never
// hands out super-admin, so a mistaken AUTH_DEFAULT_ROLE can't make every new sign-up an administrator.
func (u users) Register(ctx context.Context, user *models.User, roleName string) error {
	roleIDs := []int64{}
	if roleName != "" && roleName != models.SuperAdmin {
		var err error
		if roleIDs, err = model.Query[models.Role]().WhereEq("name", roleName).Pluck[int64](ctx, "id"); err != nil {
			return err
		}
	}

	return u.CreateWithRoles(ctx, user, roleIDs)
}

// SuperAdmins are the active users holding the super-admin role, who hear about new sign-ups.
func (u users) SuperAdmins(ctx context.Context) ([]models.User, error) {
	return u.Query(ctx).WhereHas("roles", func(q *model.Builder[models.Role]) *model.Builder[models.Role] {
		return q.WhereEq("name", models.SuperAdmin)
	}).Get(ctx)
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

	// A super-admin's list also names every module's permissions, so a module added since the rbac seeder
	// last ran shows its buttons to them as soon as its routes let them in...
	if slices.ContainsFunc(roles, func(role models.Role) bool { return role.Name == models.SuperAdmin }) {
		stored, err := model.Query[models.Permission]().Pluck[string](ctx, "name")
		all := append(stored, modules.AllPermissions()...)
		slices.Sort(all)

		return Access{SuperAdmin: true, Permissions: slices.Compact(all)}, err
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

// DeleteAccount is a user deleting themselves. Unlike Delete, which keeps admins from deleting their own
// account from the users screen, it only refuses when the user is the last super-admin. The account is
// soft-deleted like any other, so an admin can still restore it.
func (u users) DeleteAccount(ctx context.Context, user *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		refusal := fmt.Sprintf("You're the last %s. Give the role to another user before deleting your account.", models.SuperAdmin)
		if err := guardSuperAdmins(ctx, []int64{user.ID}, refusal); err != nil {
			return err
		}

		return u.CRUD.Delete(ctx, user.ID)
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

// SocialSignUp is whether someone new may create an account by logging in with a provider, and with which role.
type SocialSignUp struct {
	Allowed     bool
	DefaultRole string
}

// FromProvider finds or creates the user a provider vouches for. It looks the user up by their account at the
// provider first, then links an existing account by email, but only by an address the provider verified:
// an unverified one could belong to anyone. Linking an account whose email the app never verified replaces
// its password with an unusable one, so whoever set that password can't keep using it, and every session it
// made ends. A refusal is a UserMessageError for the login page.
func (u users) FromProvider(ctx context.Context, profile *social.Profile, signUp SocialSignUp) (*models.User, bool, error) {
	linked, err := u.Query(ctx).WhereEq("provider", profile.Provider).WhereEq("provider_id", profile.ID).First(ctx)
	if err == nil {
		return &linked, false, nil
	}
	if !db.IsNotFound(err) {
		return nil, false, err
	}

	email := strings.ToLower(profile.VerifiedEmail())
	if email == "" {
		return nil, false, UserMessageError{Message: "We couldn't confirm your email address with that provider."}
	}

	user, err := u.FindByEmail(ctx, email)
	if err == nil {
		return &user, false, u.link(ctx, &user, profile)
	}
	if !db.IsNotFound(err) {
		return nil, false, err
	}

	trashed, err := u.HasTrashedEmail(ctx, email)
	if err != nil {
		return nil, false, err
	}
	if trashed {
		return nil, false, UserMessageError{Message: "That account was deleted. Ask an administrator to restore it."}
	}
	if !signUp.Allowed {
		return nil, false, UserMessageError{Message: "There's no account for that email, and sign-up is closed."}
	}

	password, err := unusablePassword(ctx)
	if err != nil {
		return nil, false, err
	}

	user = models.User{
		Name:            cmp.Or(profile.Name, email),
		Email:           email,
		Password:        password,
		EmailVerifiedAt: new(date.Now(ctx)),
		Provider:        &profile.Provider,
		ProviderID:      &profile.ID,
	}

	return &user, true, u.Register(ctx, &user, signUp.DefaultRole)
}

func (u users) link(ctx context.Context, user *models.User, profile *social.Profile) error {
	values := db.Values{"provider": profile.Provider, "provider_id": profile.ID}
	if user.EmailVerifiedAt == nil {
		password, err := unusablePassword(ctx)
		if err != nil {
			return err
		}

		values["password"] = password
		values["email_verified_at"] = date.Now(ctx)
	}

	return u.Update(ctx, user, values)
}

// unusablePassword hashes a random secret nobody knows, for accounts that sign in through a provider.
func unusablePassword(ctx context.Context) (string, error) {
	return hash.Make(ctx, rand.Text())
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
