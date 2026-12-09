# Admin user management patch

A four-part patch for Alexandrie `v8.14.3` (frontend **and** backend) that makes
the admin panel usable on installs without SMTP:

1. **Reset password** for any user — no old password, no mail.
2. **Create users with a password** — the panel no longer fails with
   `Mail client is not initialized`.
3. **Username editing** — `Save Changes` actually persists the new username.
4. **Delete user** — with a warning about what gets removed.

This branch is based on upstream `main` (`v8.14.4`); the touched admin files are
identical to `v8.14.3`.

## Why the backend is involved

- `PATCH /users/{id}/password` already let app admins reset another user's
  password; only the UI was missing.
- `POST /api/users` hashes a supplied password and only falls back to the
  "set your password" email when the field is empty, so the panel just has to
  send one.
- `PATCH /users/{id}` **ignored** the `username` field: `UpdateUser` built the
  update object from the stored row (`Username: dbUser.Username`) and the
  controller never passed the parsed value. The patch passes it through and
  validates length and uniqueness (`username already exists`).
- `DELETE /users/{id}` existed all along with no UI.

## Frontend

| File | Change |
|---|---|
| `app/pages/dashboard/admin/_modals/PasswordReset.vue` | reset modal: generate, reveal, copy (works on plain HTTP), 8-72 chars, one-time display |
| `app/pages/dashboard/admin/_modals/DeleteUser.vue` | delete confirmation listing what is removed |
| `app/pages/dashboard/admin/_modals/UserCreation.vue` | password field + Generate, optional `password` CSV column, **Credentials** block for created accounts |
| `app/helpers/password.ts` | shared password generator and clipboard helper |
| `app/pages/dashboard/admin/users/index.vue` | reset action in the row actions column |
| `app/pages/dashboard/admin/users/[id]/index.vue` | "Reset password" and "Delete user" buttons (the latter hidden for your own account) |
| `app/stores/admin.store.ts` | `resetPassword()` and `remove()` |
| `app/stores/user.store.ts`, `app/stores/db_structures.d.ts`, `app/helpers/backups/Importer.ts` | send passwords on bulk creation, record created usernames |

## Backend

| File | Change |
|---|---|
| `services/user.service.go` | `UpdateUser` accepts `username`, enforces 5-30 chars and uniqueness |
| `controllers/users.controller.go` | passes `user.Username` to the service |
| `main.go` | logs `custom-build=admin-users-patch` on boot, used by the tools to verify the build |

Deleting a user removes their documents and categories (FK cascade), their S3
objects, sessions and settings. Irreversible.

## Build

Frontend:

```bash
cd tools/password-reset
./build-archive.sh
```

Backend (Go 1.26+, static, for the distroless image):

```bash
cd backend
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o ../tools/password-reset/backend_app .
```

Archive note: on Windows the frontend build replaces some nested dependencies
with junctions that carry absolute `C:\...` targets, so `build-archive.sh` packs
with `tar -czh --hard-dereference` (dereferenced, no link entries).

## Deploy on an offline host

Copy the folder to the server (the PowerShell helper checks the checksum), then:

```bash
cd password-reset
sudo ./apply.sh                 # APP_DIR=/srv/alexandrie for a non-default stack
```

`apply.sh` unpacks the frontend to `/opt/alexandrie/frontend-custom/.output`,
installs the backend binary to `/opt/alexandrie/backend-custom/backend_app`,
writes `docker-compose.override.yml` with two read-only mounts, recreates
`frontend` and `backend` (`up -d --force-recreate`) and verifies that the
container reports the same build marker as the archive, that the backend logs
contain `custom-build=admin-users-patch`, and that the API answers.

The recreate is required: a bind mount pins the inode of the mounted directory,
and the previous build is renamed to `output-backup-*`. If the backend fails to
start, `apply.sh` restores the stock binary automatically and exits with an
error.

Rollback:

```bash
sudo ./rollback.sh
```

## Upgrading Alexandrie

Run `rollback.sh` **before** updating the images, then rebuild the patch for the
new version with the commands above.

## Known limitation

The **Role** select on the user page is still ignored by the backend — that is
upstream behaviour (`UpdateUser` never had a role argument; `UpdateRole` is a
separate repository method). Not changed by this patch.
