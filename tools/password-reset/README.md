# Admin password reset

Adds a **Reset password** action for instance administrators to the Alexandrie
admin panel. Built and tested against `v8.14.3`; this branch is based on current
upstream `main` (`v8.14.4`), where the touched admin files are identical.

## Why this is frontend-only

The backend already supports the operation: `PATCH /api/users/{id}/password`
accepts a new password and skips the current-password check when the actor is an
app admin resetting **another** user's password (`services/user.service.go`).
No email and no SMTP are involved, which makes it usable on air-gapped installs
where mail is not configured. Upstream simply has no button for it.

## What the patch adds

| File | Change |
|---|---|
| `app/pages/dashboard/admin/_modals/PasswordReset.vue` | new modal: password field, show/hide, **Generate password** (16 chars, all character classes, `crypto.getRandomValues`), **Copy** with an `execCommand` fallback for plain-HTTP origins, 8-72 character validation, one-time display of the new password |
| `app/pages/dashboard/admin/users/index.vue` | reset action in the row actions column, opens the modal |
| `app/pages/dashboard/admin/users/[id]/index.vue` | "Reset password" button on the user details page |
| `app/stores/admin.store.ts` | `resetPassword()` calling `PATCH users/{id}/password` |

The password is stored by the backend as a bcrypt hash, exactly like a normal
password change. Users with 2FA still need their authenticator code to sign in.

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
`/app/.output`, restarts only the `frontend` service and verifies that the
container sees the marker and answers with HTTP 200.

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
