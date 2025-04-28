#!/bin/bash

SCRIPTPATH="$( cd "$(dirname "$0")" >/dev/null 2>&1 || exit ; pwd -P )"
cd "$SCRIPTPATH" || exit

HCL_FILE=../database.hcl
MIGRATION_DIR=../migrations

function getLastMigrationFile() {
  find "$MIGRATION_DIR" -name '*.sql' | sort -n | tail -n 1
}

LAST_MIGRATION=$(getLastMigrationFile)

# 최신 migration 파일 삭제
rm -f "$LAST_MIGRATION"
rm -f "$MIGRATION_DIR/atlas.sum"

# migration 파일 생성
atlas migrate diff regen \
  --dir "file://$MIGRATION_DIR" \
  --to "file://$HCL_FILE" \
  --dev-url "docker://postgres/16/dev?search_path=public" \
  --format '{{ sql . "  " }}'

# 새로 생성된 migration 파일 이름을 원복
NEW_MIGRATION=$(getLastMigrationFile)
if [[ "$LAST_MIGRATION" != "" ]]; then
  mv "$NEW_MIGRATION" "$LAST_MIGRATION"
fi

# hash 재생성
atlas migrate hash --dir "file://$MIGRATION_DIR"
