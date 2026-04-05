# share-qr

`share-qr` is a single-binary Go server for local network file sharing. It serves a directory over HTTP with a mobile-friendly UI, streaming uploads, QR-based phone access, optional basic auth, and expiring share links.

## Features

- Browse files and folders from a web UI
- Download files directly
- Upload large files with streaming multipart handling
- Create folders
- Delete files and folders
- Show file sizes and modification times
- Generate expiring share links
- Download folders as ZIP archives
- Print local access URLs and show a QR code in the UI
- Optional basic auth
- Optional local-network-only access filter
- Graceful shutdown and structured request logging

## Project Structure

```text
cmd/server/main.go
internal/config/
internal/domain/
internal/usecase/
internal/delivery/http/
internal/infrastructure/
internal/platform/
web/templates/
web/static/
```

## Clean Architecture

- `internal/domain`
  Contains core entities, validation rules, and domain errors. It has no knowledge of HTTP, the filesystem, or external libraries.

- `internal/usecase`
  Contains the application service and the ports used by the outer layers. Business rules for browsing, uploading, deleting, folder creation, share-link generation, and ZIP/download flows live here.

- `internal/delivery/http`
  Contains thin HTTP handlers and template rendering. Handlers translate requests into use case calls and map errors into HTTP responses.

- `internal/infrastructure`
  Contains concrete adapters for the filesystem, in-memory share storage, token generation, QR generation, authentication, and HTTP middleware/server wiring.

- `internal/platform`
  Contains runtime/platform helpers such as listen address and local IP discovery.

Dependency flow points inward: `main -> delivery/usecase/infrastructure`, `delivery -> usecase/domain`, `infrastructure -> usecase/domain`, and `domain` depends only on the standard library.

## Build

```bash
go build -o ./bin/share-qr ./cmd/server
```

## Run

Serve the current directory:

```bash
./bin/share-qr
```

Serve another directory on a custom port:

```bash
./bin/share-qr -root ~/Downloads -port 9090
```

Serve with basic auth:

```bash
./bin/share-qr -username share -password 'secret-password'
```

Open access beyond local/private clients:

```bash
./bin/share-qr -local-only=false
```

## Flags

- `-root`
  Directory to share. Default: current working directory.
- `-host`
  Interface to bind. Default: `0.0.0.0`.
- `-port`
  HTTP port. Default: `8080`.
- `-username`
  Basic auth username. Used when `-password` is set.
- `-password`
  Basic auth password. Empty disables auth.
- `-local-only`
  Allow only loopback/private network clients. Default: `true`.
- `-share-ttl`
  Expiration for generated share links. Default: `24h`.

## Environment Variables

Flags can also be provided through environment variables:

- `SHARE_QR_ROOT`
- `SHARE_QR_HOST`
- `SHARE_QR_PORT`
- `SHARE_QR_USERNAME`
- `SHARE_QR_PASSWORD`
- `SHARE_QR_LOCAL_ONLY`
- `SHARE_QR_SHARE_TTL`

## Example Usage

1. Start the server:

```bash
./bin/share-qr -root ~/Desktop/share -port 8080
```

2. Open the printed LAN URL on another device, for example:

```text
http://192.168.1.20:8080
```

3. Scan the QR code from the home page on your phone.

4. Upload files by drag-and-drop or create folders from the browser.

5. Use the `Share` button on a file or folder to create an expiring link.

## Notes

- Share links are stored in memory and are cleared when the process stops.
- Symlinks are intentionally not exposed in directory listings.
- Folder shares are delivered as ZIP downloads.

## Verification

```bash
go test ./...
go build ./cmd/server
```
