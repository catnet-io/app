#!/usr/bin/env bash
# Tests verify-release-tag.sh in a throwaway repository.
set -euo pipefail

SCRIPT="$(cd "$(dirname "$0")" && pwd)/verify-release-tag.sh"
REPO="$(mktemp -d)"
trap 'rm -rf "$REPO"' EXIT
cd "$REPO"

git init -q -b main
git config user.name test
git config user.email test@example.com
git config commit.gpgsign false
git config tag.gpgsign false
printf '## [Unreleased]\n\n## [1.2.3] - 2026-01-01\n' > CHANGELOG.md
git add CHANGELOG.md
git commit -qm "chore: release"
export MAIN_REF=main

check() {
  local want="$1" tag="$2" got=pass
  git rev-parse -q --verify "refs/tags/$tag" >/dev/null || git tag "$tag"
  "$SCRIPT" "$tag" >/dev/null 2>&1 || got=fail
  if [ "$got" != "$want" ]; then
    echo "FAIL: $tag: expected $want, got $got"
    exit 1
  fi
  echo "PASS: $tag: $got"
}

check pass v1.2.3
check pass v2.0.0-rc.1
check fail v9.9.9
check fail v1.2
check fail v01.2.3
check fail v1.2.3-01
check fail 1.2.3
check fail v1.2.3+build

git checkout -q -b side
git commit -q --allow-empty -m "feat: not merged"
check fail v1.2.4-rc.1
