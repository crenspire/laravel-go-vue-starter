# Starter kit contract

Both backends (Go, Rust) and both frontends (React, Vue) follow this file. Page names are the
paths under `resources/js/pages/` without the extension.

## Shared props (every page)

```ts
name: string                       // APP_NAME
auth: {
  user: User | null
  roles: string[]                  // role names of the logged-in user
  permissions: string[]            // every permission the user has (direct + through roles; super-admin gets all)
  impersonating: boolean           // true while an admin is impersonating this user
}
features: { registration: boolean; announcement: string | null }  // from the app settings group
honeypot: { enabled: boolean, nameFieldName: string, validFromFieldName: string, encryptedValidFrom: string }  // honeypot.ShareWithInertia
status: string | null              // session flash "status" (auth pages, two-factor management statuses)
flash: { toast?: { type: "success" | "info" | "warning" | "error"; message: string }; token?: string }   // Inertia flash (page.flash)
```

`User`: `{ id, name, email, email_verified_at: string|null, avatar: string|null, two_factor_enabled: boolean, created_at, updated_at }`

`Paginated<T>`: `{ data: T[], current_page, last_page, per_page, total, from: number|null, to: number|null }`

## Routes and pages

Public
- `GET /` → `welcome` `{ canRegister }`
- `GET /sitemap.xml` (sitemap package)

Guests only (`RedirectIfAuthenticated`), honeypot on POST /login, /register, /forgot-password
- `GET /login` → `auth/login` `{ canResetPassword: true, canRegister }`; `POST /login` `{ email, password, remember }` (2FA users → `/two-factor-challenge`)
- `GET /register` → `auth/register`; `POST /register` `{ name, email, password, password_confirmation }` (404 when registration is off)
- `GET /forgot-password` → `auth/forgot-password`; `POST /forgot-password` `{ email }`
- `GET /reset-password/{token}?email=` (name `password.reset`) → `auth/reset-password` `{ token, email }`; `POST /reset-password` `{ token, email, password, password_confirmation }`
- `GET /two-factor-challenge` → `auth/two-factor-challenge`; `POST /two-factor-challenge` `{ code }` or `{ recovery_code }` (twofactor package)

Logged in (`Authenticate`)
- `POST /logout`
- `GET /verify-email` → `auth/verify-email` `{ email }`; `POST /verify-email` (resend, throttled; flashes status `verification-link-sent`); `GET /verify-email/{id}/{hash}`
- `GET /user/confirm-password` → `auth/confirm-password`; `POST /user/confirm-password` `{ password }` (twofactor package)
- `DELETE /impersonate` → leave impersonation, back to `/admin/users`

Logged in and verified
- `GET /dashboard` → `dashboard` `{ stats: { activities: number, tokens: number, twoFactor: boolean }, recentActivity: Activity[] }`
- `GET /settings` → redirect `/settings/profile`
- `GET /settings/profile` → `settings/profile` `{ mustVerifyEmail: true }`; `PATCH /settings/profile` `{ name, email }`; `DELETE /settings/profile` `{ password }`
- `POST /settings/avatar` multipart `{ avatar }` (image, ≤ 2 MB); `DELETE /settings/avatar`
- `GET /settings/security` (password confirmation required) → `settings/security` `{ canManageTwoFactor: true, twoFactorEnabled, requiresConfirmation: true }`
- `PUT /settings/password` `{ current_password, password, password_confirmation }`
- `POST /settings/other-devices` `{ password }` (log out other devices)
- Two-factor management (twofactor package, Fortify paths): `POST/DELETE /user/two-factor-authentication`, `POST /user/confirmed-two-factor-authentication {code}`, `GET /user/two-factor-qr-code` → `{svg,url}`, `GET /user/two-factor-secret-key` → `{secretKey}`, `GET|POST /user/two-factor-recovery-codes`
- `GET /settings/appearance` → `settings/appearance`
- `GET /settings/api-tokens` → `settings/api-tokens` `{ tokens: ApiToken[], abilities: string[] }`; `POST /settings/api-tokens` `{ name, abilities: string[] }` → flash `token` (plain text, shown once); `DELETE /settings/api-tokens/{id}`

`ApiToken`: `{ id, name, abilities: string[], last_used_at: string|null, expires_at: string|null, created_at }`

Admin (`/admin`, verified, permission `admin.access`; each section checks its own permission → 403)
- `GET /admin` → `admin/dashboard` `{ counts: { users, roles, permissions, activities }, recentUsers: AdminUser[], recentActivity: Activity[] }`
- `GET /admin/users?search=&role=&page=` (`users.view`) → `admin/users/index` `{ users: Paginated<AdminUser>, roles: string[], filters: { search, role } }`
- `GET /admin/users/create` (`users.create`) → `admin/users/form` `{ user: null, roles: string[] }`; `POST /admin/users` `{ name, email, password, password_confirmation, roles: string[], verified: boolean }`
- `GET /admin/users/{id}/edit` (`users.update`) → `admin/users/form` `{ user: AdminUser, roles: string[] }`; `PUT /admin/users/{id}` `{ name, email, password?, password_confirmation?, roles, verified }`
- `DELETE /admin/users/{id}` (`users.delete`; not yourself)
- `POST /admin/users/{id}/impersonate` (`users.impersonate`) → `/dashboard`
- `GET /admin/roles` (`roles.manage`) → `admin/roles/index` `{ roles: Role[] }`
- `GET /admin/roles/create` → `admin/roles/form` `{ role: null, permissions: string[] }`; `POST /admin/roles` `{ name, permissions: string[] }`
- `GET /admin/roles/{id}/edit` → `admin/roles/form` `{ role: Role, permissions: string[] }`; `PUT /admin/roles/{id}`; `DELETE /admin/roles/{id}` (not `super-admin`)
- `GET /admin/permissions` (`roles.manage`) → `admin/permissions/index` `{ permissions: { id, name, roles: string[] }[] }`; `POST /admin/permissions` `{ name }`; `DELETE /admin/permissions/{id}`
- `GET /admin/activity?log=&search=&page=` (`activity.view`) → `admin/activity/index` `{ activities: Paginated<Activity>, logs: string[], filters: { log, search } }`
- `GET /admin/settings` (`settings.manage`) → `admin/settings` `{ settings: { site_name, registration_enabled, announcement } }`; `PUT /admin/settings`
- `GET /admin/backups` (`backups.manage`) → `admin/backups` `{ backups: { disk, path, size, created_at }[] }`; `POST /admin/backups` (queues a backup)
- `/insight` (debug dashboard, permission `insight.view`)

`AdminUser`: `User + { roles: string[] }`
`Role`: `{ id, name, permissions: string[], users_count: number }`
`Activity`: `{ id, log_name, description, event: string|null, subject_type: string|null, subject_id: string|null, causer: { id, name } | null, properties: object, created_at }`

API (`/api`, API token guard)
- `GET /api/user` → the token's user as JSON

## Roles and permissions (seeded)

Permissions: `admin.access`, `users.view`, `users.create`, `users.update`, `users.delete`, `users.impersonate`,
`roles.manage`, `activity.view`, `settings.manage`, `backups.manage`, `insight.view`.
Roles: `super-admin` (passes every check), `admin` (all but `backups.manage`), `user` (none).
Seeded users: `admin@example.com` (super-admin), `test@example.com` (user); password `password`.

API token abilities: `read`, `write`.
