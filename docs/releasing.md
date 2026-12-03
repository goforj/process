# Releasing Process

Process uses root `v0.x` release tags. The root module includes `processtest`. The `docs` and `examples` modules are repository tooling and are not independently released. Keep the examples module's relative replacement so repository tests exercise the local library.

## Retraction metadata

An accidental `v1.0.0` was cached by the public Go proxy. The corrective `v1.0.1` tag retracts both versions through `go.mod`. Neither version should be selected by a normal `@latest` query after the proxy has loaded the correction. Only the supported `v0.x` version receives a GitHub release.

Keep both retraction directives in `go.mod` and keep the corrective tag published. Deleting a GitHub tag does not remove its cached Go version. Do not move published tags or reuse their version numbers.

Go reads retractions from the highest available release version before excluding retracted versions. While regular releases remain below v1, `v1.0.1` supplies that metadata. New `v0.x` releases can be published normally without another v1 tag.

If a future version needs retraction, a directive in a lower `v0.x` tag alone will not update the metadata Go reads. That case needs a new higher corrective version, including retractions for the correction versions themselves. The maintainer authorized `v1.0.1` specifically; do not treat this correction as permission to publish additional v1 tags.

This behavior is documented in the [Go modules reference](https://go.dev/ref/mod#go-mod-file-retract).

## Publish and verify

Release the exact commit that passed CI, Security, and supply-chain checks. Verify every module relevant to the change, generated documentation parity, executable examples, and the repository's full unit coverage requirement. Create the intended annotated root tag only after those checks pass.

Before publishing the GitHub release, verify the tagged artifact through the public Go proxy and normal checksum database. Use a fresh consumer outside the checkout with `GOWORK=off`, no local replacements, and a fresh module cache. Check both `@latest` and a versionless `go get github.com/goforj/process`; confirm the selected version and run a consumer test. A successful explicitly pinned download does not establish that `@latest` selects that version.

The proxy may cache an upstream lookup failure for up to 30 minutes. Inspect the response and retry after it expires. Do not publish another version or move an existing tag to bypass that delay.

Publish the supported root version as the latest GitHub release. The release badge workflow derives its display version from GitHub's latest release, so the corrective tag does not replace the supported version on badges.
