# TODO List

> Short-term, actionable, bounded work items, each with the evidence that it is open.
> For long-term vision and unrefined ideas, use ROADMAP.md.

## Open

| Task                                                                                                  | Status | Effort | Evidence                                                                                                                                                                                                                                                                                                |
| ----------------------------------------------------------------------------------------------------- | ------ | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Push master and tag v0.1.3; decide the v0.1.1 tag policy (backfill vs gap)                            | TODO   | 15min  | owner-gated: the tree is release-ready (version 0.1.3 in `flake.nix` + `module.nix`, `CHANGELOG.md` has the 0.1.3 section, `nix flake check -L` green); only v0.1.0 and v0.1.2 are tagged, and master is a broken mid-session state (the GitHub flake build fails at `main_test.go:145`, fixed locally) |
| Test on a second physical monitor                                                                     | TODO   | 30min  | hardware-gated (plan Q3 default applied): only DP-1 exists; the rotated half was verified live on 2026-12-19 (AGENTS.md design facts)                                                                                                                                                                   |
| Watch the CI run on the next push (vet, govulncheck, docs-gates, weekly cron)                         | TODO   | 10min  | the new steps in `.github/workflows/check.yml` were exercised locally (flake check green, vet clean, docs-gates green) but no push has run them yet                                                                                                                                                     |
| Decide docs-gates enforce flags (`.docs-gates.json`) vs the documented warn mode                      | TODO   | 15min  | decision-gated (report docs/status/2026-12-19_21-42_todo-list-execution-and-verification.md item 3): the gate ran warn-only (`agents_enforce=false`) on 2026-12-19, so rot passes green today                                                                                                           |
| Re-measure the hole-probe `entered` (12-36 ms) and `exited` (~21 ms) latencies and re-stamp AGENTS.md | TODO   | 20min  | owner-gated (report 21-42_todo-list-execution-and-verification.md item 4): needs the overlay running on the desktop; the 2026-12-15 numbers are measured once (AGENTS.md design facts)                                                                                                                  |
| Re-run the GitHub-URL install proof now that master is healed (log the evidence) | TODO | 10min | owner-gated (report 21-42_todo-list-execution-and-verification.md item 8): needs the pushed master; the local install passed end-to-end (0.1.3, installed and removed) |
| T7 single-source the version (specialArgs): delete the bump-both trap and update the trap note | TODO | 1h | (report 21-42_todo-list-execution-and-verification.md item 10): the version lives in two files and diverged once (0.1.0 vs 0.1.2, spotted 2026-12-16) |
| T13 re-derive the Quickshell store path trap text with the current path and date | TODO | 10min | (report 21-42_todo-list-execution-and-verification.md item 11): the trap names a Quickshell path pinned to the store of 2026-12-15 |
| T18 scripted click-through probe: bring a virtual-pointer tool (wlrctl/ydotool) into the devShell or SystemNix | TODO | 45min | (report 21-42_todo-list-execution-and-verification.md item 16): the probe behaviors are tested by hand; a virtual pointer would script them |
| T20 animated flutter demo (GIF/MP4) beside `preview.png` | TODO | 1h | (report 21-42_todo-list-execution-and-verification.md item 18): the flutter animation deserves a moving demo beside the static preview.png |
| T24 module-unit test: assert Restart, RestartSec, NoNewPrivileges and the remaining hardening flags | TODO | 30min | (report 21-42_todo-list-execution-and-verification.md item 20): module.nix hardening is unasserted; a unit-style nix test would pin the flags |
| T24 write the four-runs case-study paragraph in AGENTS.md | TODO | 30min | (report 21-42_todo-list-execution-and-verification.md item 21): capture the four hand-run passes of the session as a case study |
| Write a CONTRIBUTING note on branch protection and required status gates | TODO | 15min | (report 21-42_todo-list-execution-and-verification.md item 24): GitHub branch protection refuses a merge until every workflow gate passes |
| Graduate the Quickshell screens probe QML into `tools/` the same way | TODO | 30min | (report 21-42_todo-list-execution-and-verification.md item 26): the mask probe QML already lives in tools/; the screens probe follows |
| CI: add nix store caching to cut the ~2 minute runtime | TODO | 30min | (report 21-42_todo-list-execution-and-verification.md item 33): every run re-downloads the closure |
| CI: split the nix gate and the go-job for faster signal | TODO | 30min | (report 21-42_todo-list-execution-and-verification.md item 34): one job serializes the Go tests behind the nix gate |
| CI: post coverage numbers as a PR comment or job summary | TODO | 30min | (report 21-42_todo-list-execution-and-verification.md item 35): the pipeline computes coverage but never surfaces it |
| Sweep scratch/ (rot-probe, plush before/after PNGs, ab-store jpgs): delete what is dead, keep what a next session needs | TODO | 20min | (report 21-42_todo-list-execution-and-verification.md item 37): the scratch holds screenshots of the user's screen and accumulated experiment artifacts |
| CI: weigh markdown-lint, gitleaks, codespell for the pipeline (they are on-demand buildflow steps today) | TODO | 20min | (report 21-42_todo-list-execution-and-verification.md item 38): all three run on demand only; the weekly cron would catch rot |
| DOMAIN_LANGUAGE.md: add "temporary transform" (the IPC rotation used for verification) and "verification by two instruments" if it generalizes | TODO | 15min | (report 21-42_todo-list-execution-and-verification.md item 44): the rotated-output verification used a temporary transform and two instruments, worth a glossary entry |
| Weigh a `pink-ribbon-doctor` subcommand: NIRI_SOCKET presence, seat name, outputs parseable, for better first-run diagnostics | TODO | 1h | (report 21-42_todo-list-execution-and-verification.md item 46): a silent tracker needs a diagnosis mode; the subcommand would name what is missing |
| Review whether `SetLayout` should keep the fix's named output when the output disappears (currently keeps the name; verify that is the documented behavior) | TODO | 30min | (report 21-42_todo-list-execution-and-verification.md item 49): estimate.SetLayout keeps the last name today; the behavior is asserted but the decision is not recorded |

## Done

See `CHANGELOG.md` (0.1.3, 2026-12-19). Resolved on 2026-12-19, each with
evidence:

- Rotated outputs: verified a non-fix. niri adds pointer deltas raw in logical
  space (`src/input/mod.rs`, `new_pos = pos + event.delta()`, no transform in
  the motion path, smithay forwards them untouched), which is exactly what the
  tracker integrates; Quickshell reports the transformed logical size
  identical to niri's `logical` rectangle, measured live at 0 (3072x1728) and
  90 (1728x3072), restored after. FEATURES.md moved the row to
  FULLY_FUNCTIONAL.
- Pointer acceleration profile: decided not to read it. The owner's niri runs
  `accel-profile "flat"` at speed 0, where the accelerated delta niri applies
  equals the unaccelerated delta the tracker integrates; niri's IPC exposes no
  input configuration (niri-ipc `Request`/`Event` enums); the designed path if
  it ever matters is on the ROADMAP.
- The `plush` fur outline softened: displacement 2.6-3.1 to 1.7-2.1, noise
  frequency 0.55/0.85 to 0.38/0.62, outline opacity 0.85 to 0.6; frames
  rendered and compared on a light background at 2x.
- The curated golangci set satisfied: 86 warnings down to 0.
- The tracker error paths covered: seat close, output flush, serve fix report,
  failing-output exit, held-back report (emit timer), overlay-input failure
  and exit, `--seat` in a stub build. cmd coverage 27.3% to 65.3%; the race
  detector also caught and fixed a real shared-buffer race in the new tests.
- docs-gates wired into the flake check (`docs-gates` input from
  Artmann-Technologies, nixpkgs follows ours), proven red by planting 16
  unharvested reports and green again after cleanup.
- CI hardened: `go vet`, advisory govulncheck, Monday 06:00 UTC cron.
- `nix profile install` proven end-to-end from the flake (installed, on PATH,
  removed); the GitHub-URL variant fails only at the pushed mid-session
  commit and heals with the push above.
- Release 0.1.3 prepared: versions bumped in both files, CHANGELOG section
  written, the missing v0.1.1 tag documented as a gap (Q2 default).
- Dependabot `gomod` entry kept as a guardrail with the reason inline; the
  accidental TODO_LIST title deletion from a red-proof experiment repaired.
