#!/usr/bin/env bash
# Local signed-template exercise. Supply only the reviewed sample checkout.
set -eu
umask 077
root=$(cd "$(dirname "$0")/../.." && pwd)
sample=$(cd "${1:?path to the reviewed plugin-template checkout}" && pwd)
test "$(go env GOOS)_$(go env GOARCH)" = linux_amd64
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/sample"
git -C "$sample" archive HEAD | tar -xf - -C "$tmp/sample"
cd "$tmp/sample"
go test ./...
python3 keygen.py "$tmp/author.seed"
for version in 1.0.0 1.0.1 1.1.0-beta.1; do
  sed -i -E "s/Version: \"[0-9a-z.-]+\"/Version: \"$version\"/" plugin-demo/pluginv1/sms_example_sms/main.go
  sed -i -E "s/\"version\":\"[0-9a-z.-]+\"/\"version\":\"$version\"/" plugins/sms/example_sms/manifest.json
  TARGET=linux_amd64 GITHUB_REF_NAME="example_sms-v$version" python3 script/market/matrix.py
  PLUGIN_SIGNING_KEY="$(cat "$tmp/author.seed")" python3 script/market/package.py "v$version" --sign --binaries build --target linux_amd64
done
cd "$root/backend"
MARKET_TEMPLATE="$tmp/sample" go test -count=1 -run '^TestTemplateUpgrade$' ./internal/app/market
