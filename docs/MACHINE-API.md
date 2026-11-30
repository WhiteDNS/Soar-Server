# Machine API v1

A stable account API for external managers, such as a sales panel that controls
several Soar servers. Clients and the tunnel protocol are unchanged.

## Compatibility promise

- Paths stay under `/api/machine/v1/`. The admin UI's own `/api/...` routes are
  internal and may change; the token cannot reach them.
- Field names in this document do not change. New optional fields may appear;
  callers must ignore fields they do not know.
- A breaking change gets a new `/api/machine/v2/` prefix beside v1.
- `TestMachineAPIContractV1` fails CI if a v1 field is renamed or removed.

## Token

- Panel: **Administrator account → Machine API token → Create new token**. It is
  shown once. Creating a new one revokes the old one; **Revoke token** removes it.
- Offline, with the service stopped: `soar-panel api-token --db /var/lib/soar-panel/panel.db`
  prints a new token; `--revoke` removes it.
- Only a SHA-256 digest is stored. Backups contain the digest.

Treat the token as an administrator password for accounts. Send it only over HTTPS
or a private network such as WireGuard.

## Requests

`Authorization: Bearer <token>` on the panel address, including its private access
path. A request with an `Authorization` header never uses the cookie session.

| Method | Path | Result |
| --- | --- | --- |
| GET | `info` | `{"api":"machine/v1","panel_version","max_accounts"}` |
| GET | `accounts` | `{"accounts":[Account]}` |
| POST | `accounts` | body `AccountInput`; `201` and `Account` |
| GET | `accounts/{id}` | `Account` |
| PUT | `accounts/{id}` | body `AccountInput` with current `revision`; `Account`; stale revision `409` |
| DELETE | `accounts/{id}` | `{"ok":true}` |
| POST | `accounts/{id}/reset` | new usage period; `Account` |
| POST | `accounts/{id}/rotate` | new tunnel key, old profiles stop working; `Account` |
| POST | `accounts/{id}/disconnect` | closes active sessions; `Account` |
| GET | `accounts/{id}/profiles` | `{"profiles":["soar://…", …]}`, preferred tunnel domain first |

Paths are relative to `/api/machine/v1/`. Errors are `{"error": "..."}` with
`400` invalid input, `401` bad token, `403` route outside v1, `404` unknown account,
`409` stale revision, `500` saved but runtime sync failed.

**Account**: `id`, `name`, `note`, `engines`, `enabled`, `status` (`active`,
`disabled`, `expired`, `exhausted`), `quota_bytes` (0 = unlimited), `upload_bytes`,
`download_bytes`, `expires_at` (Unix ms, 0 = never), `rate_bytes`, `stream_limit`,
`soar_session_limit`, `cotten_session_limit`, `masterdns_session_limit`, `revision`,
`usage_epoch`, `public_key`, `created_at`, `updated_at`, `last_seen`.

**AccountInput**: `name`, `note`, `engines`, `enabled`, `quota_bytes`, `expires_at`,
`rate_bytes`, `stream_limit`, optional session limits, `revision`. Unknown fields
return `400`.

## Notes for callers

- `POST accounts` is not idempotent. Store your own ID in `note`; after a timeout,
  list accounts and match `note` before retrying.
- Expiry and quota are enforced by the panel itself, also while the caller is offline.
- Installer probe accounts are hidden from this API.
