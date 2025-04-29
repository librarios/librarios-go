# librarios

## Quick Start

```shell
$ task install-tools
```

### yes24 preview downloader

```shell
$ task run-yes24
```

### importer

```shell
# Scan book information files from '/mnt/ebooks/scan' and export to 'books.ndjson'
$ task run-importer -- scan /Volumes/ebooks/scan -o books.ndjson

# Use LOG_LEVEL to change logLevel
$ LOG_LEVEL=debug task run-importer -- scan /Volumes/ebooks/scan -o books.ndjson
```

### librarios server

```shell
$ task db-restart
$ task db-migrate
$ task run-compose
```

#### Swagger UI

```shell
# Generate swagger API json
$ task swag
```

Open SwaggerUI: http://localhost:8080/swagger/index.html

## Release

```shell
$ task install-goreleaser
$ task install
$ task release-snapshot-all

# set release tag
$ GORELEASER_CURRENT_TAG="1.2.3" goreleaser release --skip validate --skip publish --clean
```

## Vulnerability Scan

```shell
$ task trivy
```

