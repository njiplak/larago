package models

import (
	"slices"
	"time"
)

type Permission struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var crudActions = []string{"view", "create", "update", "delete"}

// guardedModules lists every module the routes guard with middleware.Permission{"<module>.<action>"}.
var guardedModules = []struct {
	name    string
	actions []string
}{
	{"role", crudActions},
	{"permission", crudActions},
	{"user", crudActions},
	{"setting", crudActions},
	{"activity", []string{"view"}},
}

// GuardedPermissions are the permissions the routes check. The rbac seeder creates them, and the
// permission screens refuse to rename or delete them, since that would lock every user out of a route.
func GuardedPermissions() []string {
	var names []string
	for _, module := range guardedModules {
		for _, action := range module.actions {
			names = append(names, module.name+"."+action)
		}
	}

	return names
}

func IsGuardedPermission(name string) bool {
	return slices.Contains(GuardedPermissions(), name)
}
