# librarios

## Quick Start

### yes24 preview downloader

```shell
$ task build-yes24
$ task build-yes24-all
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
$ task build-librarios
$ task build-librarios-all
$ task build-librarios-docker

$ task db-restart
$ task run-compose
```

* SwaggerUI: http://localhost:8080/swagger/index.html

## Vulnerability Scan

```shell
$ task security-scan
```
