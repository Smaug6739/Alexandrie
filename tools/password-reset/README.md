# Admin password reset and user creation

Adds a **Reset password** action for instance administrators to the Alexandrie
admin panel, and makes the panel's **Create users** form and CSV import work
without SMTP by letting the admin set (or auto-generate) a password.
Built and tested against `v8.14.3`; this branch is based on current upstream
`main` (`v8.14.4`), where the touched admin files are identical.

## Why this is frontend-only

The backend already supports both operations:

- `PATCH /api/users/{id}/password` accepts a new password and skips the
  current-password check when the actor is an app admin resetting **another**
  user's password (`services/user.service.go`);
- `POST /api/users` hashes the supplied `password` and only falls back to the
  "set your password" email when that field is empty — hence the upstream panel,
  which never sends one, fails with `mail client is not initialized` on installs
  without SMTP.

No email and no SMTP are involved in either path, which makes them usable on
air-gapped installs. Upstream simply has no UI for them.

## What the patch adds

| File | Change |
|---|---|
| `app/pages/dashboard/admin/_modals/PasswordReset.vue` | new modal: password field, show/hide, **Generate password** (16 chars, all character classes, `crypto.getRandomValues`), **Copy** with an `execCommand` fallback for plain-HTTP origins, 8-72 character validation, one-time display of the new password |
| `app/pages/dashboard/admin/_modals/UserCreation.vue` | optional password field with **Generate**, optional `password` column in the CSV list, generated passwords for rows without one, and a **Credentials** block listing `username → password` for the accounts that were actually created |
| `app/helpers/password.ts` | shared password generator and clipboard helper (works on plain HTTP) |
| `app/pages/dashboard/admin/users/index.vue` | reset action in the row actions column, opens the modal |
| `app/pages/dashboard/admin/users/[id]/index.vue` | "Reset password" button on the user details page |
| `app/stores/admin.store.ts` | `resetPassword()` calling `PATCH users/{id}/password` |
| `app/stores/user.store.ts`, `app/stores/db_structures.d.ts`, `app/helpers/backups/Importer.ts` | pass the password through bulk creation and record which usernames succeeded |

The password is stored by the backend as a bcrypt hash, exactly like a normal
password change. Users with 2FA still need their authenticator code to sign in.

## Creating users from the panel

1. **Create users** on the admin dashboard.
2. Fill in username and email. Leave **Password** empty to get a generated
   password, or press **Generate** and adjust it (4-50 characters).
3. **Add to import list**, then **Import All**.

CSV import works the same way; the `password` column is optional:

```csv
username,email,firstname,lastname,totp_forced,password
jdoe,jane@example.com,Jane,Doe,false
petrov,petr@example.com,Petr,Petrov,false,MyPass-123
```

Rows without a password get a generated one. After the import, the
**Credentials** block shows username and password only for accounts that were
created successfully — copy them before closing the dialog, they are not stored
in readable form anywhere.

Note: `POST /api/users` returns 403 when `CONFIG_DISABLE_SIGNUP=true`, so create
accounts while signup is enabled. Password reset (`PATCH`) is not affected by
that flag.

## Build

Requirements: [bun](https://bun.sh) and network access to the npm registry.

```bash
cd tools/password-reset
./build-archive.sh
```

The script runs `bun install --frozen-lockfile`, `nuxt build`, writes a
`CUSTOM_BUILD` marker into `.output` and packs it into `frontend-output.tar.gz`.

Archive note: on Windows the build replaces some nested dependencies with
junctions that carry absolute `C:\...` targets. Archived as-is, they become
broken links on Linux, so the script packs with `tar -czh --hard-dereference`
(symlinks dereferenced, every file stored as a real entry).

## Deploy on an offline host

Copy the whole folder to the server (the PowerShell helper does this with a
checksum check):

```powershell
powershell -ExecutionPolicy Bypass -File .\upload-to-server.ps1 -Server <host>
```

Then install:

```bash
cd password-reset
sudo ./apply.sh                 # APP_DIR=/srv/alexandrie for a non-default stack
```

`apply.sh` unpacks the frontend to `/opt/alexandrie/frontend-custom/.output`,
writes `docker-compose.override.yml` with a read-only bind mount over
`/app/.output`, recreates the `frontend` service (`up -d --force-recreate`) and
verifies that the container reports the same build marker as the archive and
answers with HTTP 200.

The recreate is not optional: a bind mount pins the inode of the mounted
directory, while the previous build is renamed to `output-backup-*`. Without
recreating the container, Compose sees an unchanged config and the container
keeps serving the old files — the marker check would then fail. If you run an
older copy of `apply.sh`, fix it with:

```bash
cd /opt/alexandrie && docker compose up -d --force-recreate frontend
```

Why a mount instead of a rebuilt image: it needs no registry, no buildx and no
internet, applies in seconds and rolls back in seconds.

Rollback:

```bash
sudo ./rollback.sh
```

It removes the override (restoring a pre-existing one if it was backed up) and
restarts `frontend` on the stock image.

## Upgrading Alexandrie

Run `rollback.sh` **before** updating the images, otherwise the new image will
keep running with the old mounted frontend. Afterwards rebuild this patch for
the new version with `build-archive.sh` and apply it again.

## Layout

```
tools/password-reset/
├── apply.sh              # install: unpack + compose override + restart + verify
├── rollback.sh           # remove the patch
├── build-archive.sh      # rebuild the frontend and pack the archive
├── upload-to-server.ps1  # copy to a server over SSH with a checksum check
├── README.md
└── .gitignore            # ignores the build artifacts
```

`apply.sh` expects `frontend-output.tar.gz` (and optionally `SHA256SUMS.txt`)
in the same directory. Console messages of `apply.sh`/`rollback.sh` are kept as
they were in the original bundle.
