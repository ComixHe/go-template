# Go Application Template

Personal template for Go services and CLIs.

- `cmd/` for binaries, `internal/` for private packages
- No runtime dependencies
- Releases follow [SemVer 2.0.0](https://semver.org/spec/v2.0.0.html)
- Task-based local workflow
- CI: REUSE, lint with SARIF, Dependency Review, race tests, govulncheck,
  Codecov and cross-builds
- Release on `v*` tags: draft release with archives, SPDX SBOMs, checksums,
  cosign signature and provenance attestation
- REUSE metadata: Apache-2.0 code, CC-BY-4.0 docs

## Structure

- `cmd/<app>/` — one `main` package per binary
- `internal/` — private packages, including `metadata` for linker-injected app
  name, version and commit
- `.github/workflows/` — CI, CodeQL, scheduled govulncheck and release
  `ci.yaml` is reusable from `release.yaml`
- `.goreleaser.yaml` — build matrix, archives, SBOMs, signing and attestation
- `.golangci.yaml`, `.editorconfig`, `.gitattributes` — lint and format baseline
- `Taskfile.yaml` — local entry points for the workflow below
- `REUSE.toml` and `LICENSES/` — licensing metadata for every file

## Workflow

The Taskfile covers:

- module tidying and checksum verification
- formatting and linting, with an optional fix mode
- workflow linting
- unit tests, race tests with coverage, and optional ASan/MSan for cgo projects
- vulnerability scanning through the tools pinned in `go.mod`
- building one or all applications, installing binaries and cleaning artifacts
- a pre-push gate that runs module checks, lint, actionlint, race tests and the
  vulnerability scan

Builds always invoke the Go compiler, so flag changes, Git metadata and embedded
assets are respected while the build cache avoids recompilation. A debug build is
available when debugging is needed.

## Version policy

`go.mod` is the single source of truth for Go, CI and release both use
`go-version-file: go.mod`.

Tools that shape release artifacts are pinned in `.github/tool-versions.env`:

- `GORELEASER_VERSION`
- `SYFT_VERSION`

Everything else follows upstream: Task `3.x`, latest golangci-lint, the official
reuse action (6.x), and the `cosign-installer` default.

Actions are SHA-pinned. Dependabot updates `go.mod`, the Go `tool` dependencies
and Actions, but not `tool-versions.env`.

## New project

Copy the template, apply the changes below, then use the Taskfile for day-to-day
work.

- **Module path** — `go.mod` and import paths. `Taskfile.yaml` and
  `.goreleaser.yaml` derive it automatically.
- **App name** — `cmd/demo` and `builds.main` in `.goreleaser.yaml` (a plain
  path, not a template).
- **License** — `REUSE.toml` and `LICENSES/`.
- **Metadata** — the `internal/metadata` variables, plus `METADATA_PKG` /
  `LDFLAGS` in `Taskfile.yaml` and `ldflags` in `.goreleaser.yaml`.
- **Repository settings** — release immutability and the tag ruleset (see
  [Release](#release)), Codecov can use a `CODECOV_TOKEN` secret.

## Release

A SemVer tag triggers the release workflow. The workflow validates that the ref
is the release tag, reuses the CI workflow, then builds the verified commit with
the tested Go toolchain and creates a draft release.

Tags use `vMAJOR.MINOR.PATCH`, optionally with a `-prerelease` suffix. For v2
and later, the module path needs the major suffix (`/v2`). Signed tags are
recommended.

Each release contains:

- `*_linux_{amd64,arm64,riscv64}.tar.gz` and a source tarball
- one SPDX SBOM per artifact (syft)
- `checksums.txt` (sha256) and `checksums.txt.sigstore.json` (cosign keyless)
- provenance attested over `checksums.txt`, covering every artifact

Review the draft and publish it manually. Publishing locks the tag and assets.
Artifacts can be verified with GitHub attestations, the cosign bundle and the
checksum file. A local dry run is possible with GoReleaser's snapshot mode,
which skips signing and SBOM generation because they need CI identity or
external tools.

### Repository settings

Set once per repository:

- **Settings → General → Releases → Enable release immutability**
- A `v*` tag ruleset with *Restrict updates* and *Restrict deletions*

To regenerate a draft, delete the draft (not the tag) and re-run the workflow,
a published tag name can never be reused.

## Continuous integration

CI runs on `main` pushes and pull requests:

- REUSE license compliance
- module tidy/checksum verification and actionlint
- golangci-lint with SARIF upload to code scanning
- Dependency Review on pull requests
- unit and race tests, govulncheck, and Codecov coverage
- GoReleaser configuration check and cross-platform snapshot build

CodeQL has its own workflow and runs on `main` pushes and weekly. A separate
scheduled workflow runs `govulncheck` weekly, so CVEs disclosed without a code
change are still reported. Both schedules use Friday 23:00 UTC+8 (15:00 UTC).
Dependency Review is a pull-request diff gate, it cannot be replaced by a
schedule.

Code scanning, CodeQL and Dependency Review need a public repository, or GitHub
Advanced Security on a private one. Codecov uploads without a token for public
repositories, `CODECOV_TOKEN` is optional for protected branches. Go Report Card
is external and needs no workflow. Coverage is still written locally as
`coverage.txt`.

The release workflow reuses this workflow for tag releases, skipping the
snapshot build and the checks that only make sense on `main` or pull requests.

## License

Code is Apache-2.0, documentation is CC-BY-4.0. See [LICENSES](LICENSES/).
