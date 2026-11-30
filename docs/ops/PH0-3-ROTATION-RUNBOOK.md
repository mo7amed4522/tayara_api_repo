# PH0-3 — Secret rotation runbook

Purpose: rotate every credential that was previously committed to this repository,
and move all of them to environment injection. Rotation is what protects the system;
history rewriting is optional and does not substitute for rotation.

## Order of rotation

Rotate in this order so that sign-in keeps working while the data plane moves:

1. `JWT_SIGNING_KEY` and `SUPER_ADMIN_KEY` — short-lived blast radius, forces re-login.
2. `AES_KEY` and provider keys (Stripe, PayPal, Tabby, Tamara, LLM, storage, FCM).
3. `MYSQL_PASSWORD` last — the database is the longest-lived connection and the
   highest-risk window for an outage.

## Generate new values

```
# JWT signing key (>= 32 chars)
openssl rand -base64 64

# Super-admin registration key
openssl rand -hex 32

# AES-256 key: must be EXACTLY 32 bytes. 32 hex chars == 32 ASCII bytes.
openssl rand -hex 16

# Firebase: Console -> Project Settings -> Service Accounts ->
# "Generate new private key". Download the new JSON; do not commit it.
```

MySQL (run against the server, not through the app):

```
mysql -u root -p
> ALTER USER 'root'@'%' IDENTIFIED BY '<new-strong-password>';
> FLUSH PRIVILEGES;
```

Redis: update the ACL / `requirepass` in the Redis configuration and restart, or use
`ACL SETUSER` on a running instance.

Third-party providers (Stripe, PayPal, Tabby, Tamara, LLM, R2/S3, FCM): issue a new
key in the provider console, deploy it, confirm traffic is healthy, then revoke the old
key.

## Where each secret is set

| Secret | Where |
| --- | --- |
| `JWT_SIGNING_KEY` | Orchestrator secret / secret manager, injected as an env var. |
| `AES_KEY` | Orchestrator secret. Must be exactly 32 bytes or the process refuses to boot. |
| `MYSQL_PASSWORD` | Orchestrator secret; the MySQL user password must be changed first. |
| `MONGO_PASSWORD`, `PGSQL_PASSWORD`, `REDIS_PASSWORD`, `SMTP_PASSWORD` | Orchestrator secret. |
| `FIREBASE_CREDENTIALS_FILE` | Path to a mounted secret file (never a repo file). |
| `FIREBASE_API_KEY` | Orchestrator secret. |
| Provider keys | Orchestrator secret; rotate at the provider first. |

None of these values are written into `config*.yaml`. The config files contain only
`${VAR}` placeholders, expanded by `core/viper.go` before unmarshalling.

## Deployment sequence

1. Stage the new values in the secret store.
2. Deploy the application with the new values. Confirm the process starts and every
   dependency reports healthy in the startup log.
3. Revoke the old value at the provider / database.
4. Watch error rates for one full business cycle before considering the rotation closed.

## Rollback window

Keep the old credentials valid for 24 hours after the new deploy. If the new value
fails, redeploy the previous secret and re-enable the old credential. After 24 hours,
revoke the old credential regardless of outcome.

## Verification after deploy

```
# Old DB password must fail
mysql -u root -p<OLD_PASSWORD>      # expect: access denied

# New DB password must succeed
mysql -u root -p<NEW_PASSWORD>      # expect: prompt accepted

# Old super-admin key must be rejected on the registration endpoint
curl -i -X POST https://<host>/api/register -H 'X-Admin-Key: <OLD_KEY>'   # expect 401/403
```

Also confirm:

- The app connects to MySQL, Redis, Mongo and Firebase (check the boot log).
- A token issued before rotation is rejected — users must sign in again.
- `curl -i https://<host>/swagger/index.html` returns 404 in production.

## Git history

`git filter-repo` is optional and only safe when the repository is private and every
clone is controlled. Rewriting history does **not** protect the system: the exposed
values must be rotated regardless. Treat rotation as mandatory and history rewriting
as a separate cleanup task.
