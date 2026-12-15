#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
commit=$(git -C "$repo_dir" rev-parse HEAD)
version=$(cat "$repo_dir/VERSION")
core='(0|[1-9][0-9]*)'
case "$version" in
  ''|*[!0-9A-Za-z.+-]*)
    printf '%s\n' 'Invalid VERSION: expected X.Y.Z+upstream.X.Y.Z[-prerelease]' >&2
    exit 1
    ;;
esac
if ! printf '%s\n' "$version" | LC_ALL=C grep -Eq "^$core\\.$core\\.$core\\+upstream\\.$core\\.$core\\.$core(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?$"; then
  printf '%s\n' 'Invalid VERSION: expected X.Y.Z+upstream.X.Y.Z[-prerelease]' >&2
  exit 1
fi
upstream_commit=$(cat "$repo_dir/UPSTREAM_COMMIT")
case "$upstream_commit" in
  ''|*[!0-9a-f]*)
    printf '%s\n' 'Invalid UPSTREAM_COMMIT: expected a full commit SHA.' >&2
    exit 1
    ;;
esac
if [ "${#upstream_commit}" -ne 40 ] || ! git -C "$repo_dir" merge-base --is-ancestor "$upstream_commit" HEAD; then
  printf '%s\n' 'The pinned upstream commit must exist and be integrated before building.' >&2
  exit 1
fi
source_dirty=false
if [ -n "$(git -C "$repo_dir" status --porcelain --untracked-files=normal)" ]; then
  source_dirty=true
fi
image=${DONETIAUI_IMAGE:-${DONETICK_IMAGE:-donetiaui-selfhosted:local}}

# VERSION owns the release identity; Git separately records the source build.
# Ignore old DONETICK_VERSION/COMMIT settings in the environment or Compose .env.
printf 'Building %s from %s (%s)\n' "$image" "$version" "$commit"
exec docker build "$@" \
  --build-arg "VERSION=$version" \
  --build-arg "COMMIT=$commit" \
  --label "org.opencontainers.image.version=$version" \
  --label "org.opencontainers.image.revision=$commit" \
  --label "co.tiaui.donetiaui.source.dirty=$source_dirty" \
  --tag "$image" "$repo_dir"
