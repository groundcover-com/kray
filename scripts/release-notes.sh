#!/usr/bin/env bash
# Print the release notes of a version: its section of CHANGELOG.md, then a
# short footer. The release workflow publishes this text, and its gate fails
# when CHANGELOG.md has no section for the version.
#
#   release-notes.sh VERSION
set -euo pipefail

version=${1:?usage: release-notes.sh VERSION}
version=${version#v}
changelog="$(cd "$(dirname "$0")/.." && pwd)/CHANGELOG.md"

section=$(awk -v v="$version" '
  index($0, "## [" v "]") == 1 { f = 1; next }
  /^## \[/ || /^\[[^]]*\]: / { f = 0 }
  # Join the wrapped lines of a list item: GitHub shows each newline in a
  # release body as a line break.
  f && n > 0 && /^  [^ ]/ && line[n] != "" { sub(/^ +/, ""); line[n] = line[n] " " $0; next }
  f { line[++n] = $0 }
  END {
    s = 1; while (s <= n && line[s] ~ /^[[:space:]]*$/) s++
    e = n; while (e >= s && line[e] ~ /^[[:space:]]*$/) e--
    for (i = s; i <= e; i++) print line[i]
  }' "$changelog")

if [ -z "$section" ]; then
  echo "release-notes: CHANGELOG.md has no section for ${version}" >&2
  exit 1
fi

printf '%s\n' "$section"
cat <<'EOF'

---

Check a binary before you run it: [Verify a release](https://github.com/groundcover-com/kray/blob/main/SECURITY.md#verify-a-release).

kray is an open source project by [groundcover](https://www.groundcover.com/?utm_source=github&utm_medium=release&utm_campaign=kray&utm_content=footer).
EOF
