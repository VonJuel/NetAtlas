# NetAtlas

Self-hosted network mapper with a working IPv4 discovery stage. It includes a Go `net/http` API, SQLite persistence, and a React + TypeScript + Tailwind CSS interface with a Cytoscape.js topology canvas. The Go executable embeds the built interface and listens on `127.0.0.1:8080` by default.

This is **not the full MVP**. IPv4 scans, cancellation, device inventory, job history, and DOCX inventory export work. SNMP, ARP, LLDP/CDP links, monitoring and authentication remain future stages. Subnet creation and topology image export are disabled.

## Requirements

- Go 1.23+
- Node.js and npm for building the web interface only

## Run locally

```powershell
cd web
npm.cmd install
npm.cmd run build
cd ..
go run .
```

Open <http://127.0.0.1:8080>. The API health endpoint is <http://127.0.0.1:8080/api/v1/health>.

The database is created as `netatlas.db` in the current directory. Set `NETATLAS_DB` to use another path. Start a scan from **Scan manager**, or use the API:

```powershell
$body = @{ target = '192.168.1.0/24'; exclusions = @('192.168.1.1'); concurrency = 32; timeout_ms = 800 } | ConvertTo-Json
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:8080/api/v1/scans -ContentType application/json -Body $body
```

Targets accept individual IPv4 addresses, CIDR prefixes, and `start-end` ranges. `targets` can provide multiple ranges. A scan is limited to 1024 addresses; only one scan runs at a time. By default, targets must be within RFC 1918 private ranges, loopback, or IPv4 link-local. Set `NETATLAS_ALLOWED_CIDRS` to a comma-separated allowlist if needed. Discovery uses one ICMP echo and TCP connection attempts to ports 80, 443, 22, 445 and 3389 by default; API requests can provide custom `ports`. DNS names are resolved for responsive hosts. A missing response does not change an existing device to offline. ARP and SNMP are not yet implemented. Operating-system `ping` must be available for ICMP; TCP checks still work without it.

Open **Reports** and click **Download DOCX** to generate a current inventory document. An optional organization name can be entered first. A direct download link also appears after a scan completes. The document lists the detected devices, their IP addresses, names, categories, detection methods, and first and last successful responses. Fields not collected by the current scanner are explicitly described in the document. The same download is available at `GET /api/v1/reports/inventory?organization=...`.

For frontend development, start `go run .` in one terminal and `npm.cmd run dev` from `web` in another. Vite proxies `/api` to the Go server. For a standalone binary, run `go build -o netatlas.exe .` after the web build. Node.js is not needed to run the resulting binary.

For Docker, use `docker build -t netatlas .` and `docker run --rm -p 127.0.0.1:8080:8080 -v netatlas-data:/data netatlas`. The named volume persists SQLite data. The container binds internally to port 8080; the host mapping keeps this unauthenticated template local.

The built interface in `web/dist` is included so the Go binary can be built and run without Node.js. Rebuild it after changing `web/src`.

## Layout

```text
main.go                 HTTP process and embedded web assets
internal/api/            Versioned API handlers
internal/scanner/        IPv4 target validation and bounded probes
internal/storage/        SQLite schema and inventory
internal/report/         DOCX inventory generation
web/src/                React interface and topology canvas
web/dist/               Embedded web build output
web/vite.config.ts      Frontend build and API proxy
openapi.yaml             Current template API contract
Dockerfile              Multi-stage single-binary image
```

## Current API

| Endpoint | Response |
| --- | --- |
| `GET /api/v1/health` | Server status and version |
| `GET /api/v1/devices`, `GET /api/v1/devices/{id}` | Persisted inventory |
| `POST /api/v1/scans` | Queue background scan |
| `GET /api/v1/scans`, `GET /api/v1/scans/{id}` | Job history and progress |
| `POST /api/v1/scans/{id}/cancel` | Cancel a running scan |
| `GET /api/v1/topology` | Discovered devices, no links yet |
| `GET /api/v1/reports/inventory` | Current inventory as a DOCX download |
| `GET /api/v1/subnets`, `vlans`, `events` | Empty JSON arrays |
| Other `/api/v1/*` routes | `501 not_implemented` |

## Next implementation stages

1. ARP discovery on directly connected networks, interface data and richer identity reconciliation.
2. Read-only SNMP collection and evidence-based topology.
3. Authentication, monitoring and SSE events.

Before exposing the application beyond localhost, implement authentication and HTTPS as required by the specification. The template intentionally binds to localhost.

## Tests and CI/CD

Run the same checks locally before pushing:

```powershell
cd web
npm.cmd ci
npm.cmd run typecheck
npm.cmd test
npm.cmd run build
cd ..
go vet ./...
go test ./...
go build .
```

GitHub Actions tests the frontend, runs Go tests on Linux and Windows, runs the Go race detector on Linux, checks the committed `web/dist` bundle, cross-builds five standalone binaries, and smoke-tests the Docker image. A pushed `v*` tag publishes the binaries and SHA-256 checksums in a GitHub Release and publishes a tagged image to GHCR. Release publishing is not triggered by ordinary commits or pull requests.

## License

Apache License 2.0. See [LICENSE](LICENSE).
