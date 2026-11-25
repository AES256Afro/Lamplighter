# Lamplighter operations

## 1. Startup

Docker (recommended):

```bash
cp .env.example .env          # set POSTGRES_PASSWORD; optionally an LLM key
docker compose up -d --build
docker compose logs lamplighter | grep "Setup token"
```

Open `http://localhost:8787`. The first visit to `/setup` asks for the one-time setup
token printed at startup (`[auth] no admin password is set. Setup token for the /setup
page: ...` in `server/auth.go`).

From source (no embedded UI):

```bash
go run ./cmd/artex                       # backend only, 127.0.0.1:8787
cd web && npm run dev                    # UI on :5173, /api proxied to the backend
# or: ./dev.sh                           # both, plus the traffic proxy on :8788
```

The process prints one `[config] snapshot {...}` line at startup. It is the authoritative
record of the effective configuration: config path, DSN source and **redacted** DSN,
data/skill/key directories, listen address, proxy, noise profile, untrusted-output
boundary and trusted proxies. No password or token value is ever logged there.

## 2. Configuration precedence

| Setting | Resolution order | Code |
| --- | --- | --- |
| Config file | `LAMPLIGHTER_CONFIG` → `./config.json` → `config.json` next to the binary | `config.Path` |
| PostgreSQL DSN | `LAMPLIGHTER_PG_DSN` → `LAMPLIGHTER_PG_HOST` / `LAMPLIGHTER_PG_PORT` / `LAMPLIGHTER_PG_USER` / `LAMPLIGHTER_PG_PASSWORD` / `LAMPLIGHTER_PG_DBNAME` / `LAMPLIGHTER_PG_SSLMODE` → `database.dsn` → assembled `host/port/user/password/dbname` | `config.PostgresDSN` |
| Skill directory | `LAMPLIGHTER_SKILL_DIR` → `skill_dir` → `<binary dir>/skills` | `config.SkillDir` |
| JWT / secret key directory | `LAMPLIGHTER_JWT_KEY_DIR` → `<binary dir>` (never the browsable data dir) | `config.KeyDir` |
| Secret encryption key | `LAMPLIGHTER_SECRET_KEY` → `<key dir>/secret.key` → newly generated key file | `db.InitSecrets` |
| Noise profile | `LAMPLIGHTER_NOISE_PROFILE` (`off` default; `quiet`, `balanced`, `aggressive`), also settable in UI | `egress.ProfileFromEnv` |
| Untrusted-output boundary | on by default; `LAMPLIGHTER_UNTRUSTED_BOUNDARY=0\|false\|off\|no` disables it | `agent/untrusted_boundary.go` |
| Trusted proxies for login rate limit | `LAMPLIGHTER_TRUSTED_PROXIES` (comma-separated IPs/CIDRs; empty trusts none) | `server.ParseTrustedProxies` |
| Target user agent | `LAMPLIGHTER_TARGET_USER_AGENT` (applied by non-`off` noise profiles) | `egress.ProfileByName` |
| Budgets | `LAMPLIGHTER_TASK_BUDGET_TOKENS` / `_TURNS`, `LAMPLIGHTER_INTENT_BUDGET_TOKENS` / `_TURNS` | `agent/budget.go` |
| Live model judge test | `LAMPLIGHTER_REVIEW_LIVE_CONFIG` (opt-in integration test only) | `server/intercept_live_test.go` |

Agent profiles, providers, notifications and other runtime settings live in the database
and are edited in **System → LLM / Settings / Notify**, not in `config.json`.

## 3. Backup and restore

```bash
scripts/lamplighter-backup.sh             # database, data/ and keys/, 14 rotations of each
scripts/lamplighter-backup.sh --keep 30
```

It writes three files that share one timestamp into `backups/`, readable only by their owner:

| File | Holds |
| --- | --- |
| `artex-db-<ts>.sql.gz` | The database, dumped inside the `postgres` service by `scripts/backup.sh` |
| `artex-data-<ts>.tar.gz` | `data/`. The traffic index is a snapshot taken with SQLite's backup call inside the `artex` container, because copying a database the server is writing can give a file that does not open |
| `lamplighter-keys-<ts>.tar.gz` | `keys/`. `secret.key` opens the stored secrets; `jwt.key` signs sessions |

Run it as a user that can read `data/` (root on Linux: the container writes it). Copy `backups/`
off the computer, and keep the keys archive apart from the other two: together they open every
stored secret.

Restore:

```bash
scripts/lamplighter-restore.sh latest            # or a timestamp
scripts/lamplighter-restore.sh <ts> --db-only    # leave data/ and keys/ alone
```

It checks that each archive can be read, stops the `artex` service, dumps the current database to
`backups/before-restore-<now>-db.sql.gz`, drops the database, creates it empty and loads the dump
(stopping at the first error), moves `keys/` and `data/` aside as `*.before-restore-<now>`, unpacks
the archived ones and starts `artex`. Nothing moved aside is deleted; remove those copies once the
restored program works. `--help` lists the options.

Do not load a dump into a running stack with `psql`. Startup has already created the schema and
its seeded rows, so every table that has rows (settings, agents, intercept rules, MCP servers) is
skipped, and `psql` reports success anyway.

`scripts/backup.sh` alone still dumps only the database (`--with-data` adds `data/`, copied as
it is, and never `keys/`).

## 4. Key rotation

- **`jwt.key`** — signing key for the 7-day HS256 session tokens. Replacing it
  invalidates every existing session; all users must log in again. Existing key files
  are never overwritten by startup (`loadOrCreateJWTKey`).
- **`secret.key`** (or `LAMPLIGHTER_SECRET_KEY`) — AES-256-GCM key for API keys, MCP env,
  task credentials and captured auth headers. Startup never overwrites an existing key.
  If it changes, values sealed under the old key cannot be decrypted (the code returns
  an error rather than leaking ciphertext as plaintext) and startup refuses to go on.
  To change the key, or after `secret.key` was replaced by mistake, start once with the
  old key in `LAMPLIGHTER_SECRET_KEY_PREVIOUS` (base64 or hex, as `secret.key` holds it):
  startup opens each stored secret under the old key, seals it again under the current
  one and logs how many it re-sealed. Remove the variable after that start. A value that
  opens under neither key stops startup and nothing is rewritten.

Plan a short maintenance window for either rotation.

## 5. Diagnostics and local verification

- `GET /api/health` — liveness, build version and provider health.
- `GET /api/logs`, `GET /api/logs/stream` — live backend log sink; the UI shows it under
  **System → Logs**. The startup snapshot line is here too.
- `scripts/verify.sh` — reproduces the CI checks locally (gofmt, build, vet, tests,
  web type-check and unit tests, shellcheck, python checks). `--full` adds `-race` and
  the web static build; `--go-only` / `--web-only` narrow the run.
- `./scripts/backup.sh --help` — backup options.

When Postgres is not configured, database-dependent tests skip themselves; that is
expected. Set `LAMPLIGHTER_PG_DSN` to run them. CI uses `go test -p 1 ./...` because test
packages share a Postgres service and use suffixed per-package databases
(`SuffixTestDatabase`).
