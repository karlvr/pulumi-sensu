#!/bin/bash
#
# Prepares a release: generates the SDKs with the version, commits them, and tags the commit with v<version> and, for
# the Go SDK's module, sdk/v<version>. Pushing the tags starts the release workflow.
#
# Usage: scripts/release.sh <version>, such as scripts/release.sh 0.1.0

set -euo pipefail

version=${1:?Usage: scripts/release.sh <version>}
version=${version#v}
cd "$(dirname "$0")/.."

[ -z "$(git status --porcelain)" ] || { echo "Commit or stash your changes first" >&2; exit 1; }

make sdks VERSION="$version"
git add sdk
git commit -m "Release v$version"
git tag "v$version"
git tag "sdk/v$version"

echo
echo "To publish the release:"
echo "  git push origin HEAD v$version sdk/v$version"
