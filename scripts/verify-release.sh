#!/usr/bin/env bash
# Verify a kray release before you run it. Three checks, the same ones that
# the release workflow runs before it publishes a release:
#
#   1. The release workflow on main signed SHA256SUMS (cosign keyless bundle).
#   2. Each file matches its line in SHA256SUMS.
#   3. The release workflow built each file from this repository
#      (the build provenance attestation).
#
# For a person:
#   verify-release.sh [VERSION|latest] [PLATFORM]
#   Downloads the binary of VERSION (default: the latest release) for
#   PLATFORM (default: this machine, for example darwin_arm64) into the
#   current directory, with SHA256SUMS and both bundles, and checks it.
#
# For the release workflow:
#   verify-release.sh --dir DIR
#   Checks every file that DIR/SHA256SUMS lists. Downloads nothing.
#
# Needs gh and cosign v3 or later.
set -euo pipefail

repo=groundcover-com/kray
workflow=.github/workflows/release.yml
identity="https://github.com/${repo}/${workflow}@refs/heads/main"
issuer=https://token.actions.githubusercontent.com

die() {
  echo "verify-release: $*" >&2
  exit 1
}

for tool in gh cosign; do
  command -v "$tool" >/dev/null || die "$tool is not installed"
done

sha256() {
  if command -v sha256sum >/dev/null; then
    sha256sum "$1" | awk '{print $1}'
  else
    shasum -a 256 "$1" | awk '{print $1}'
  fi
}

if [ "${1:-}" = --dir ]; then
  [ $# -eq 2 ] || die "usage: $0 --dir DIR"
  cd "$2"
  files=()
  while read -r _ name; do files+=("${name#\*}"); done < SHA256SUMS
  [ ${#files[@]} -gt 0 ] || die "SHA256SUMS lists no files"
else
  [ $# -le 2 ] || die "usage: $0 [VERSION|latest] [PLATFORM]"
  version=${1:-latest}
  if [ "$version" = latest ]; then
    version=$(gh release view --repo "$repo" --json tagName --jq .tagName)
  fi
  version=${version#v}
  platform=${2:-}
  if [ -z "$platform" ]; then
    os=$(uname -s | tr '[:upper:]' '[:lower:]')
    arch=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
    platform=${os}_${arch}
  fi
  files=("kray_${version}_${platform}")
  echo "Downloading ${files[0]} of v${version}"
  gh release download "v${version}" --repo "$repo" --clobber \
    --pattern "${files[0]}" --pattern SHA256SUMS \
    --pattern SHA256SUMS.sigstore.json --pattern provenance.sigstore.json
fi

echo "1. The release workflow on main signed SHA256SUMS"
cosign verify-blob \
  --bundle SHA256SUMS.sigstore.json \
  --certificate-identity "$identity" \
  --certificate-oidc-issuer "$issuer" \
  SHA256SUMS

echo "2. Each file matches SHA256SUMS"
for f in "${files[@]}"; do
  want=$(awk -v f="$f" '$2 == f || $2 == "*" f {print $1}' SHA256SUMS)
  if [ "$(printf '%s\n' "$want" | wc -l)" -ne 1 ] || [ ${#want} -ne 64 ]; then
    die "$f must have exactly one line in SHA256SUMS"
  fi
  [ "$(sha256 "$f")" = "$want" ] || die "$f does not match SHA256SUMS"
  echo "   $f: OK"
done

echo "3. The release workflow built each file from ${repo}"
for f in "${files[@]}"; do
  gh attestation verify "$f" --repo "$repo" \
    --bundle provenance.sigstore.json \
    --signer-workflow "${repo}/${workflow}" \
    --source-ref refs/heads/main >/dev/null ||
    die "$f has no valid build provenance"
  echo "   $f: OK"
done

echo "Verified: ${files[*]}"
