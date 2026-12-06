package seeders

import (
	"context"
	"crypto/rand"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/models"
	"app/modules"
	"app/services"
)

func rbac(ctx context.Context) error {
	svc := services.From(ctx)

	var permissionIDs []int64
	for _, name := range modules.AllPermissions() {
		permission, err := svc.Permissions.FindOrCreate(ctx, name)
		if err != nil {
			return err
		}

		permissionIDs = append(permissionIDs, permission.ID)
	}

	role, err := svc.Roles.FindOrCreate(ctx, models.SuperAdmin)
	if err != nil {
		return err
	}

	if err := svc.Roles.SyncPermissions(ctx, &role, permissionIDs); err != nil {
		return err
	}

	return seedAdmin(ctx, role)
}

func seedAdmin(ctx context.Context, role models.Role) error {
	svc := services.From(ctx)
	account := svc.Admin

	admin, err := svc.Users.FindByEmail(ctx, account.Email)
	if err == nil {
		fmt.Printf("Admin %s already exists; role ensured, password untouched.\n", account.Email)

		return svc.Users.AssignRole(ctx, &admin, role)
	}
	if !db.IsNotFound(err) {
		return err
	}

	password := account.Password
	generated := password == ""
	if generated {
		password = rand.Text()
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	admin = models.User{
		Name:            account.Name,
		Email:           account.Email,
		Password:        hashed,
		EmailVerifiedAt: new(date.Now(ctx)),
	}
	if err := svc.Users.Create(ctx, &admin); err != nil {
		return err
	}

	if err := svc.Users.AssignRole(ctx, &admin, role); err != nil {
		return err
	}

	if generated {
		fmt.Printf("Generated admin password for %s: %s\n", account.Email, password)
		fmt.Println("This is shown once. Store it now, or set ADMIN_PASSWORD before seeding.")

		return nil
	}

	fmt.Printf("Admin %s created with the password from ADMIN_PASSWORD.\n", account.Email)

	return nil
}
