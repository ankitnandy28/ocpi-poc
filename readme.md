# OCPI Proof of Concept

A Go proof of concept that simulates OCPI communication between a Charge Point Operator (CPO) and an e-Mobility Service Provider (eMSP).

The project runs **exactly two application servers**. Both applications use the Echo framework. OCPI protocol request handling lives under `internal/`; each `cmd/*/main.go` is limited to startup and dependency wiring.

This is a learning POC, not a production or fully OCPI-compliant system. The current runtime advertises OCPI 2.3.0. The selected OCPI 2.2.1 reference should be treated as the protocol baseline for a later version-alignment pass; this refactor does not silently change the advertised protocol version.

## Applications

| Application | Port | Framework | Responsibilities |
|---|---:|---|---|
| `cmd/mock-cpo` | 8081 | Echo v5 | Local CPO APIs, OCPI Discovery, Credentials receiver, Locations sender, Swagger |
| `cmd/mock-emsp` | 8083 | Echo v5 | OCPI Discovery, Credentials client, Locations receiver, local eMSP APIs, Swagger |

There is no standalone `ocpi-server` application or port 8080.

## Prerequisites

- Go 1.27.3 or a compatible newer Go toolchain, as specified by `go.mod`.
- Optional: `swag` from [swaggo/swag](https://github.com/swaggo/swag) if regenerating Swagger files from annotations.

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

## Main project structure

```text
ocpi-poc/
├── cmd/
│   ├── mock-cpo/
│   │   └── main.go              # Startup and dependency wiring only
│   └── mock-emsp/
│       └── main.go              # Startup and dependency wiring only
├── internal/
│   ├── config/                  # Hosts, ports, tokens and party identity
│   ├── cpo/                     # Mock CPO data generation
│   ├── credentials/             # CPO Credentials store, validation and handlers
│   ├── discovery/               # CPO OCPI Discovery handlers
│   ├── emsp/                    # eMSP client, registration, Discovery and receivers
│   ├── location/                # Local CPO Locations and OCPI Locations sender
│   ├── models/                  # Shared DTOs and domain structures
│   └── server/                  # Echo application composition and route registration
├── docs/
│   ├── cpo/                     # CPO Swagger JSON, YAML and embedded spec
│   └── emsp/                    # eMSP Swagger JSON, YAML and embedded spec
├── go.mod
└── start-all.ps1
```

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

- Credentials and location receiver data are stored in memory and reset when the relevant application restarts.
- Demo tokens are fixed and are not suitable for production.
- Only a subset of OCPI is implemented. Locations and Credentials are the current focus; Sessions, CDRs, Tariffs, Commands and other modules are not complete.
- Both local sample applications use in-memory data rather than PostgreSQL.
- This is a POC and has not been certified as OCPI-compliant.
