// Package modules lists the app's modules. Each one is the only place its permissions ("<name>.<action>")
// and its sidebar link are declared: the rbac seeder creates the permissions, the routes check them, and
// the sidebar shows a link to whoever holds the module's view permission.
package modules

import "slices"

const (
	View   = "view"
	Create = "create"
	Update = "update"
	Delete = "delete"
)

// CRUD are the actions of a module with a list, a form, and delete buttons.
var CRUD = []string{View, Create, Update, Delete}

// Sidebar groups.
const (
	Main  = "main"
	Admin = "admin"
)

type Module struct {
	Name    string
	Actions []string
	Nav     Nav
}

// Nav is a module's sidebar link. Icon is a lucide icon name, such as "shield-check"; a module with no
// Title gets no link.
type Nav struct {
	Title string `json:"title"`
	Href  string `json:"href"`
	Icon  string `json:"icon"`
	Group string `json:"group"`
}

var (
	Users       = Module{Name: "user", Actions: CRUD, Nav: Nav{Title: "Users", Href: "/setting/users", Icon: "user-round-cog", Group: Admin}}
	Roles       = Module{Name: "role", Actions: CRUD, Nav: Nav{Title: "Roles", Href: "/setting/roles", Icon: "shield-check", Group: Admin}}
	Permissions = Module{Name: "permission", Actions: CRUD, Nav: Nav{Title: "Permissions", Href: "/setting/permissions", Icon: "key-round", Group: Admin}}
	Settings    = Module{Name: "setting", Actions: CRUD, Nav: Nav{Title: "App settings", Href: "/setting/settings", Icon: "sliders-horizontal", Group: Admin}}
	Activities  = Module{Name: "activity", Actions: []string{View}, Nav: Nav{Title: "Activity", Href: "/setting/activities", Icon: "activity", Group: Admin}}
)

var All = []Module{
	Users,
	Roles,
	Permissions,
	Settings,
	Activities,
}

func (m Module) Permission(action string) string {
	return m.Name + "." + action
}

// AllPermissions are every module's permissions. The permission screens refuse to rename or delete them,
// since that would lock every user out of a route.
func AllPermissions() []string {
	var names []string
	for _, module := range All {
		for _, action := range module.Actions {
			names = append(names, module.Permission(action))
		}
	}

	return names
}

func IsGuarded(permission string) bool {
	return slices.Contains(AllPermissions(), permission)
}

// Navigation is the sidebar links of the modules whose view permission can reports true for.
func Navigation(can func(permission string) bool) []Nav {
	links := []Nav{}
	for _, module := range All {
		if module.Nav.Title != "" && can(module.Permission(View)) {
			links = append(links, module.Nav)
		}
	}

	return links
}
