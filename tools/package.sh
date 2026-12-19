#!/usr/bin/env bash
set -euo pipefail
version=${1:?supply a version tag}
[[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 2
mkdir release
for platform in linux-amd64 linux-arm64 darwin-arm64 darwin-amd64 windows-amd64; do
  name="FriGate-$version-$platform"
  os=${platform%-*}
  binary=frigate
  if [[ "$os" == windows ]]; then binary=frigate.exe; fi
  mkdir "$name"
  CGO_ENABLED=0 GOOS="$os" GOARCH="${platform#*-}" go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$name/$binary" .
  cp -r LICENSE SECURITY.md README.md QUICKSTART.md CHANGELOG.md deploy tools "$name/"
  if [[ "$os" == darwin ]]; then cp "启动 FriGate.command" "$name/"; fi
  if [[ "$os" == windows ]]; then
    zip -qr "release/$name.zip" "$name"
  else
    tar -czf "release/$name.tar.gz" "$name"
  fi
done
(cd release && sha256sum *.tar.gz *.zip > SHA256SUMS)
