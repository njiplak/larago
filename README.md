# Larago

A starter for admin-style web apps, built on [Laravel for Go](https://laravel.com/go/docs) with an Inertia, React, TypeScript, and Tailwind frontend. It gives you sign-in, roles and permissions, an audit trail, and a generator that adds new CRUD modules in the same shape as the built-in ones.

## What's included

- **Authentication.** Login, registration, password reset and confirmation, email verification, profile and password updates, and avatars. Two-factor authentication with an authenticator app is available and off by default (`AUTH_TWO_FACTOR=true` turns it on).
- **Sign-up settings.** Sign-up can be open, invite-only (admins email a signed link that works for seven days), or closed. New sign-ups can get a default role, and the app can require a verified email. See [Configuration](#configuration).
- **Social login.** Google, GitHub, and Microsoft, each off until you set its client ID and secret. A provider links an existing account only by an email address it verified.
- **Account security.** A security page lists the browsers you're signed in on, logs out your other devices, and deletes your account.
- **API tokens.** Users create tokens for the JSON API under `/api`. A token holds only permissions its user has, and loses any the user loses later.
- **Roles and permissions.** Permissions are named `module.action`, such as `role.update`. Each route checks the permission for its action. The `super-admin` role holds every permission, can't be edited or deleted, and the last super-admin can't be removed.
- **Admin screens.** Users (with soft delete and restore), roles, permissions, key/value app settings, and the activity log.
- **Activity log.** Every create, update, delete, and restore made through a repository is recorded in the same transaction as the change. Logins, logouts, failed logins, failed two-factor codes, password changes, and password resets are recorded too. Entries older than 90 days are pruned daily.
- **Dashboard.** Counts and recent activity, limited to what the signed-in user may view.
- **Notifications.** An in-app inbox behind the bell in the sidebar, fed by an `inbox` notification channel. Super-admins hear about new sign-ups, and users hear about password changes (by email too).
- **Typed settings.** App settings are text, true/false, number, or JSON. Public settings reach every page decoded, and `app_name` renames the app.
- **CSV export.** Every list page exports what its filters and sort show, streamed so large tables don't fill memory, with cells escaped so spreadsheets don't run them as formulas.
- **Feature flags.** The plumbing is ready but no flags are defined, so nothing is switched on. See `features/features.go`.
- **Module generator.** `make:module` writes a new CRUD module with its permissions, routes, sidebar link, pages, and tests.

## Requirements

- Go 1.27 or later
- Node.js 22.18 or later
- PostgreSQL

## Getting started

```sh
cp .env.example .env            # then set DATABASE_URL
go run . key:generate
go run . migrate
go run . db:seed rbac           # creates the permissions, the super-admin role, and the admin account
npm install
npm run dev                     # Go server, queue worker, and Vite, with live reload
```

The `rbac` seeder creates the account in `ADMIN_EMAIL`. If `ADMIN_PASSWORD` is empty, it generates a password and prints it once.

## Configuration

These settings live in `.env`. See `.env.example` for every variable.

| Variable | Default | What it does |
| --- | --- | --- |
| `AUTH_REGISTRATION` | `open` | Who may sign up: `open`, `invite`, or `closed`. An unknown value closes sign-up. |
| `AUTH_DEFAULT_ROLE` | empty | The role each new sign-up gets. `super-admin` is never given out this way. |
| `AUTH_VERIFY_EMAIL` | `false` | Keep unverified users out of the app, but not out of their own settings. |
| `AUTH_TWO_FACTOR` | `false` | Offer two-factor authentication. |
| `GOOGLE_CLIENT_ID`, `GITHUB_CLIENT_ID`, `MICROSOFT_CLIENT_ID` (each with its `_CLIENT_SECRET`) | unset | Turn on that provider's login button. |
| `SESSION_DRIVER` | `database` | Keep `database` to list sessions on the security page. |

## API

Create a token under **Settings → API tokens**, then send it as a bearer token:

```sh
curl -H "Authorization: Bearer <token>" http://localhost:8000/api/user
curl -H "Authorization: Bearer <token>" "http://localhost:8000/api/users?filter[search]=ada"
```

API routes are in `routes/api.go`. They check the same permissions as the web routes, limited to the token's abilities. A handler can serve both a page and the API by checking `r.ExpectsJSON()`, as `handlers/users` does.

## Commands

| Task | Command |
| --- | --- |
| Run the Go tests | `go test ./...` |
| Vet and format Go | `go vet ./...` and `gofmt -w .` |
| Typecheck the frontend | `npm run types:check` |
| Lint and format the frontend | `npm run check` (or `npm run check:fix`) |
| Build the frontend | `npm run build` |
| List routes, commands, or scheduled tasks | `go run . route:list`, `go run . list`, `go run . schedule:list` |
| Prune the activity log | `go run . activity:prune --days=90` |

If the `laravel` CLI is installed, `laravel <command>` works anywhere `go run . <command>` does.

## Adding a module

```sh
go run . make:module product
go run . make:module blog_post '--fields=title:string,summary:text?,views:integer,published:boolean' --soft-deletes
```

Field types are `string`, `text`, `integer`, and `boolean`. A trailing `?` makes a field nullable. Quote the `--fields` value, because shells like zsh treat `?` as a wildcard. Without `--fields`, the module gets a single `name:string` field.

The generator writes the model, migration, factory, repository, resource handlers, bulk delete and CSV export handlers (and a restore handler with `--soft-deletes`), list and form pages, and a feature test. Its routes require a verified email when `AUTH_VERIFY_EMAIL` is on. It also registers the module in:

- `modules/modules.go`, which declares the module's permissions and sidebar link
- `services/services.go`, which adds its repository
- `routes/web.go`, which adds its routes, each behind the permission for its action
- `database/migrations/migrations.go` and `resources/js/types/index.d.ts`

It checks everything first and writes nothing if any file it would create already exists. Then:

```sh
go run . migrate
go run . db:seed rbac   # creates the new module's permissions so you can grant them to roles
npm run check:fix       # formats the generated pages
```

After that, edit the generated code like any other code. Some common changes:

- **Sidebar icon or group.** Set `Icon` and `Group` on the module in `modules/modules.go`. Icons are lucide names. Add each new icon to the `icons` map in `resources/js/components/app-sidebar.tsx`. An unknown name shows a box.
- **Limit rows to their owner or tenant.** Set `Scope` on the repository's `CRUD`. Every list, count, find, update, delete, and restore then applies it.
- **UUID keys.** Use `CRUD[models.Thing, string]` with a string `ID`. The activity log stores subject IDs as text, so it works with either kind of key.
- **More filters or sorts.** Add them to the repository's `Filters` and `Sorts` allow-lists. A filter or sort that isn't listed returns a 400.

## Project layout

| Path | What lives there |
| --- | --- |
| `bootstrap/app.go` | Application options, middleware, and shared Inertia props |
| `modules/` | The module list: permissions and sidebar links |
| `routes/` | Web and API routes, and the `resource` helper that guards CRUD routes by permission |
| `actions/` | Steps several handlers share, like logging a user in |
| `notifications/`, `mails/` | Notifications and the emails they send |
| `features/` | Feature flags |
| `handlers/` | One package per resource, using the standard CRUD actions |
| `repositories/` | `CRUD[T, K]` and each model's repository |
| `models/`, `policies/`, `middleware/` | Models, permission checks, and route middleware |
| `database/` | Migrations, seeders, and factories |
| `commands/` | Console commands and the schedule |
| `support/` | The `inbox` notification channel, `csvexport`, `totp`, and the `make:module` generator (`scaffold`) |
| `resources/js/` | Inertia pages, the shared `ResourceTable` and list components, and layouts |
| `tests/feature/` | Feature tests |

## License

MIT
