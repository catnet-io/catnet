#!/usr/bin/env bash
# Downloads a published release for this computer and checks that it works.
# Usage: [ARCH=arm64] ./scripts/smoke-test-release.sh vX.Y.Z[-prerelease]
set -euo pipefail

fail() {
  echo "ERROR: $1" >&2
  exit 1
}

TAG="${1:?usage: $0 vX.Y.Z[-prerelease]}"
BASE_URL="${BASE_URL:-https://github.com/catnet-io/catnet/releases/download}/$TAG"

case "$(uname -s)" in
  Linux) OS=Linux EXT=tar.gz BIN=catnet ;;
  Darwin) OS=Darwin EXT=tar.gz BIN=catnet ;;
  MINGW* | MSYS*) OS=Windows EXT=zip BIN=catnet.exe ;;
  *) fail "unsupported system: $(uname -s)" ;;
esac
# Git Bash on Windows for ARM reports x86_64, so ARCH can replace the detected value.
case "${ARCH:-$(uname -m)}" in
  x86_64) ARCH=x86_64 ;;
  arm64 | aarch64) ARCH=arm64 ;;
  *) fail "unsupported processor: ${ARCH:-$(uname -m)}" ;;
esac
PYTHON="$(command -v python3 || command -v python)" || fail "Python is needed for this test"
PACKAGE="catnet_${OS}_${ARCH}.${EXT}"

WORK="$(mktemp -d)"
SERVER=""
cleanup() {
  # Windows does not delete a folder in use, so leave it and end the server first.
  cd /
  if [ -n "$SERVER" ]; then
    kill "$SERVER" 2>/dev/null || true
    wait "$SERVER" 2>/dev/null || true
  fi
  rm -rf "$WORK" || echo "WARNING: could not delete $WORK" >&2
}
trap cleanup EXIT
cd "$WORK"

echo "== $PACKAGE from $TAG"
curl -sSfLO --retry 3 "$BASE_URL/$PACKAGE"
curl -sSfLO --retry 3 "$BASE_URL/checksums.txt"
grep -F "  $PACKAGE" checksums.txt >expected.txt || fail "checksums.txt does not list $PACKAGE"
if command -v sha256sum >/dev/null; then sha256sum -c expected.txt; else shasum -a 256 -c expected.txt; fi

# Git Bash on Windows has no unzip.
if [ "$EXT" = zip ]; then "$PYTHON" -m zipfile -e "$PACKAGE" .; else tar xzf "$PACKAGE"; fi

VERSION="$("./$BIN" version)"
echo "$VERSION"
[[ "$VERSION" == "catnet/${TAG#v} "* ]] || fail "the program does not report version ${TAG#v}"

# A small server on this computer gives the scan one port that is certainly open.
"$PYTHON" -c '
import socket, time
s = socket.create_server(("127.0.0.1", 0), backlog=16)
open("port.tmp", "w").write(str(s.getsockname()[1]))
import os; os.replace("port.tmp", "port.txt")
time.sleep(120)
' &
SERVER=$!
for _ in $(seq 50); do [ -f port.txt ] && break; sleep 0.2; done
[ -f port.txt ] || fail "the test server did not start"
PORT="$(cat port.txt)"

"./$BIN" scan 127.0.0.1 --ports "$PORT" --quiet --format json --output result.json
"$PYTHON" -c '
import json, sys
port = int(sys.argv[1])
report = json.load(open("result.json", encoding="utf-8"))
device = report["devices"][0]
assert report["alive"] == 1 and device["openPorts"] == [port], report
' "$PORT" || fail "the scan did not find the open port $PORT"

if "./$BIN" scan 127.0.0.1 --ports 99999 2>error.txt; then fail "an invalid port was accepted"; fi
grep -q "Invalid port 99999" error.txt || fail "an invalid port has no clear message"

echo "✓ $PACKAGE works"
