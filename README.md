# librarios

## 1. Quick Start

```bash
task install-tools
```

### 1.1 yes24 preview downloader

```bash
# Run yes24 preview downloader
task run-yes24

# Build binaries
task build-yes24-all
```

### 1.2 importer

```bash
# Scan book information files from '/mnt/ebooks/scan' and export to 'books.ndjson'
task run-importer -- scan /Volumes/ebooks/scan -o books.ndjson

# Use LOG_LEVEL to change logLevel
LOG_LEVEL=debug task run-importer -- scan /Volumes/ebooks/scan -o books.ndjson
```

### 1.3 librarios server

#### docker-compose

```bash
task db-restart
task db-migrate
task run-compose
```

#### k3s cluster

To use internal DB:

```bash
task k3s-up-internal
task k3s-down-internal
```

To use external DB:

1. Create `.env.external` file.
2. Set environment variables for your external DB:
   ```dotenv
   EXTERNAL_DB_IP=127.0.0.1
   EXTERNAL_DB_PORT=5432
   # echo -n '<password>' | base64
   EXTERNAL_DB_PASSWORD=cGFzc3cwcmQ=
   ```
3. Launch tilt project:
   ```bash
   task k3s-up-external
   task k3s-down-external
   ```

#### 1.4 Swagger UI

```bash
# Generate swagger API json
task swag
```

Open SwaggerUI: http://localhost:8080/swagger/index.html

## 2. Release

```bash
task install-goreleaser
task install
task release-snapshot-all

# set release tag
GORELEASER_CURRENT_TAG="1.2.3" goreleaser release --skip validate --skip publish --clean
```

## 3. Vulnerability Scan

```bash
task trivy
```

