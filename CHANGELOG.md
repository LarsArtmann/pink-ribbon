# Changelog

## Unreleased

- The documentation was audited against the code (docs-gates plus a read of
  every file): `FEATURES.md`, `ROADMAP.md` and `docs/DOMAIN_LANGUAGE.md` were
  added, the README gained an installation section and the `nix/` and `tools/`
  rows in its layout table, and resolved rows (the CI workflow that exists,
  the four-runs mystery the MemoryMax raise explained) left the TODO list.
- The NixOS module's default package carries the flake's version again
  (0.1.2 instead of 0.1.0).

## 0.1.2 (2026-12-16)

- The user unit's `MemoryMax` is 512M instead of 256M: the overlay with its
  tracker child and Qt caches measured 255 to 268 MB, so 256M was a ceiling it
  already touched (2026-12-16, live). This also explains the four runs of
  2026-12-15 between 17:12 and 17:40 that logged state 1 but showed no bow:
  every run after the raise renders.

## 0.1.1 (2026-12-16)

- The tracker package installs its binary again: `subPackages` names
  `cmd/pink-ribbon-tracker` and the source is the repository root, so a build
  no longer produces an output without `bin/`.
- The Go module moved to the repository root (`cmd/`, `internal/`, `nix/`), the
  module path is `github.com/LarsArtmann/pink-ribbon`, and the cgo binding of
  libinput sits behind a `libinput` build tag: plain `go build`, `go vet`,
  BuildFlow and CI compile a pure-Go stub, the flake builds the real one and
  runs the tests under the race detector.
- `encoding/json/v2` (Go 1.27), a curated `.golangci.yml`, a CI workflow that
  runs the flake checks and the race tests, a `.buildflow.yml`, and an
  installation-free README that documents the niri screencast rule.

## 0.1.0 (2026-12-15)

First release.

- Quickshell overlay that draws a fluffy pink bow beside the pointer on every
  screen, on the overlay layer, click-through everywhere.
- `pink-ribbon-tracker`: a Go daemon that integrates unaccelerated libinput
  pointer deltas the way niri does and reports the estimated position as JSON
  lines.
- The hole probe: the overlay takes pointer focus only when its estimate is
  wrong, reads the true position and hands it back as a fix.
- The ribbon shows on fast pointer motion and during clock windows
  (default 19:00 to 21:00 and 01:00 to 03:00 local time).
- NixOS module `services.pink-ribbon-cursor` with a hardened user unit, and
  `nixosModules.default` that enables it on import.
- Two artwork styles drawn in Nix and rendered with librsvg: `satin`
  (default) and `plush`.
