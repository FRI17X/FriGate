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
  cp -r LICENSE SECURITY.md README*.md QUICKSTART*.md CHANGELOG.md deploy "$name/"
  mkdir "$name/tools"
  cp tools/migrate_v07.py "$name/tools/"
  if [[ "$os" == darwin ]]; then cp "启动 FriGate.command" "$name/"; fi
  if [[ "$os" == windows ]]; then
    zip -qr "release/$name.zip" "$name"
  else
    tar -czf "release/$name.tar.gz" "$name"
  fi
done
image="fri17x/frigate:${version#v}"
docker build --file tools/Dockerfile.release --tag "$image" "FriGate-$version-linux-amd64"
cid=$(docker run -d -p 127.0.0.1:17817:17817 "$image")
trap 'docker rm -f "$cid" >/dev/null' EXIT
curl -fsS --retry 6 --retry-connrefused http://127.0.0.1:17817/admin | grep -q 'FriGate'
docker save "$image" | gzip -1 > "release/FriGate-$version-docker-amd64.tar.gz"
(cd release && sha256sum *.tar.gz *.zip > SHA256SUMS)
