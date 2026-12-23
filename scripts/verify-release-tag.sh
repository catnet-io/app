#!/usr/bin/env bash
# Refuses a release tag that is not SemVer, is not on main, or has no changelog entry.
# Usage: ./scripts/verify-release-tag.sh vX.Y.Z[-prerelease]
set -euo pipefail

fail() {
  echo "ERROR: $1" >&2
  exit 1
}

TAG="${1:?usage: $0 vX.Y.Z[-prerelease]}"
MAIN_REF="${MAIN_REF:-origin/main}"

# SemVer 2.0.0 with the "v" prefix. Build metadata is left out: Go modules reject it.
NUM='(0|[1-9][0-9]*)'
PRE='(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)'
SEMVER="^v${NUM}\.${NUM}\.${NUM}(-${PRE}(\.${PRE})*)?$"
[[ "$TAG" =~ $SEMVER ]] || fail "'$TAG' is not a SemVer tag such as v1.2.3 or v1.2.3-rc.1"

git merge-base --is-ancestor "${TAG}^{commit}" "$MAIN_REF" || fail "'$TAG' is not on $MAIN_REF"

# Pre-releases keep their notes under [Unreleased] until the final version.
if [[ "$TAG" != *-* ]]; then
  grep -qF "## [${TAG#v}]" CHANGELOG.md || fail "CHANGELOG.md has no '## [${TAG#v}]' section"
fi

echo "✓ $TAG is valid"
