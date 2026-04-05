# DockDrop

DockDrop is a polished local file sharing app for macOS built in Go. It turns any folder on your Mac into a clean browser-based share with drag-and-drop uploads, QR-powered phone access, expiring share links, and a presentation-ready UI that looks good in screenshots, demos, and a public GitHub portfolio.

It is designed as a single lightweight binary with pragmatic Clean Architecture boundaries, streaming uploads, and a minimal dependency footprint.

## Highlights

- Single-binary Go application
- Modern browser UI with a premium minimal aesthetic
- QR code on the homepage for fast phone access
- Drag-and-drop uploads with streaming writes to disk
- Folder browsing, downloads, deletion, and folder creation
- File size, file type, and modified time in the listing
- Expiring share links for files and folders
- ZIP download support for folders
- Optional Basic Auth
- Optional local-network-only access control
- Friendly startup logs with detected LAN URLs
- Graceful shutdown and structured request logging

## Product Demo Notes

DockDrop is suitable for:

- portfolio screenshots
- recruiter demos
- GitHub showcase repositories
- internal tool demos
- client handoff prototypes that need to feel production-ready

## Screenshots

Suggested screenshot paths are documented in [docs/screenshots/README.md](docs/screenshots/README.md).

Recommended captures:

- `docs/screenshots/dockdrop-home-light.png`
- `docs/screenshots/dockdrop-home-dark.png`
- `docs/screenshots/dockdrop-share-link.png`
- `docs/screenshots/dockdrop-mobile.png`

## Features

- Browse a shared root directory and navigate nested folders
- Download files directly from the browser
- Upload multiple files with drag-and-drop
- Create folders from the web interface
- Delete files and folders with confirmation
- Show file type, file size, and last modified time
- Generate expiring share links with QR codes
- Download folders as ZIP archives
- Display all usable local access URLs on startup
- Render a mobile-friendly interface for phones on the same Wi-Fi

## Build

Build a release-style binary with version metadata:

```bash
make build
```

The binary will be created at:

```text
./bin/dockdrop
```

Build manually:

```bash
go build -trimpath -ldflags "-s -w" -o ./bin/dockdrop ./cmd/server
```

## Run

Run with defaults:

```bash
./bin/dockdrop
```

The default behavior is:

- shared directory: current working directory
- host: `0.0.0.0`
- port: `8080`
- local-only mode: enabled

Open one of the printed URLs, for example:

```text
http://localhost:8080
http://192.168.1.20:8080
```

## Example CLI Usage

Serve the current directory:

```bash
./bin/dockdrop
```

Serve a custom folder:

```bash
./bin/dockdrop -root ~/Downloads
```

Use a custom port:

```bash
./bin/dockdrop -port 9090
```

Protect access with Basic Auth:

```bash
./bin/dockdrop -username share -password 'secret-password'
```

Disable local-network restriction:

```bash
./bin/dockdrop -local-only=false
```

Use loopback-only access:

```bash
./bin/dockdrop -host 127.0.0.1
```

## Makefile Targets

- `make build` builds `./bin/dockdrop` with version metadata
- `make run` runs the app with build metadata injected
- `make test` runs unit tests
- `make fmt` formats Go source files
- `make tidy` runs `go mod tidy`
- `make clean` removes `./bin`

## Configuration

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-root` | current directory | Directory to share |
| `-host` | `0.0.0.0` | Interface to bind |
| `-port` | `8080` | HTTP port |
| `-username` | empty | Basic Auth username |
| `-password` | empty | Basic Auth password |
| `-local-only` | `true` | Allow only private/loopback clients |
| `-share-ttl` | `24h` | Expiration for generated share links |

### Environment Variables

An example file is provided in [.env.example](.env.example).

Supported variables:

- `SHARE_QR_ROOT`
- `SHARE_QR_HOST`
- `SHARE_QR_PORT`
- `SHARE_QR_USERNAME`
- `SHARE_QR_PASSWORD`
- `SHARE_QR_LOCAL_ONLY`
- `SHARE_QR_SHARE_TTL`

## Project Tree

```text
.
├── cmd/
│   └── server/
│       └── main.go
├── docs/
│   └── screenshots/
│       └── README.md
├── internal/
│   ├── config/
│   ├── delivery/
│   │   └── http/
│   ├── domain/
│   ├── infrastructure/
│   ├── platform/
│   └── usecase/
├── web/
│   ├── static/
│   └── templates/
├── .env.example
├── .gitignore
├── Makefile
├── README.md
├── go.mod
└── go.sum
```

## Architecture Overview

DockDrop follows pragmatic Clean Architecture.

### `internal/domain`

Core rules and entities such as entries, directories, share metadata, and path validation live here. This layer has no dependency on HTTP, the concrete filesystem implementation, or third-party libraries.

### `internal/usecase`

Application services coordinate business rules:

- browse directories
- upload files
- create folders
- delete entries
- create expiring share links
- resolve shared downloads
- stream folder ZIP archives

Ports for file storage, share storage, token generation, and time are defined here so the use cases stay testable.

### `internal/delivery/http`

HTTP handlers, page view models, and template rendering live here. The delivery layer is thin: it converts requests into use case calls and maps domain/use case errors into user-facing responses.

### `internal/infrastructure`

Concrete adapters live here:

- filesystem storage
- in-memory share link store
- QR code generation
- auth middleware
- HTTP server middleware and logging

### `internal/platform`

Runtime and platform helpers live here, including local IP discovery and build/version metadata.

Dependency direction points inward:

```text
cmd/server -> delivery/usecase/infrastructure
delivery -> usecase/domain
infrastructure -> usecase/domain
domain -> standard library only
```

## Security Notes

- Paths are sanitized and normalized before filesystem operations
- Directory traversal outside the configured root is blocked
- Symlinks are not exposed in directory listings
- Local-only mode restricts access to loopback/private clients
- Basic Auth can be enabled with `-username` and `-password`
- Uploaded filenames are sanitized before writing
- Share links expire automatically
- Share links are stored in memory only and disappear when the process exits

## Version Metadata

DockDrop supports build-time version injection through `ldflags`.

Example:

```bash
go build -trimpath \
  -ldflags "-s -w \
    -X 'share-qr/internal/platform.Version=v1.0.0' \
    -X 'share-qr/internal/platform.Commit=$(git rev-parse --short HEAD)' \
    -X 'share-qr/internal/platform.BuildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)'" \
  -o ./bin/dockdrop ./cmd/server
```

The UI footer and startup logs will display the injected metadata.

## Development

Format, test, and build:

```bash
make fmt
make test
make build
```

Or run directly:

```bash
go run ./cmd/server
```

## Verification

Verified locally with:

```bash
go test ./...
go build ./cmd/server
```

Smoke-tested locally for:

- homepage rendering
- QR code rendering
- folder creation
- file upload
- share-link generation
- item deletion

## Future Improvements

- drag-and-drop folder upload where browser support allows it
- persistent share-link storage
- upload progress bars for very large transfers
- thumbnail previews for common image types
- optional branded download page for shared links
- native macOS menu bar launcher

## License / Publishing Notes

The repository is prepared to publish cleanly on GitHub:

- single focused binary
- no placeholder TODO code paths
- packaging files included
- documentation ready for public readers
- screenshots section prepared with file-name guidance
