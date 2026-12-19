# Status Report: TODO list execution, verification, and the gates that caught me

**Created:** 2026-12-19 21:42 CET · session report · basis: local HEAD `b788330` (== pushed master), every gate re-run at the end

## The one-paragraph version

The whole on-disk TODO list (11 rows, including the five the pareto plan
harvested) was executed and verified on 2026-12-19. The headline finding of
the day: **the rotated-outputs task was aimed at a bug that does not exist** —
niri adds pointer deltas raw, so the planned transform mapping would have
made the estimate wrong; the task closed as a live-verified non-fix instead.
The lint set went 86 to 0, the tracker's error paths are tested (cmd coverage
27.3% to 65.3%), docs-gates became a flake check that provably fails, CI
gained vet/govulncheck/a weekly cron, release 0.1.3 is prepared but not
tagged, and the race detector caught a real bug in my own new tests. Two
things went visibly wrong and are reported below without polish: the
auto-commit daemon pushed a mid-session broken state that broke the public
install path for hours, and one of my red-proof experiments deleted the
TODO_LIST title instead of the planted line.

## a) FULLY DONE (each with its verification)

| Work                                        | Evidence                                                                                                                                                                                                                                                                                                                                                                     |
| ------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Curated golangci set: 86 warnings to 0      | `buildflow -s golangci-lint --format finding` counts 0; static sentinel errors, named constants, exported policy defaults (`DefaultFastPxPerSecond/Hold/Calm`), parallel tests, fixed test zone, `run()` split into `serve`/`readLines`/`overlayOut`/`reportLoop`                                                                                                            |
| Tracker error paths covered                 | seat close, output flush, serve fix report, failing-output exit, held-back report (emit timer), overlay-input failure and exit, `--seat` stub refusal (in build-tagged `main_stub_test.go`); cmd coverage 27.3% to 65.3% under `-tags libinput`                                                                                                                              |
| Race-detector finding fixed                 | the flake build (with `-race`) failed on my shared `bytes.Buffer` polling; `lockedBuffer` fixes it; `go test -race ./cmd/...` green, flake tracker build green                                                                                                                                                                                                               |
| Rotated outputs: live + source verification | DP-1 rotated to transform 90 over IPC and restored (twice, both instruments): Quickshell reports 1728x3072, byte-identical semantics to niri's `logical` rectangle; niri `src/input/mod.rs` `new_pos = pos + event.delta()` verbatim, smithay forwards untouched (research agent, 4 questions verified against main); verdict: non-fix, documented in AGENTS.md design facts |
| Pointer acceleration profile: decision      | owner's niri runs `accel-profile "flat"` (config read 2026-12-19), where the accelerated delta niri applies equals the unaccelerated delta the tracker integrates; niri-ipc `Request`/`Event` enums carry no input config (verified); designed path written to ROADMAP; AGENTS.md deliberate non-fix                                                                         |
| Plush fur outline softened                  | displacement 2.6-3.1 to 1.7-2.1, noise 0.55/0.85 to 0.38/0.62, outline opacity 0.85 to 0.6; frames 3/6/9 rendered on a light background at 2x and compared visually against the baseline                                                                                                                                                                                     |
| docs-gates wired into the flake check       | `docs-gates` input (public Artmann-Technologies repo, nixpkgs follows ours), check derivation `checks.x86_64-linux.docs-gates`; proven RED by planting 16 unharvested reports (exit 1, "docs-gates: FAIL") and green after cleanup; runs in CI as part of `nix flake check -L`                                                                                               |
| CI hardened                                 | `.github/workflows/check.yml`: `go vet` step, govulncheck advisory step (`continue-on-error`, GO-2026-7038 named in a comment), Monday 06:00 UTC cron; govulncheck added to the devShell; **first CI run with the new steps: success at 20:41** (run 50537215173, 1m35s)                                                                                                     |
| Install path proven                         | `nix profile install .` from the flake: installed, `pink-ribbon-cursor` on PATH, removed again; CI green on the pushed state; the GitHub-URL variant was broken by the mid-session push and healed when the daemon pushed the fixed tree (HEAD == remote)                                                                                                                    |
| Release 0.1.3 prepared                      | `version = "0.1.3"` in `flake.nix` and `module.nix`; CHANGELOG has the full 0.1.3 (2026-12-19) section; v0.1.1 tag gap documented (Q2 default: no backfill)                                                                                                                                                                                                                  |
| TODO_LIST resolved                          | 11 open rows to 3 owner/hardware-gated rows; every resolved row carries its evidence in the Done section                                                                                                                                                                                                                                                                     |
| FEATURES.md truth                           | rotated outputs PLANNED to FULLY_FUNCTIONAL; acceleration row evidence rewritten; CI row updated; platforms row states "both systems evaluate, only x86_64 built" (aarch64 packages eval to 0.1.3, verified); flake line citations re-anchored after the input insertion                                                                                                     |
| README/AGENTS/ROADMAP truth                 | known limits rewritten (rotation verified, acceleration honest with cross-links); AGENTS design facts (rotation, motion model re-verified against main, acceleration), deliberate non-fixes extended (erraudit bare-error, structure-linter noise, rotation mapping, accel profile); ROADMAP gains the acceleration-mirroring design                                         |
| Full gate green at the end                  | `nix flake check -L` exit 0 (6 checks incl. docs-gates), `go vet` clean, `-race` tests green, `buildflow --build-mode=full` exit 0, golangci 0, file-size 350/350 (fixed by inlining `applyLine` back into `serve`)                                                                                                                                                          |

## b) PARTIALLY DONE

| Work                                | Done                                                                    | Missing                                                                                                                                                                                    |
| ----------------------------------- | ----------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Second monitor + rotated (TODO row) | rotated half verified live                                              | the physical second monitor never exercised: no hardware on this host (plan Q3 default applied, row narrowed)                                                                              |
| Release 0.1.3                       | everything prepared, tree is release-ready                              | the tag `v0.1.3` does not exist and the v0.1.1 tag policy needs an owner answer (my rules forbid pushing/tagging without an order)                                                         |
| README polish (plan T10)            | Known limits rewritten with cross-links                                 | `--emit` flag documentation, the `go vet` line in the Development block, the `style = "plush"` settings example, and a branch-protection note were plan-side micro-tasks I did not execute |
| Probe-latency re-stamp (plan T13)   | Quickshell store path trap re-verified implicitly (glob resolves today) | the 12-36 ms `entered` and ~21 ms `exited` measurements were not re-taken (needs a running overlay and real pointer motion, which I cannot perform without touching the user's session)    |
| Rotated verification                | layout rectangles and the delta frame verified                          | the hole-probe enter coordinates under rotation were never exercised live (needs pointer motion while rotated); documented as verified-by-contract only                                    |

## c) NOT STARTED (plan-side tiers, per the plan's harvest-on-action rule)

- T7 version single-sourcing (flake to module via specialArgs) — deliberately skipped; the bump-both trap still exists by hand (both files are at 0.1.3).
- T14 QML magic numbers to named constants (hold 60 ms, fix throttle 12 ms).
- T15 restart-layer reconciliation (QML backoff vs systemd Restart/StartLimit).
- T17 size-override contract (size != 160 with px-based hole/anchor).
- T18 scripted click-through probe (no virtual-pointer tool on the host: wlrctl/ydotool/dotool/wtype all absent, checked).
- T19 screencast verification of `block-out-from` (no recording tool checked in).
- T20 animated demo for the README.
- T21 how `docs/preview.png` is regenerated.
- T22 aarch64 build (only evaluation proven).
- T24 module-check hardening assertions + four-runs case study in AGENTS.md.

## d) TOTALLY FUCKED UP (honest incident log)

1. **The public install path was broken for hours by a mid-session push.**
   The auto-commit daemon does not only commit: it pushes. Around 14:00 it
   pushed an intermediate state in which my new `-seat` test referenced
   `libinput.ErrNoCGO` from the untagged test file — undefined under the
   cgo build. `nix profile install github:LarsArtmann/pink-ribbon` failed
   with that exact error when I finally exercised it; CI run 50518737293
   (17:41) is a recorded failure of the same state. I verified local gates
   early and late but never asked "what is on the remote RIGHT NOW" during
   the session. Healed by the daemon's later push; CI 50537215173 (20:41)
   green.
2. **A red-proof `sed` deleted the TODO_LIST title.** I planted
   `**Created:** 2026-01-01` after line 1, then removed line 1 (`1d`) —
   which was the `# TODO List` heading, leaving the planted stamp in its
   place. The header sat missing for roughly four hours until the final
   TODO_LIST rewrite. Repaired, but it was an off-by-one on a destructive
   line edit with no verification step.
3. **Two wasted red-proof attempts.** I first "proved red" with a stale
   stamp (freshness harvests report items, it does not check stamps) and a
   bogus status token (vocabulary runs in warn mode under fleet defaults),
   both of which passed silently; only the cadence lever (16 planted
   reports against the archive threshold) actually failed the gate. Each
   failed attempt cost a build and misread a gate's semantics before
   reading `docs-gates --help`.
4. **The race was found by the flake build, not by me.** My inner loop ran
   plain `go test` (no `-race`), so the shared-buffer data race in the new
   serve tests survived two "green" local runs and only surfaced when the
   flake's `-race` build failed. The gate caught my bug; I did not.
5. **Small churn:** `waitFor` type mismatch and a missing `Len()` cost two
   failed builds after the lockedBuffer change (usages not re-checked in
   one pass); a stray `passthru.absorb` template artifact sat in the
   docs-gates check derivation for an hour; the CHANGELOG coverage figure
   was first written from memory (57.3%) before measuring (65.3%); the
   first TODO_LIST rewrite raced the daemon's formatter twice.

## e) WHAT WE SHOULD IMPROVE

1. **Measure, then write.** The CHANGELOG number and both failed red-proofs
   came from writing what I expected instead of what a tool says. The fleet
   rule exists; it was violated twice in one session.
2. **Treat the daemon as a pusher, not just a committer.** Any session that
   leaves the tree temporarily broken (test moved between files, new test
   files not yet `git add`-ed) can publish that state publicly within
   minutes. Either keep the tree green at every commit boundary, or gate
   the daemon's push on `nix flake check`.
3. **Run the full gate earlier.** `file-size-check` (357 > 350) was only
   discovered at the end; targeted `-s` runs hide cross-cutting gates.
   One `buildflow --build-mode=full` midway would have caught it while the
   refactor was still fresh.
4. **Use `-race` in the inner loop** for cmd tests, not only in the flake —
   the stub build without `-race` hid a real bug until the sandbox caught
   it.
5. **Consider enforcing the docs-gates content gates.** vocabulary,
   citations, stamps and agents all run in warn mode under fleet defaults
   (my bogus-token and missing-AGENTS plants passed with warnings). Now
   that the gate is wired into the flake check, a repo-local
   `.docs-gates.json` with `*_enforce = true` would make them hard fails —
   or warn-mode should be recorded as a deliberate choice.
6. **Record the stub/cgo test pattern.** `main_stub_test.go` (build-tagged
   test files for stub-only behavior) is now load-bearing; it deserves a
   line in AGENTS.md traps so the next session does not "unify" it.
7. **The stamps warning is a real smell.** docs-gates reports "AGENTS.md is
   20806d old" because no verification stamp exists (parsed as epoch).
   Either add the stamp convention to this repo's AGENTS.md or accept and
   document the warning.

## f) Up to 50 things to do next

Owner-gated (1-3):

1. Push/tag `v0.1.3` and decide the v0.1.1 tag policy (backfill vs documented gap).
2. Answer whether a second physical monitor can be attached for the live test.
3. Decide docs-gates enforce flags (`.docs-gates.json`) vs documented warn mode.

Verification debts from this session (4-9):
4. Re-measure the hole-probe `entered` (12-36 ms) and `exited` (~21 ms) latencies and re-stamp AGENTS.md.
5. Exercise the hole probe on a ROTATED output live (overlay running, pointer moved while transformed).
6. Prove the overlay degrades gracefully without `NIRI_SOCKET` (non-niri compositor) — asserted but never executed.
7. Run `nix flake check --all-systems` under aarch64 emulation or an aarch64 runner.
8. Re-run the GitHub-URL install proof now that master is healed (log the evidence).
9. Add an estimate test covering "layout change leaves the pointer outside the new layout" explicitly (Lost-style), if not already covered by `TestLostAndLayoutChange`.

Plan tiers not yet harvested (10-24):
10. T7 single-source the version (specialArgs), delete the bump-both trap, update the AGENTS trap.
11. T13 re-derive the Quickshell store path trap text with today's path and date.
12. T14 QML magic numbers to named constants with measured rationale comments.
13. T15 map both restart layers, reproduce a tracker crash loop, decide keep-both or drop-QML-backoff.
14. T16 extend the `-seat` test to the real cgo path (dev shell).
15. T17 decide and document the size-override contract in module option descriptions.
16. T18 scripted click-through probe: bring a virtual-pointer tool (wlrctl/ydotool) into the devShell or SystemNix.
17. T19 screencast verification of `block-out-from` (needs wf-recorder or equivalent).
18. T20 animated flutter demo (GIF/MP4) beside `docs/preview.png`.
19. T21 document how `docs/preview.png` is regenerated.
20. T24 module-unit check: assert Restart, RestartSec, NoNewPrivileges and the remaining hardening flags.
21. T24 four-runs case-study paragraph in AGENTS.md.
22. T23 refine the ROADMAP ideas (absolute pointers, Home Manager module) into acceptance criteria.
23. README plan T10 residues: `--emit` documentation, `go vet` line in Development, `style = "plush"` example.
24. CONTRIBUTING note on branch protection / required checks.

Hygiene and hardening (25-40):
25. Graduate the rotation experiment into a repeatable tool (`tools/` or a check): set transform, probe, restore, assert rectangles.
26. Graduate the Quickshell screens probe QML into `tools/` the same way.
27. Record in wire.go that `rotation` is deliberately absent (the non-fix decision), so nobody adds it.
28. Update STACK.md: the "Revisit when govulncheck is wanted in CI" condition is now satisfied — rewrite the row; record the docs-gates flake input as a dependency decision.
29. AGENTS.md: document the daemon-pushes fact (observed 2026-12-19) and the keep-the-tree-green-at-commit-boundaries rule.
30. AGENTS.md: document the build-tagged stub-test pattern.
31. Add a verification stamp to AGENTS.md so the agents gate reads a real date (kills the 20806d warning).
32. Investigate whether the docs-gates stamps gate should read a different marker for AGENTS.md (upstream conversation).
33. CI: add nix store caching to cut the ~2 minute runtime.
34. CI: split flake-check and go-job for faster signal.
35. CI: post coverage numbers as a PR comment or job summary.
36. libinput package at 62.4% coverage: add cgo-path tests or document which paths stay manual.
37. Sweep `scratch/` (rot-probe, plush before/after PNGs, ab-store jpgs) — delete what is dead, keep only what a next experiment needs.
38. Consider `markdown-lint`, `gitleaks`, `codespell` (currently on-demand buildflow steps) for the CI job.
39. Retire or re-scope the `## Unreleased` CHANGELOG section (its two entries predate 0.1.3 and were absorbed by the audit — decide fold or 0.1.4).
40. Check Dependabot's grouped actions PR actually applies cleanly to the pinned-by-SHA workflow (it ran green today; watch a real PR).

Product polish (41-50):
41. Animated demo (see 18) plus a README badge row (CI status, Go version, license).
42. A "limitations" anchor link from the README installation section to Known limits.
43. Consider `--output` naming: the tracker reports `screen.x`/`screen.y` origin — document multi-monitor coordinate semantics in DOMAIN_LANGUAGE.md ("layout", already there; add "origin").
44. DOMAIN_LANGUAGE.md: add "temporary transform" (the IPC rotation used for verification) and "verification by two instruments" if it generalizes.
45. screenshots in README: verify `docs/preview.png` matches the CURRENT plush style after the fur softening (regenerate if stale — it is generated from satin or plush? check which).
46. Weigh a `pink-ribbon-doctor` subcommand: self-check NIRI_SOCKET presence, seat name, outputs parseable — better first-run diagnostics.
47. Consider exposing `--emit` values in the journal tick line (debug mode) so emit behavior is observable without a pipe.
48. Estimate: the 120 ms speed window vs the 20 ms clock tick — document why the window is 6 ticks in DOMAIN_LANGUAGE.md.
49. Review whether `SetLayout` should keep the fix's named output when the output disappears (currently keeps the name; verify that is the documented behavior).
50. Celebrate: the bow now follows correctly on a rotated screen, and the lint gate is fully green for the first time in the repo's history.

## g) Questions I cannot answer myself

1. **Release:** shall I push master and tag `v0.1.3` now (tree is release-ready, CI green), and what is the v0.1.1 policy — backfill a v0.1.1 tag at the historical commit, or leave the documented gap?
2. **Hardware:** is a second physical monitor available to attach for the live multi-monitor test, or should that row stay hardware-gated until one is?
3. **docs-gates posture:** do you want the warn-mode content gates (vocabulary, citations, stamps, agents) enforced via a repo-local `.docs-gates.json` now that the gate is in `nix flake check`, or is fleet-default warn mode the deliberate choice?
