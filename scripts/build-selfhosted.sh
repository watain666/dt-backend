#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
commit=$(git -C "$repo_dir" rev-parse HEAD)
version=$(git -C "$repo_dir" describe --tags --match 'v[0-9]*' --always --dirty)
image=${DONETICK_IMAGE:-donetick-selfhosted:local}

# Derive these from the source on every build. Old DONETICK_VERSION/COMMIT
# values in the environment or Compose's .env must not identify a new binary.
printf 'Building %s from %s (%s)\n' "$image" "$version" "$commit"
exec docker build "$@" \
  --build-arg "VERSION=$version" \
  --build-arg "COMMIT=$commit" \
  --label "org.opencontainers.image.version=$version" \
  --label "org.opencontainers.image.revision=$commit" \
  --tag "$image" "$repo_dir"
