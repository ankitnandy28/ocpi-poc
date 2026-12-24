# OCPI Proof of Concept

A Go proof of concept that simulates OCPI communication between a Charge Point Operator (CPO) and an e-Mobility Service Provider (eMSP).

The project runs **exactly two application servers**. Both applications use the Echo framework. OCPI protocol request handling lives under `internal/`; each `cmd/*/main.go` is limited to startup and dependency wiring.

This is a learning POC, not a production or fully OCPI-compliant system. The current runtime advertises OCPI 2.2.1. The supported version is defined once in `internal/models/ocpi_version.go` and is shared by both applications. This is a focused version-alignment step, not a claim of full OCPI compliance.

## Applications

| Application | Port | Framework | Responsibilities |
|---|---:|---|---|
| `cmd/mock-cpo` | 8081 | Echo v5 | Local CPO APIs, OCPI Discovery, Credentials receiver, Locations sender, Swagger |
| `cmd/mock-emsp` | 8083 | Echo v5 | OCPI Discovery, Credentials client, Locations receiver, local eMSP APIs, Swagger |

There is no standalone `ocpi-server` application or port 8080.

## Prerequisites

- Go 1.27.3 or a compatible newer Go toolchain, as specified by `go.mod`.
- Docker Desktop with Docker Compose (only if you want to run the optional PostgreSQL foundation).
- Optional: `swag` from [swaggo/swag](https://github.com/swaggo/swag) if regenerating Swagger files from annotations.

## Optional PostgreSQL foundation (Increment 4)

This increment adds a PostgreSQL connection pool, an embedded migration runner, an initial schema, and Docker Compose for a local database. The CPO and eMSP attempt the database connection only when `DATABASE_URL` is set. If it is not set, the existing in-memory demo continues to work.

**Important:** the database connection and schema are prepared, but the Credentials and Locations stores are not yet wired to PostgreSQL in this increment. The current request handlers still use the existing in-memory stores. The next increment will add repositories and connect those stores to the database.

First download the new Go dependency and update checksums:

```powershell
go mod tidy
```

Start PostgreSQL:

```powershell
docker compose up -d postgres
```

In each application terminal, configure the connection URL before starting the server:

```powershell
$env:DATABASE_URL = "postgres://ocpi_user:ocpi_demo_password@localhost:5432/ocpi_poc?sslmode=disable"
```

When `DATABASE_URL` is configured, each application verifies the connection and applies any pending embedded migrations before starting its Echo server. The migration runner uses a PostgreSQL advisory lock so the CPO and eMSP do not race to apply the same schema on startup.

The local Compose credentials are for demonstration only. Do not use them in production. `docker compose down` stops the database while retaining its volume; `docker compose down -v` also deletes the database volume and its data.

## Run the applications

From the project root, start Mock CPO first:

```powershell
go run .\cmd\mock-cpo
```

In a second terminal, start Mock eMSP:

```powershell
go run .\cmd\mock-emsp
```

Mock eMSP starts its Echo listener before running the outbound Credentials registration flow. This allows the CPO to discover the eMSP's `/ocpi/versions` and Version Details endpoints during registration.

Alternatively, start both applications in separate PowerShell windows:

```powershell
powershell -ExecutionPolicy Bypass -File .\start-all.ps1
```

## Swagger documentation

| Application | Swagger UI | Raw specification |
|---|---|---|
| Mock CPO | http://localhost:8081/swagger/index.html | `docs/cpo/cpo_swagger.json` / `docs/cpo/cpo_swagger.yaml` |
| Mock eMSP | http://localhost:8083/swagger/index.html | `docs/emsp/swagger.json` / `docs/emsp/swagger.yaml` |

The CPO Swagger interface includes the OCPI Discovery, Credentials and Locations sender operations. The eMSP Swagger interface includes its Discovery operations, Locations receiver resources and local demonstration APIs.

## Understanding the code

For a guided explanation of the application startup sequence, package responsibilities, OCPI request flows, token handling, PostgreSQL persistence, and test strategy, start with [CODE-GUIDE.md](CODE-GUIDE.md). The guide is written to help a developer trace a request from an Echo route through its handler, service/store, and persistence layer.

## Main project structure

```text
ocpi-poc/
├── cmd/
│   ├── mock-cpo/
│   │   └── main.go              # Startup and dependency wiring only
│   └── mock-emsp/
│       └── main.go              # Startup and dependency wiring only
├── internal/
│   ├── config/                  # Hosts, ports, tokens, party identity and database URL
│   ├── database/                # PostgreSQL pool, embedded migrations and schema
│   ├── cpo/                     # Mock CPO data generation
│   ├── credentials/             # CPO Credentials store, validation and handlers
│   ├── discovery/               # CPO OCPI Discovery handlers
│   ├── emsp/                    # eMSP client, registration, Discovery and receivers
│   ├── location/                # Local CPO Locations and OCPI Locations sender
│   ├── models/                  # Shared DTOs and domain structures
│   ├── repository/              # PostgreSQL repositories for charging data and Credentials
│   ├── security/                # AES-GCM encryption and token-hash helpers
│   └── server/                  # Echo application composition and route registration
├── docs/
│   ├── cpo/                     # CPO Swagger JSON, YAML and embedded spec
│   └── emsp/                    # eMSP Swagger JSON, YAML and embedded spec
├── go.mod
└── start-all.ps1
```

See `CODE-GUIDE.md` for the request-flow walkthrough and an explanation of how these packages work together.

## Configuration

The following environment variables can override demo defaults:

| Variable | Default | Purpose |
|---|---|---|
| `CPO_HOST` | `localhost` | Host used in the CPO's public URLs |
| `CPO_PORT` | `8081` | Mock CPO listening port |
| `EMSP_HOST` | `localhost` | Host used in the eMSP's public URLs |
| `EMSP_PORT` | `8083` | Mock eMSP listening port |
| `OCPI_TOKEN` | `emsp secret token 123` | Shared bootstrap token for this local POC |
| `OCPI_COUNTRY_CODE` | `IN` | CPO party country code |
| `OCPI_PARTY_ID` | `DEM` | CPO party ID |
| `DATABASE_URL` | unset | PostgreSQL connection string; enables persistence |
| `OCPI_ENCRYPTION_KEY` | unset | Base64-encoded 32-byte AES-256 key; required with PostgreSQL |
| `EMSP_BOOTSTRAP_TOKEN` | unset | eMSP bootstrap token for the alternative CPO-initiated Credentials handshake |
| `CPO_AUTO_REGISTER` | false | Explicit opt-in for the alternative CPO-initiated handshake |
| `EMSP_AUTO_REGISTER` | true | Controls the default eMSP-initiated handshake |

The eMSP receiver token is a demonstration value (`TOKEN_B`) in this POC. Do not use the fixed demo tokens in production.

## Tests

Run all project tests from the project root:

```powershell
go test ./...
```

The tests cover the Echo routes, discovery, Credentials validation and registration, pagination, and eMSP receiver stores/handlers.

## Stopping

Press **Ctrl+C** in each application's terminal window.

## Limitations

- With PostgreSQL enabled, CPO/eMSP charging data and CPO/eMSP registration state are restored after application restarts. Without `DATABASE_URL`, the in-memory demo mode remains available.
- The eMSP receiver token remains a fixed demonstration value and is not suitable for production.
- Only a subset of OCPI is implemented. Locations and Credentials are the current focus; Sessions, CDRs, Tariffs, Commands and other modules are not complete.
- This is a POC and has not been certified as OCPI-compliant.

## OCPI transport requirements in this increment

The two demo applications now require an Authorization token plus both `X-Request-ID` and `X-Correlation-ID` on OCPI Versions and version-details requests. The CPO Credentials and Locations sender routes use the same CPO token middleware. The eMSP uses its receiver token for Versions, version-details, and Locations receiver routes. Successful OCPI responses echo the request and correlation IDs.

Outbound eMSP OCPI client requests and CPO peer-discovery requests generate UUIDv4 values for both message-ID headers when the caller has not supplied them.

The project remains a focused demo POC. PostgreSQL-backed charging-data and Credentials persistence are available in Increment 6; full OCPI module coverage and production hardening remain outstanding.

## OCPI security and message-ID handling

Both applications now protect their OCPI Versions and version-details endpoints with the respective OCPI receiver token. CPO Credentials and Locations endpoints continue to use the CPO token middleware; eMSP Locations receiver endpoints use the eMSP receiver token.

OCPI endpoints require `X-Request-ID` and `X-Correlation-ID`. Successful responses echo both values. Configuration-module 400/401 responses omit message-routing headers as specified; Locations data-module responses echo message IDs when supplied. Outbound eMSP client requests and CPO peer-discovery requests generate UUIDv4 message IDs when they are not supplied by the caller.

Run `go test -count=1 ./...` and `go vet ./...` with the project's supported Go toolchain before using this increment.


## Increment 4 — PostgreSQL foundation

- Added `internal/database` with a pgx connection pool, connectivity check, embedded SQL migrations, migration tracking, and a PostgreSQL advisory lock.
- Added `compose.yaml` for a local PostgreSQL 17 container with a persistent Docker volume and readiness check.
- Added initial tables for CPO peer credentials, CPO Locations/EVSEs/Connectors, eMSP registration, and eMSP Locations/EVSEs/Connectors.
- Added optional startup wiring to both applications. With no `DATABASE_URL`, they continue using the previous in-memory mode. With a URL, they connect and apply migrations before starting.
- **Not yet completed:** repositories and handlers do not read/write these tables. The database is a connection/schema foundation only; application data persistence is the next increment.

## PostgreSQL-backed charging data (Increment 5)

When `DATABASE_URL` is configured, the Mock CPO seeds its demo charging locations into PostgreSQL only if its CPO Locations table is empty, then serves the persisted records on subsequent starts. The Mock eMSP restores its cached Locations at startup and persists complete Locations (including EVSEs and Connectors) received through its local Locations pull endpoint or OCPI receiver PUT/PATCH handlers.

This was the Increment 5 state. Increment 6 adds encrypted PostgreSQL persistence and restart restoration for Credentials registration tokens; see `INCREMENT-6-NOTES.md`.


## PostgreSQL persistence (Increment 5)

When `DATABASE_URL` is set, CPO Locations are seeded once and loaded on later starts. The eMSP persists Locations, EVSEs and Connectors received through its local pull endpoint and OCPI receiver endpoints.

## Persistent Credentials (Increment 6)

When PostgreSQL is enabled, both applications also persist their Credentials registration state. Peer tokens and CPO-issued tokens are encrypted at rest with AES-256-GCM; SHA-256 token hashes are retained for authentication verification. Both applications require the same `OCPI_ENCRYPTION_KEY`, a standard-base64-encoded 32-byte key. Migration 005 adds encrypted storage for the CPO-issued token so Credentials GET can return the correct token after restart.

Generate the key once in PowerShell and persist it in the current Windows user environment:

```powershell
$keyBytes = New-Object byte[] 32
$rng = New-Object System.Security.Cryptography.RNGCryptoServiceProvider
$rng.GetBytes($keyBytes)
$rng.Dispose()
$key = [Convert]::ToBase64String($keyBytes)
[Environment]::SetEnvironmentVariable("OCPI_ENCRYPTION_KEY", $key, "User")
$env:OCPI_ENCRYPTION_KEY = $key
```

Use the same key for both processes and every restart. Keep it out of Git and back it up securely. Losing it makes stored registration tokens unrecoverable. Existing databases created by Increment 4/5 already contain the required `cpo_peer_credentials` and `emsp_registration` tables; no destructive migration is required.

After starting each new PowerShell window, load the user-scoped key with:

```powershell
$env:OCPI_ENCRYPTION_KEY = [Environment]::GetEnvironmentVariable("OCPI_ENCRYPTION_KEY", "User")
$env:DATABASE_URL = "postgres://ocpi_user:ocpi_demo_password@localhost:5432/ocpi_poc?sslmode=disable"
```

On normal restarts, CPO restores its registered peer and eMSP restores its registered CPO token, so the eMSP skips automatic Credentials re-registration. See `INCREMENT-6-NOTES.md` for verification commands and remaining limitations.


## Symmetric eMSP Credentials receiver (Increment 7)

The eMSP now exposes its own OCPI 2.2.1 Credentials receiver at
`/ocpi/2.2.1/credentials` with GET, POST, PUT and DELETE. The receiver validates
the incoming bootstrap/current token, discovers the registering peer's
Versions and module endpoints, and rotates the token it issues on PUT. Incoming
peer Credentials and both tokens are persisted in PostgreSQL; token values are
encrypted with the existing `OCPI_ENCRYPTION_KEY` and checked with SHA-256
digests when restored.

The eMSP's Version Details response now advertises both Credentials and
Locations receiver endpoints. The original eMSP-to-CPO registration and
Locations flow remains unchanged.


### Reverse CPO-to-eMSP Credentials handshake (Increment 8)

The CPO can optionally initiate its own symmetric Credentials registration with the eMSP. Configure the eMSP's out-of-band bootstrap token in the CPO process using `EMSP_BOOTSTRAP_TOKEN`. The CPO discovers the eMSP Versions and Credentials RECEIVER endpoints, POSTs its own Credentials, and persists the CPO-sent token plus the eMSP-issued response token encrypted with `OCPI_ENCRYPTION_KEY`.

```powershell
$env:CPO_AUTO_REGISTER = "true"
$env:EMSP_BOOTSTRAP_TOKEN = "TOKEN_B"
go run .\cmd\mock-cpo
```

This option is disabled by default and requires both `CPO_AUTO_REGISTER=true` and `EMSP_BOOTSTRAP_TOKEN`. A single OCPI Credentials handshake exchanges tokens in both directions; the CPO sender is an alternative initiation path, not a second handshake needed for the normal eMSP-initiated demo. For an isolated alternative CPO-initiated demo, create a separate PostgreSQL database and set `EMSP_AUTO_REGISTER=false` in the eMSP process as described in `INCREMENT-8-NOTES.md`. Do not enable both senders at once. When PostgreSQL is enabled, the new `cpo_emsp_registration` table is created by migration `003_cpo_emsp_registration.sql`. On subsequent starts, a completed CPO-to-eMSP registration is restored and the sender does not POST again.



## CPO Credentials sender lifecycle (Increment 9)

The CPO Credentials sender now supports all four outbound Credentials operations:

- `GetCredentials` discovers the peer Credentials endpoint, retrieves the peer's current Credentials object, and refreshes the locally persisted peer token.
- `Register` performs the initial POST credentials exchange (implemented in Increment 8).
- `UpdateCredentials` stages a replacement CPO token, temporarily accepts both old and pending tokens during peer validation, sends PUT using the current eMSP-issued token, and promotes both replacement tokens only after a successful response. Migration `004_cpo_sender_token_rotation.sql` persists the staged token encrypted at rest.
- `Unregister` sends DELETE to the peer and removes local CPO sender registration state only after the peer confirms success.

These sender operations are internal service methods and are covered by service-level tests; this increment does not expose unauthenticated administrative HTTP routes for invoking them. If a PUT transport failure occurs, the request outcome can be ambiguous, so the pending token is retained rather than discarded automatically. Operator reconciliation is required before retrying in that case.

To exercise the sender lifecycle tests on Windows:

```powershell
go test -count=1 -run 'TestCredentialsSender(GetUpdateAndUnregister|Registration)$|TestPeerRegistrationStore(TokenRotation|CanCancelTokenRotation)$' ./internal/cpo
```

To verify the new migration is applied to an existing demo database, start either application with the usual `DATABASE_URL` and `OCPI_ENCRYPTION_KEY`, then run:

```powershell
docker compose exec postgres psql -U ocpi_user -d ocpi_poc -c "SELECT column_name FROM information_schema.columns WHERE table_name='cpo_emsp_registration' AND column_name LIKE 'pending_sent_token_%' ORDER BY column_name;"
```

The query should return `pending_sent_token_ciphertext` and `pending_sent_token_hash`.

## Repeatable Windows demo

After configuring `OCPI_ENCRYPTION_KEY` once and ensuring Docker Desktop is available, run the project-level launcher from PowerShell:

```powershell
.\demo.ps1
```

The script starts the PostgreSQL Compose service, launches Mock CPO and Mock eMSP in separate PowerShell windows, waits for the eMSP registration state, and retrieves charging Locations as a smoke test. It does not generate or rotate the encryption key. Use `-SkipDocker` when PostgreSQL is already running and `DATABASE_URL` points to it.

For a complete code verification, run:

```powershell
go test -count=1 ./...
go vet ./...
gofmt -l .
```


## Increment 11 — OCPI 2.2.1 audit updates

Increment 11 adds encrypted persistence for the CPO-issued Credentials token, retires the bootstrap token after a registration is established, makes CPO Credentials GET return the token issued in either registration direction, tightens Locations pagination validation, corrects the eMSP receiver Unknown Token status to OCPI 2004, and updates the typed CPO Swagger response schemas. See `INCREMENT-11-NOTES.md` for migration and verification details.

**Existing registration note:** migration 005 preserves existing hash-only rows and their authentication. Since a one-way hash cannot recover the original token, an old CPO registration must complete an authenticated Credentials PUT rotation before CPO Credentials GET can return the token. The migration does not delete registrations or charging data.
