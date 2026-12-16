# Changelog

## 0.1.0 (2026-12-15)

First release.

## Unreleased

- The Go module moved to the repository root (`cmd/`, `internal/`, `nix/`), the
  module path is `github.com/LarsArtmann/pink-ribbon`, and the cgo binding of
  libinput sits behind a `libinput` build tag: plain `go build`, `go vet`,
  BuildFlow and CI compile a pure-Go stub, the flake builds the real one and
  runs the tests under the race detector.
- `encoding/json/v2` (Go 1.27), a curated `.golangci.yml`, a CI workflow that
  runs the flake checks and the race tests, a `.buildflow.yml`, and an
  installation-free README that documents the niri screencast rule.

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
