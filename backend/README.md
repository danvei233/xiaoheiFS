# Cloud VPS Console Backend

## Run

```bash
go run ./cmd/server
```

## First installation

Serve the frontend build from `static/` and open `/install/` before allowing public access. Choose a writable SQLite file or an empty MySQL or PostgreSQL database. The SQL account needs permission to create and migrate tables and indexes. Relative SQLite paths resolve against the configuration directory.

The wizard checks connectivity, initializes the database, saves the configuration and writes `install.lock`. The same process then activates the site. Wait until `GET /api/v1/install/status` reports both `installed` and `ready` as true before opening the custom admin URL. Keep the lock and configuration together across upgrades. Protect the configuration file because it contains database credentials and generated secrets.

For integration tests, use disposable empty databases only. Set `XIAOHEI_TEST_MYSQL_DSN` and `XIAOHEI_TEST_POSTGRES_DSN` and run `go test ./internal/adapter/http -run TestInstallRun -count=1`. SQLite runs without environment variables.

## Config file (YAML)

Backend supports a local YAML config file for basic settings (bind address, site domain, DB, etc.).

Load order (later wins):

1) Defaults
2) Config file (`app.config.yaml`, then `app.config.yml`, then legacy `app.config.json`)
3) Environment variables (remove conflicting `APP_DB_*` overrides before using the wizard)

Example `app.config.yaml`:

```yaml
addr: ":8080"
api_base_url: "http://localhost:8080"
db:
  type: "sqlite"
  path: "./data/app.db"
  dsn: ""
```

Notes:

- `jwt_secret` is auto-generated on first run if missing, and written into the config file.
- The installer (`POST /api/v1/install`) creates the first admin user in the database (password stored as a bcrypt hash); admin credentials are not stored in the config file.
- Integration settings (e.g. automation base URL / API key) are stored in the database `settings` table and can be managed from the admin APIs/UI.

## Docs

```bash
go run ./cmd/tools/gendocs
```

This updates `docs/openapi.yaml` and `docs/api.md`.

Plugin system (go-plugin GRPC + protobuf) migration notes: `docs/plugin-system-migration.md`.

## Examples

See `examples/curl.md`.
