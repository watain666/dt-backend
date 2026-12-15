# Self-hosted build identity

Build the local image with the fork version recorded in `VERSION`:

```sh
./scripts/build-selfhosted.sh
docker compose up -d --no-build --wait donetiaui
```

The build script reads the release version from `VERSION` and obtains `COMMIT`
from Git, then supplies both directly to the Dockerfile.
`/api/v1/resource` and `/health` then report the source version and full commit.
Image labels record the same identity. Existing `DONETICK_VERSION=selfhosted`
or stale `DONETICK_COMMIT` settings in `.env` do not override this metadata.

The version uses `X.Y.Z+upstream.X.Y.Z[-prerelease]`, independently of the frontend.
For example, `1.0.0+upstream.0.1.80-beta.5` identifies custom backend version
`1.0.0` with upstream baseline `v0.1.80-beta.5`. `UPSTREAM_COMMIT` pins the exact official source commit. The script checks that
this commit is an ancestor of the source being built, even if upstream has not
created a version tag.
Commit distance, hashes and `-dirty` are not part of the displayed release version.
The full commit remains in `api_commit` and the image revision label. Uncommitted
changes are recorded separately by the `co.tiaui.donetiaui.source.dirty` image label.

See [VERSIONING.md](../VERSIONING.md) for version increments and the recorded
upstream baseline.

Use `--no-build` when starting Compose after the script: `docker compose up
--build` uses Compose's own build arguments and can overwrite the image with
stale metadata. Set `DONETIAUI_IMAGE` (or `DONETICK_IMAGE`) to select another image name, and pass
additional Docker build options as script arguments.
