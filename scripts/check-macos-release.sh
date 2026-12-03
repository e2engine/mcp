#!/usr/bin/env bash
set -euo pipefail

workdir="$(mktemp -d)"
trap 'rm -rf "$workdir"' EXIT

for target in osx-arm64:arm64 osx-x64:x86_64; do
  platform="${target%%:*}"
  archive_arch="${target##*:}"
  bundle="release/mcpb/e2engine-mcp-${platform}.mcpb"
  archive="dist/e2engine-mcp_Darwin_${archive_arch}.tar.gz"
  target_dir="$workdir/$platform"
  mkdir -p "$target_dir/bundle" "$target_dir/archive"

  unzip -q "$bundle" -d "$target_dir/bundle"
  tar -xzf "$archive" -C "$target_dir/archive"
  bundle_binary="$target_dir/bundle/server/e2engine-mcp"
  archive_binary="$(find "$target_dir/archive" -type f -name e2engine-mcp -print -quit)"
  test -n "$archive_binary"
  cmp "$bundle_binary" "$archive_binary"

  codesign --verify --strict --verbose=2 "$bundle_binary"
  codesign -dv --verbose=2 "$bundle_binary" 2>&1 | grep -q '^Authority=Developer ID Application:'
  echo "Verified Developer ID signature in $platform bundle and archive"
done
