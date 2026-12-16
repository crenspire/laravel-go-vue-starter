# Laravel Go Vue Starter Kit

<!-- crenspire:header -->
![Laravel Go 0.3](https://img.shields.io/badge/Laravel%20Go-0.3-ff2d20) ![Inertia 3](https://img.shields.io/badge/Inertia-3-9553e9) ![Vue](https://img.shields.io/badge/Vue-3-42b883) ![shadcn/ui](https://img.shields.io/badge/shadcn%2Fui-000) ![Tailwind CSS 4](https://img.shields.io/badge/Tailwind%20CSS-4-38bdf8) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE.md)

A starter kit for [Laravel Go](https://laravel.com/go) with Vue, Inertia, and shadcn/ui. Log in, registration, two-factor authentication, an admin panel with roles and permissions, an activity log, API tokens, avatars, backups, a debug dashboard, and a debug toolbar work out of the box. They're built on [crenspire's Laravel Go packages](#packages), so everything the kit does, your own code can do the same way.

**Other versions:** [laravel-go-react-starter](https://github.com/crenspire/laravel-go-react-starter), [laravel-rust-react-starter](https://github.com/crenspire/laravel-rust-react-starter), [laravel-rust-vue-starter](https://github.com/crenspire/laravel-rust-vue-starter).

![The admin panel's users page](docs/screenshots/admin-users.png)

> [!NOTE]
> Laravel Go is in beta (0.x). This kit targets Laravel Go 0.3, and may change with the framework.

## Contents

- [Screenshots](#screenshots)
- [What's included](#whats-included)
- [Getting started](#getting-started)
- [Roles and permissions](#roles-and-permissions)
- [Packages](#packages)
- [Layout](#layout)
- [Frontend](#frontend)
- [Testing](#testing)
- [Going to production](#going-to-production)
- [License](#license)

## Screenshots

| | |
| --- | --- |
| ![Welcome page](docs/screenshots/welcome.png) | ![Log in](docs/screenshots/login.png) |
| Welcome page | Log in |
| ![Dashboard](docs/screenshots/dashboard.png) | ![Users in the admin panel](docs/screenshots/admin-users.png) |
| Dashboard | Users, with search, role filter, and impersonation |
| ![Editing a role's permissions](docs/screenshots/admin-roles.png) | ![The activity log in dark mode](docs/screenshots/activity-dark.png) |
| A role's permissions | The activity log, in dark mode |
| ![Profile settings in dark mode](docs/screenshots/profile-dark.png) | ![The debug toolbar's Queries tab](docs/screenshots/debugbar.png) |
| Profile settings, in dark mode | The debug toolbar, flagging a likely N+1 query |

## What's included

**Authentication and account**

| Feature | Where | Package |
| --- | --- | --- |
| Log in, register, forgot and reset password, email verification | `/login`, `/register` | Laravel Go auth |
| Two-factor authentication with an authenticator app, recovery codes, password confirmation | Settings → Security | [laravel-go-twofactor](https://github.com/crenspire/laravel-go-twofactor) |
| Profile, avatar upload, password, log out other devices, delete account | Settings → Profile, Security | [laravel-go-medialibrary](https://github.com/crenspire/laravel-go-medialibrary) |
| Personal API tokens with abilities, `GET /api/user` | Settings → API tokens | [laravel-go-apitoken](https://github.com/crenspire/laravel-go-apitoken) |
| Light, dark, and system appearance | Settings → Appearance | |
| Spam protection on guest forms | Log in, register, forgot password | [laravel-go-honeypot](https://github.com/crenspire/laravel-go-honeypot) |

**Admin**

| Feature | Where | Package |
| --- | --- | --- |
| Overview: user counts, recent activity | `/admin` | |
| Users: search, filter by role, create, edit, delete | `/admin/users` | [laravel-go-permission](https://github.com/crenspire/laravel-go-permission) |
| Log in as another user, with a banner to switch back | `/admin/users` | [laravel-go-impersonate](https://github.com/crenspire/laravel-go-impersonate) |
| Roles and permissions | `/admin/roles`, `/admin/permissions` | [laravel-go-permission](https://github.com/crenspire/laravel-go-permission) |
| Activity log: who changed what, and when | `/admin/activity` | [laravel-go-activitylog](https://github.com/crenspire/laravel-go-activitylog) |
| Application settings: site name, registration on or off, announcement banner | `/admin/settings` | [laravel-go-settings](https://github.com/crenspire/laravel-go-settings) |
| Backups of the database and files, on demand and nightly | `/admin/backups` | [laravel-go-backup](https://github.com/crenspire/laravel-go-backup) |
| Debug dashboard: requests, queries, errors, jobs, mail | `/insight` | [laravel-go-insight](https://github.com/crenspire/laravel-go-insight) |
| Debug toolbar on every page: queries, timeline, session, user, Inertia props, mail | Bottom of each page, while `APP_DEBUG=true` | [laravel-go-debugbar](https://github.com/crenspire/laravel-go-debugbar) |
| Sitemap | `/sitemap.xml` | [laravel-go-sitemap](https://github.com/crenspire/laravel-go-sitemap) |

The admin menu only shows the pages a user has permission for, and every admin route checks the same permissions on the server.

Every page, prop, and route is listed in [CONTRACT.md](CONTRACT.md). The four kits follow the same contract, so a React frontend works on the Go or Rust backend alike, and so does a Vue one.

## Getting started

You need Go 1.27 or later, Node 22 or later, and an SSH key added to your GitHub account.

### 1. Give Go access to the packages

crenspire's packages are private for now, so Go fetches them over SSH with your key:

```shell
go env -w GOPRIVATE=github.com/crenspire/*
git config --global url."git@github.com:".insteadOf "https://github.com/"
```

### 2. Create your project

Clone the kit and start your own history:

```shell
git clone git@github.com:crenspire/laravel-go-vue-starter.git my-app
cd my-app
rm -rf .git && git init -b develop
```

If the repository is marked as a template, you can instead click **Use this template** on GitHub, or run `gh repo create my-app --private --template crenspire/laravel-go-vue-starter --clone`.

### 3. Install and run

```shell
cp .env.example .env
touch storage/database.sqlite
go mod tidy
npm install
go run . key:generate
go run . migrate && go run . db:seed
npm run dev
```

Open http://localhost:8000 and log in with the password `password` as:

| Email | Role |
| --- | --- |
| `admin@example.com` | `super-admin`: sees the admin panel and every page |
| `test@example.com` | `user`: sees the dashboard and settings |

`npm run dev` runs the server, a queue worker, and Vite together, and restarts the server when your code changes. The queue worker sends emails (password resets, verification links) and makes backups. Emails go to the log until you set `MAIL_MAILER` in `.env`.

The database is SQLite, in `storage/database.sqlite`. For PostgreSQL, set `DATABASE_URL=postgres://user:password@localhost:5432/my_app` in `.env` and run the migrations again.

### Configuration

The packages read these settings from `.env`. Each has a working default, so you only need to change them for production.

| Variable | What it does |
| --- | --- |
| `TWOFACTOR_ISSUER` | The name authenticator apps show next to the code |
| `MEDIA_DISK` | Where avatars are stored (`public`, or `s3` with the `AWS_*` settings) |
| `APITOKEN_EXPIRATION` | Minutes until an API token expires; empty means never |
| `ACTIVITYLOG_RETENTION_DAYS` | How long the activity log keeps entries |
| `BACKUP_DISKS` | Where backups are stored, comma separated |
| `BACKUP_SCHEDULE_RUN`, `BACKUP_SCHEDULE_CLEAN` | Turn the nightly backup and cleanup on or off |
| `HONEYPOT_ENABLED` | Spam protection on guest forms |
| `INSIGHT_ENABLED` | The `/insight` debug dashboard |
| `DEBUGBAR_ENABLED` | The debug toolbar; unset, it is on while `APP_DEBUG` is `true` outside production |
| `DEBUGBAR_EDITOR` | The editor that the toolbar's file links open in, such as `vscode` or `cursor` |
| `SETTINGS_CACHE_ENABLED` | Cache the application settings |

## Roles and permissions

The seeder creates three roles and these permissions:

| Role | Permissions |
| --- | --- |
| `super-admin` | Passes every check |
| `admin` | Everything but `backups.manage` |
| `user` | None |

| Permission | Lets a user |
| --- | --- |
| `admin.access` | Open the admin area |
| `users.view`, `users.create`, `users.update`, `users.delete` | Manage users |
| `users.impersonate` | Log in as another user (never a super admin) |
| `roles.manage` | Manage roles and permissions |
| `activity.view` | Read the activity log |
| `settings.manage` | Change the application settings |
| `backups.manage` | See and make backups |
| `insight.view` | Open the Insight dashboard |

New users get the `user` role. To add your own, create the permission on the permissions page (or in the seeder), give it to a role, and check it:

- on the server, with [laravel-go-permission](https://github.com/crenspire/laravel-go-permission), before a route or inside a handler;
- in the frontend, with `usePermissions()`, to show or hide links and buttons.

The current user's roles and permissions reach every page as the `auth.roles` and `auth.permissions` props.

To create the roles and permissions in production without the demo users, run `go run . db:seed roles`.

## Packages

The kit uses 12 of crenspire's Laravel Go packages. Each repository has its own documentation.

| Package | What the kit uses it for |
| --- | --- |
| [laravel-go-permission](https://github.com/crenspire/laravel-go-permission) | Roles, permissions, and the super admin |
| [laravel-go-twofactor](https://github.com/crenspire/laravel-go-twofactor) | Two-factor authentication and password confirmation |
| [laravel-go-impersonate](https://github.com/crenspire/laravel-go-impersonate) | Logging in as another user |
| [laravel-go-activitylog](https://github.com/crenspire/laravel-go-activitylog) | The activity log of changes to users |
| [laravel-go-medialibrary](https://github.com/crenspire/laravel-go-medialibrary) | Avatar uploads and their thumbnails |
| [laravel-go-settings](https://github.com/crenspire/laravel-go-settings) | Application settings stored in the database |
| [laravel-go-apitoken](https://github.com/crenspire/laravel-go-apitoken) | Personal API tokens |
| [laravel-go-honeypot](https://github.com/crenspire/laravel-go-honeypot) | Spam protection on guest forms |
| [laravel-go-insight](https://github.com/crenspire/laravel-go-insight) | The debug dashboard |
| [laravel-go-debugbar](https://github.com/crenspire/laravel-go-debugbar) | The debug toolbar at the bottom of each page |
| [laravel-go-backup](https://github.com/crenspire/laravel-go-backup) | Database and file backups |
| [laravel-go-sitemap](https://github.com/crenspire/laravel-go-sitemap) | `/sitemap.xml` |

More packages that work with this kit, but aren't installed: [laravel-go-querybuilder](https://github.com/crenspire/laravel-go-querybuilder), [laravel-go-tenancy](https://github.com/crenspire/laravel-go-tenancy), [laravel-go-billing](https://github.com/crenspire/laravel-go-billing), [laravel-go-webhook](https://github.com/crenspire/laravel-go-webhook), [laravel-go-excel](https://github.com/crenspire/laravel-go-excel), [laravel-go-pdf](https://github.com/crenspire/laravel-go-pdf), [laravel-go-sluggable](https://github.com/crenspire/laravel-go-sluggable), [laravel-go-tags](https://github.com/crenspire/laravel-go-tags), [laravel-go-translatable](https://github.com/crenspire/laravel-go-translatable), [laravel-go-admin](https://github.com/crenspire/laravel-go-admin).

## Layout

```text
appsettings/          The settings group stored by the settings package
bootstrap/app.go      Packages, middleware, and the props every page shares
handlers/             auth (sessions, registration, passwords, verification), dashboard, settings, admin
models/               User, and the permission and role names (access.go)
present/              Turns models into the props pages receive
routes/web.go         Every route, with its middleware and permissions
database/seeders/     Roles, permissions, and the demo users
resources/js/         The Vue frontend
tests/feature/        HTTP tests
```

## Frontend

The frontend is Vue with Inertia 3, Tailwind CSS 4, and shadcn/ui components, built with Vite.

```text
resources/js/
  pages/          One file per Inertia page: auth/, settings/, admin/, dashboard, welcome
  layouts/        App (sidebar), auth, and settings layouts
  components/     Shared components; components/ui/ holds the shadcn/ui components
  composables/   usePermissions() and the other composables
  routes/         Typed helpers for every route, such as login.store.form() or admin.users.edit(id)
  lib/            route(), formatting, and other utilities
```

To add a shadcn/ui component, run `npx shadcn-vue@latest add <component>` and commit the file it writes to `resources/js/components/ui/`.

## Testing

```shell
go test ./...
npm run types:check
npm run build
```

The HTTP tests cover authentication, account settings, and the admin panel, against an in-memory SQLite database.

## Going to production

Build the frontend and the application:

```shell
npm ci && npm run build
go build -o app .
```

Then, on the server:

1. Set `APP_ENV=production`, `APP_DEBUG=false`, your `APP_URL`, a new `APP_KEY`, and a real `DATABASE_URL` and `MAIL_MAILER`.
2. Run the migrations and create the roles: `./app migrate` and `./app db:seed roles`.
3. Keep a queue worker running, for example under systemd or Supervisor: `./app queue:work`.
4. Run the scheduler every minute from cron, for the nightly backups and cleanups:
   ```text
   * * * * * cd /path/to/my-app && ./app schedule:run >> /dev/null 2>&1
   ```
5. Create your own super admin, and don't run the demo seeder in production.

On [Laravel Cloud](https://cloud.laravel.com), turn on the queue worker and the scheduler for your environment instead of steps 3 and 4.

## License

MIT, see [LICENSE.md](LICENSE.md). The frontend's components and layouts are adapted from Laravel's MIT-licensed [Vue starter kit](https://github.com/laravel/vue-starter-kit).
