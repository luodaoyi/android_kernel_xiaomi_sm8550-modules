#!/usr/bin/env bash
set -euo pipefail

export FUXI_FIXTURE="$PWD/ci/fuxi-ueventd"
android_source=$(mktemp -d)
trap 'rm -rf -- "$android_source"' EXIT
cd "$android_source"

fetch() {
  local path=$1 remote=$2 revision=$3
  git init -q "$path"
  git -C "$path" fetch -q --depth 1 "$remote" "$revision"
  git -C "$path" checkout -q --detach FETCH_HEAD
}

google=https://android.googlesource.com/platform
lineage=https://github.com/LineageOS
fetch build/soong "$lineage/android_build_soong.git" 9e72ec23b268f6f32465968f541fe71495307a10 &
pids=($!)
fetch build/make "$lineage/android_build.git" 90d006387398ae6899145e6531a304500cfa0f70 &
pids+=($!)
fetch build/blueprint "$google/build/blueprint" 7f2058de8155b05ea3c3f8317d33bfe732cacf8b &
pids+=($!)
fetch external/go-cmp "$google/external/go-cmp" 2f92873cfcd27cbe5efa168d8399038980aef6be &
pids+=($!)
fetch external/golang-protobuf "$google/external/golang-protobuf" fcb969a6e0df55f1460721e1b9c4f2c4d2b5a47f &
pids+=($!)
fetch external/pogreb "$google/external/pogreb" 46b62444a3e31bf834331a78234deedee386ad88 &
pids+=($!)
fetch external/starlark-go "$google/external/starlark-go" 4947cdc739c985f6d86941e22894f5cefe7c9e9a &
pids+=($!)
for pid in "${pids[@]}"; do
  wait "$pid"
done

cp "$FUXI_FIXTURE/odm_graph_test.go" build/soong/etc/
cd build/soong
go test ./etc -run '^TestFuxiOdmUeventdGraph$' -v
