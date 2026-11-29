#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

RUN_RACE=1
if [[ "${1:-}" == "--no-race" ]]; then
  RUN_RACE=0
fi

TMP_BUILD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/splice-check.XXXXXX")"
cleanup() {
  rm -rf "$TMP_BUILD_DIR"
}
trap cleanup EXIT

echo "==> go vet ./..."
go vet ./...

if [[ "$RUN_RACE" -eq 1 ]]; then
  echo "==> go test -race -count=1 -cover ./..."
  go test -race -count=1 -cover ./...
else
  echo "==> go test -count=1 -cover ./..."
  go test -count=1 -cover ./...
fi

echo "==> Cross-build 5 release targets"
targets=(
  "linux amd64 splice-linux-amd64"
  "linux arm64 splice-linux-arm64"
  "darwin amd64 splice-darwin-amd64"
  "darwin arm64 splice-darwin-arm64"
  "windows amd64 splice-windows-amd64.exe"
)
for target in "${targets[@]}"; do
  read -r goos goarch bin <<<"$target"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -trimpath -ldflags="-s -w" -o "$TMP_BUILD_DIR/$bin" ./cmd/splice
done

echo "==> Privacy & artifact hygiene scan"
violations=0
while IFS= read -r -d '' rel; do
  if [[ "$rel" == "scripts/check.ps1" || "$rel" == "scripts/check.sh" ]]; then
    continue
  fi
  if [[ "$rel" =~ \.(exe|db|db-wal|db-shm)$ || "$rel" == "coverage.out" || "$rel" =~ (^|/)\.splice(/|$) ]]; then
    echo "ERROR: Forbidden artifact file in repo: $rel" >&2
    violations=$((violations + 1))
    continue
  fi
  [[ -f "$rel" ]] || continue
  if grep -nE '(sk-proj-|ghp_[A-Za-z0-9]{10,}|gho_[A-Za-z0-9]{10,}|AIzaSy[A-Za-z0-9_-]{10,})' "$rel" >&2; then
    echo "ERROR: Potential secret token in $rel" >&2
    violations=$((violations + 1))
  fi
  while IFS= read -r match; do
    user_part="$(echo "$match" | sed -E 's#.*([A-Za-z]:\\Users\\|/Users/)([^\\/[:space:]"'\''`]+).*#\2#' | tr '[:upper:]' '[:lower:]')"
    case "$user_part" in
      me|user|alice|bob|dev|example|runner|you) ;;
      *)
        echo "ERROR: Non-placeholder machine user path in $rel: $match" >&2
        violations=$((violations + 1))
        ;;
    esac
  done < <(grep -niE '([A-Za-z]:\\Users\\|/Users/)[^\\/[:space:]"'\''`]+' "$rel" || true)
done < <(git ls-files -z --cached --others --exclude-standard)

if [[ "$violations" -gt 0 ]]; then
  echo "Privacy/hygiene scan failed with $violations violation(s)" >&2
  exit 1
fi

echo "All splice check gates passed!"
