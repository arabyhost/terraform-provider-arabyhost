#!/usr/bin/env bash
# build.sh <version> <folder>: builds the files of a release. The same code and Go version always give the same files,
# so anyone can build them again and compare them with release/SHA256SUMS.
set -euo pipefail
version=$1
out=$(mkdir -p "$2" && cd "$2" && pwd)
name=terraform-provider-arabyhost
cd "$(dirname "$0")/.."
export CGO_ENABLED=0 TZ=UTC
work=$(mktemp -d)
for target in linux/amd64 linux/arm64 linux/386 linux/arm darwin/amd64 darwin/arm64 windows/amd64 windows/arm64 windows/386 freebsd/amd64 freebsd/arm64; do
  os=${target%/*} arch=${target#*/}
  file=${name}_v${version}
  [ "$os" = windows ] && file=$file.exe
  GOOS=$os GOARCH=$arch go build -trimpath -buildvcs=false -ldflags "-s -w -X main.version=${version}" -o "$work/$file" .
  touch -t 202612230000 "$work/$file"
  (cd "$work" && zip -q -X "$out/${name}_${version}_${os}_${arch}.zip" "$file" && rm "$file")
done
cp terraform-registry-manifest.json "$out/${name}_${version}_manifest.json"
cd "$out"
sha256sum ./*.zip ./*_manifest.json | sed 's#\./##' > "${name}_${version}_SHA256SUMS"
