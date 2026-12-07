# Self-hosted build identity

Build the local image with Git-derived version information:

```sh
./scripts/build-selfhosted.sh
docker compose up -d --no-build --wait donetick
```

The build script supplies `VERSION` and `COMMIT` directly to the Dockerfile.
`/api/v1/resource` and `/health` then report the source version and full commit.
Image labels record the same identity. Existing `DONETICK_VERSION=selfhosted`
or stale `DONETICK_COMMIT` settings in `.env` do not override this metadata.

The version comes from `git describe --tags --match 'v[0-9]*' --always --dirty`:
an exact release tag when available, otherwise the nearest tag with its commit
distance and hash. Modified tracked files add `-dirty`; without reachable tags,
the version uses the commit hash. It describes this backend checkout, independent
of the frontend version or the latest upstream release.

Use `--no-build` when starting Compose after the script: `docker compose up
--build` uses Compose's own build arguments and can overwrite the image with
stale metadata. Set `DONETICK_IMAGE` to select another image name, and pass
additional Docker build options as script arguments.
