# Changelog

## 0.1.3 (2026-12-19)

- The curated golangci set is satisfied: 86 warnings down to 0. Static
  sentinel errors replace the dynamic `fmt.Errorf` messages, the policy and
  tracker constants got names, the policy defaults are exported
  (`DefaultFastPxPerSecond`, `DefaultHold`, `DefaultCalm`) and the CLI flags
  now share them, every test runs parallel, and the app tests use a fixed
  time zone instead of `time.Local`. The tracker's run loop is split into
  `serve`, `readLines`, `overlayOut` and `reportLoop` helpers.
- The tracker's error paths are covered by tests: the seat-close and
  output-flush notes, the serve loop's fix report, failing-output exit and
  held-back report (emit timer), the overlay-input failure and exit paths,
  and the `--seat` flag in a stub build. cmd coverage 27.3% to 65.3%.
- Rotated outputs: verified, no code needed. niri adds pointer deltas raw in
  logical space (source-verified against `src/input/mod.rs` and smithay;
  no transform in the motion path), which is exactly what the tracker
  integrates, and Quickshell reports the same transformed logical rectangles
  niri does (measured live at transform Normal and 90 on 2026-12-19). The
  planned transform mapping would have made the estimate wrong; FEATURES.md
  moves the row to FULLY_FUNCTIONAL with the evidence.
- The pointer acceleration profile stays unread by design. The tracker
  integrates unaccelerated deltas; the owner's niri runs `flat` at speed 0,
  where the accelerated delta niri applies is identical; niri's IPC exposes
  no input configuration (verified against niri-ipc's request and event
  enums), and mirroring a non-flat curve would mean porting libinput's
  acceleration filters per device. Documented in AGENTS.md and on the
  ROADMAP; the probe still corrects any residual drift.
- The plush style's fur outline is softened: the displacement scale dropped
  from 2.6-3.1 to 1.7-2.1, the noise frequency from 0.55/0.85 to 0.38/0.62,
  and the outline stroke opacity from 0.85 to 0.6. Verified by rendering
  frames on a light background at 2x.
- CI now also runs `go vet`, a weekly schedule, and govulncheck as a
  non-blocking report (the known stdlib finding GO-2026-7038 needs a Go
  newer than nixpkgs carries). `docs-gates run .` became a flake check
  (`docs-gates` input from Artmann-Technologies, nixpkgs follows ours), so
  doc rot fails the same gate the tests fail; the gate was proven red by
  planting unharvested reports and green again after cleanup.
- The v0.1.1 tag is missing from the remote: 0.1.1 exists only as the
  changelog entry and its commits. Left unbackfilled; see TODO_LIST.md.
- The documentation was audited against the code (docs-gates plus a read of
  every file): `FEATURES.md`, `ROADMAP.md` and `docs/DOMAIN_LANGUAGE.md` were
  added, the README gained an installation section and the `nix/` and `tools/`
  rows in its layout table, and resolved rows (the CI workflow that exists,
  the four-runs mystery the MemoryMax raise explained) left the TODO list.
- The NixOS module's default package carries the flake's version again
  (0.1.2 instead of 0.1.0).

## Unreleased

- Nothing yet.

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
