# Features

Honest inventory of what pink-ribbon ships, with the evidence that each claim
is true. Statuses answer one question: does working code exist, and if not,
why not?

**Created:** 2026-05-01 · docs-health audit (every file read, claims verified against code) · basis: repository state at `f2cc3eb` (fixes landed as later auto-commits)

## Status legend

| Status               | Meaning                                                              |
| -------------------- | -------------------------------------------------------------------- |
| FULLY_FUNCTIONAL     | Code present and working (tests pass or it was exercised live)       |
| PARTIALLY_FUNCTIONAL | Ships but has known gaps, edge cases, or untested paths              |
| BROKEN               | Code exists but fails                                                |
| DISABLED             | Code exists and is correct, but execution is externally switched off |
| PLANNED              | No code yet; genuinely next on the build path                        |

| Feature                                                                         | Status               | Evidence                                                                                                                                                                                                                                                                               |
| ------------------------------------------------------------------------------- | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Overlay draws the bow beside the pointer on every screen                        | FULLY_FUNCTIONAL     | `pink-ribbon-cursor/shell.qml:175-297`; live on niri 2026-12-15 (AGENTS.md design facts)                                                                                                                                                                                               |
| Tracker: dead-reckoned pointer position from libinput deltas                    | FULLY_FUNCTIONAL     | `internal/estimate/estimate.go:139`; `cmd/pink-ribbon-tracker/main.go:146-156`                                                                                                                                                                                                         |
| Hole probe: click-through everywhere, exact position on drift or warp           | FULLY_FUNCTIONAL     | `pink-ribbon-cursor/shell.qml:205-249`; `internal/wire/wire.go:8-18`; entered in 12-36 ms live                                                                                                                                                                                         |
| Ribbon shows during clock windows (midnight-crossing safe)                      | FULLY_FUNCTIONAL     | `internal/policy/policy.go:206-211`; `internal/policy/windows_test.go`                                                                                                                                                                                                                 |
| Fast-motion flutter with hold and calm decay                                    | FULLY_FUNCTIONAL     | `internal/policy/policy.go:164-202`; `internal/app/app_test.go:125-153`                                                                                                                                                                                                                |
| NixOS module `services.pink-ribbon-cursor`, hardened user unit                  | FULLY_FUNCTIONAL     | `module.nix:100-153`; `flake.nix:170-194` (module-unit check)                                                                                                                                                                                                                          |
| Two artwork styles, 12-frame animation, generated in Nix                        | FULLY_FUNCTIONAL     | `artwork/satin/svg.nix`, `artwork/plush/svg.nix`; `flake.nix:144-168` (12 frames of 320x272)                                                                                                                                                                                           |
| Run without NixOS (`nix run`, `nix profile install`)                            | FULLY_FUNCTIONAL     | `README.md` "Run it without NixOS"; `flake.nix:20-23` (x86_64-linux, aarch64-linux; both systems evaluate - packages.aarch64-linux.{tracker,cursor} resolve to 0.1.3, verified 2026-12-19 - but only x86_64 is built, by this host and CI ubuntu-latest)                               |
| CI: flake checks, race tests, vet and docs-gates on every push, weekly schedule | FULLY_FUNCTIONAL     | `.github/workflows/check.yml` (flake check -L, race tests, `go vet`, advisory govulncheck, Monday 06:00 UTC cron, and the `docs-gates` flake check since 2026-12-19); Dependabot weekly (`.github/dependabot.yml`)                                                                     |
| Click-through guarantee                                                         | PARTIALLY_FUNCTIONAL | a click can reach the overlay in the few-ms probe window; it is logged as a warning (`pink-ribbon-cursor/shell.qml:246-248`, README "Known limits")                                                                                                                                    |
| Multi-screen layouts                                                            | PARTIALLY_FUNCTIONAL | one panel per screen ships (`pink-ribbon-cursor/shell.qml:175-183`); DP-1 exercised live, rotated DP-1 verified 2026-12-19 (AGENTS.md design facts); a second physical monitor is unexercised (TODO_LIST.md)                                                                           |
| Pointer acceleration profiles other than `flat`                                 | PARTIALLY_FUNCTIONAL | the tracker integrates unaccelerated deltas (`internal/libinput/libinput.go:240-241`); the owner's niri runs `flat` at speed 0, where they coincide; other profiles still converge through probe fixes, and reading the profile was decided against (AGENTS.md "Deliberate non-fixes") |
| Rotated outputs                                                                 | FULLY_FUNCTIONAL     | layout rectangles measured identical to niri's `logical` at 0° and 90° (live 2026-12-19); niri adds raw deltas (source-verified), which is what the tracker integrates (AGENTS.md design facts)                                                                                        |
| Absolute pointer devices (tablets) as a position source                         | PLANNED              | an absolute event makes the position unknown until the next fix, by design (`internal/app/app.go:87-93`)                                                                                                                                                                               |

## Not tracked here

- The niri layer rule that hides the bow from screencasts is a user-side
  configuration recipe, documented in the README, not a feature of this code.
