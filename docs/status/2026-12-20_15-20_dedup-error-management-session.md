# Status report: dedup + superb error management session

**Created:** 2026-12-20 15:20 CET · Crush session (dedup + error-management pass) · backlog basis: TODO_LIST.md open rows + this session's own observations

**Scope.** VERIFIED this report: `go vet ./...` and `go test ./... -count=1` on the stub path (green, 2026-12-19 23:1x); `nix develop` cgo tests `-tags libinput` (green, `internal/libinput 0.442s`); `gofmt -l cmd internal` clean; `docs-gates run .` PASS with all ten gates green (2026-12-19 23:4x, re-checked below); `buildflow -s nix-build` 1/1 passed in 37.3s; `art-dupl --sort total-tokens -t 1 --suggest-generics --type-aware` re-run showing 2 actionable groups, 4 clones / 14 tokens, 70 suppressed (down from 3 / 6 / 16 / 71). NOT verified: one single clean end-to-end `nix flake check -L` pass after the final AGENTS.md edit (covered piecemeal by the docs-gates check and the nix-build targets instead); the race detector's output under the new overlayOut tests (the sandbox check built green but I did not read its log line); cmd test coverage after the error-path additions (last measured 65.3% by the previous session, not re-measured); anything on the live desktop (overlay behavior, hole-probe latencies — owner-gated); CI on a push (no push happened); the auto-commit daemon's staged-file behavior beyond one observation. Report describes tree at `82283be`.

## Session summary

One session, two directives: "deduplicate all" (over the user's `art-dupl -t 1` report: 3 actionable groups) and "and superb error management!". Both delivered; along the way two pre-existing red quality gates were found and fixed.

### What the session changed (code)

| Change                                                                 | Where                                                                        | Why                                                                                                                                                         |
| ---------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Merged `noteClose`/`noteFlush` into one `note(what, err, stderr)`      | `cmd/pink-ribbon-tracker/main.go:338`                                        | Clone group 3: two identical note-writing bodies differing only in the message                                                                              |
| `overlayOut` gained `note` callback + `fail()` (note-once) + `flush()` | `cmd/pink-ribbon-tracker/main.go:203-246`                                    | The flush failure was silently swallowed (cancel only); the old `noteFlush` was dead code with a test but no caller                                         |
| serve takes `noteOutput func(err error)`; defers `out.flush()`         | `cmd/pink-ribbon-tracker/main.go:230`                                        | Last buffered position lines reach the overlay before an exit; one diagnostic, never a flood                                                                |
| Poll error keeps its errno                                             | `internal/libinput/libinput.go:196`                                          | `errors.New("libinput: poll failed")` lost the cause; cgo refuses bare `C.errno`, so `pink_wait` gained `int *out_errno` (mirrors `pink_open`'s `int *err`) |
| `DeviceNames` returns `([]string, error)`; `s.dispatch()` extracted    | `internal/libinput/libinput.go:216`                                          | A failed dispatch hid behind an empty device list; the identical error-wrap was duplicated in `Run` and `DeviceNames`                                       |
| `App.Devices` journals the failure                                     | `internal/app/app.go:86`                                                     | The device log is the "diagnose a silent tracker" hook; an error there belongs in the journal, not as an unexplained empty list                             |
| Stub mirrors the new signature                                         | `internal/libinput/libinput_stub.go:68`                                      | Stub must mirror the cgo API (documented deliberate non-fix)                                                                                                |
| Tests                                                                  | `cmd/pink-ribbon-tracker/main_test.go`, `internal/libinput/libinput_test.go` | Merged note tests, new `TestOverlayOutNotesOnceAndCancels`, failing-output test now asserts exactly one note with the cause                                 |

### What the session changed (docs and gates)

- 17 pre-existing unharvested report items (from `docs/status/2026-12-19_21-42_*.md`) harvested into TODO_LIST.md as rows, each pre-flighted (`docs-gates freshness . --pre-flight`) — two reword iterations to avoid token-budget drift (no `flake`/`check`/`docs`/date-token pushes past DF 8).
- AGENTS.md: cgo errno trap recorded ("cannot refer to errno directly" → out-param pattern).
- `.gitignore`: `.docs-gates-preflight.json` (the land-parity ledger) added per the tool's own note.
- `docs-gates run .`: **PASS, all gates green** (was FAIL on freshness + audit-all before the harvest).
- `buildflow -s nix-build`: **1/1 passed** (was starved when first run concurrently with the flake check).
- `art-dupl -t 1`: **3 → 2 actionable groups**; both remaining groups are accepted with rationale (stub mirrors cgo API — documented deliberate non-fix; `return nil, ErrNoCGO` sentinel returns are idiomatic stub shape).

## a) FULLY DONE

1. Clone group 3 (`noteClose`/`noteFlush`) eliminated; single `note()` helper with one test covering three calls.
2. Flush-failure path wired: `overlayOut.fail()` notes once and cancels; `flush()` at serve exit; covered by a dedicated unit test and the rewritten failing-output serve test.
3. Poll errno preserved through the C boundary (out-param, go vet + cgo tests green).
4. `DeviceNames` error surfaced into the journal via `App.Devices`.
5. `dispatch()` helper deduplicated the two identical wrap sites.
6. All tests green on both build paths (stub and `-tags libinput`), gofmt clean, go vet clean.
7. docs-gates battery fully green (17 items harvested, every row pre-flighted SAFE).
8. buildflow nix-build gate green.
9. art-dupl re-run: zero harmful duplication; 2 accepted groups with documented rationale.
10. AGENTS.md updated with the cgo errno trap (committed by the auto-daemon as `82283be`).

## b) PARTIALLY DONE

1. **CHANGELOG record for this session** — missing. The 0.1.3 section predates the dedup/error work; master now carries unreleased changes and the TODO row "Push master and tag v0.1.3" still claims "the tree is release-ready" from before this session. The claim is now stale in both TODO_LIST evidence and the release boundary itself.
2. **One clean end-to-end `nix flake check -L` pass** — not run after the final docs edits; greenness is established piecemeal (docs-gates check green, nix-build's 6 targets green). Almost certainly green, but not proven in a single run.
3. **Race-detector observation** — the sandbox race tests ran inside the nix checks (green build), but I never read the race log itself for the new `overlayOut` state (`noted` flag). Single-goroutine by construction, so risk is low, not zero-proven.
4. **cmd coverage** — previous session: 65.3%. This session added error paths (fail-once, exit flush); not re-measured.
5. **art-dupl invocation hygiene** — the tool's own note says `--suggest-generics` takes precedence over `--type-aware` and to drop the latter unless intentional; the session re-ran with the user's exact flags and never addressed the redundancy.

## c) NOT STARTED

All 17 items harvested into TODO_LIST.md remain unworked (they were routed, not done): the v0.1.3 push/tag decision, second-monitor test, CI watch, docs-gates enforce decision, hole-probe latency re-measure, GitHub-URL install proof, T7 version single-sourcing, T13 Quickshell path re-derive, T18 virtual-pointer tooling, T20 animated demo, both T24 items, CONTRIBUTING note, screens-probe graduation, CI store caching, CI job split, CI coverage surfacing, scratch sweep, CI lint-tool weighing, DOMAIN_LANGUAGE glossary additions, `pink-ribbon-doctor`, and the `SetLayout` behavior review. Also not started: archiving the two now-fully-harvested status reports (the cadence gate allows them to age, but the archive ritual is the eventual end state).

## d) TOTALLY FUCKED UP

Nothing in the tree is broken — both gates are green and the diff is small. What _was_ fucked up this session, honestly:

1. **My own log truncation cost two wasted harvest cycles.** The first `docs-gates` failure output was read through `head`-limited windows; I concluded "two unharvested items", landed 2 rows, re-ran the gate, and discovered 15 more (items 8–37, then 38/44/46/49). The full list was on screen the first time. The lesson is the global one: never verdict from a truncated window.
2. **Concurrent gate runs starved each other.** `buildflow --build-mode dev` and `nix flake check -L` ran in parallel; buildflow's nix-build step was killed after 3s of no output (CPU starvation) and the whole run exited red. The re-run alone passed in 37s. Heavy nix work must be sequential here.
3. **The release-ready claim went silently stale.** The 21:42 report and the TODO row both state the tree is release-ready for v0.1.3; this session then added unreleased changes to master without updating either. No gate catches a stale _claim_ about release readiness — that class only fails when a human reads it.

## e) WHAT WE SHOULD IMPROVE

1. **Journal format is a small split brain.** Fatal errors print as `pink-ribbon-tracker: <err>` (main), cleanup notes print as `pink-ribbon: <step>: <err>` (note), and per-line overlay errors print bare via `logger.Print(err)` (no prefix, no flags). Three formats on one stderr stream; unify on one prefix and route the logger through it.
2. **Gate discipline**: run one heavy gate at a time; read gate output in full before verdicting; pre-flight an entire harvest batch at once instead of in two waves.
3. **Accepted-clone baselines should be gates, not prose** (the dedup skill's own doctrine): pin "exactly 2 actionable groups" as a committed baseline check so a third group turns a gate red instead of relitigating AGENTS.md prose.
4. **Coverage of error paths**: add a test for the oversized overlay line (a >1 MiB line drives `bufio.Scanner` to `ErrTooLong` → the failures channel — that path has no test), and re-measure cmd coverage after.
5. **Doc freshness automation is working — respect it**: the pre-flight + token-budget ritual is what kept the harvest from genericizing shared tokens; keep citing reports with short stems (full paths burned the `docs` token budget).
6. **Serve has a dead branch**: `line, ok := <-lines; if !ok` is unreachable (`readLines` never closes the channel). Either close the channel on clean end-of-input or delete the branch — decide, don't leave it as ambient noise.
7. **README troubleshooting**: the journal gained new shapes ("pink-ribbon: writing to the overlay: broken pipe"); the README's run/troubleshoot section should name them.

## f) Next things (up to 50, sorted: existing TODO rows first, then session-derived leads — the extras are brainstorm/ROADMAP fuel, not commitments)

1. Decide the release boundary for this session's work: fold into v0.1.3 before tagging, or cut as 0.1.4 (blocks the push row).
2. Write the CHANGELOG section for the dedup + error-management work.
3. Re-stamp the "Push master and tag v0.1.3" row's evidence (tree moved after the release-ready claim).
4. Push master and tag v0.1.3; decide the v0.1.1 tag policy (backfill vs documented gap) — existing row.
5. Watch the CI run on the next push (vet, govulncheck, docs-gates, weekly cron) — existing row.
6. Decide docs-gates enforce flags vs documented warn mode — existing row.
7. Re-measure the hole-probe entered/exited latencies and re-stamp AGENTS.md — existing row.
8. Test on a second physical monitor — existing row.
9. T7 single-source the version via specialArgs; delete the bump-both trap — existing row.
10. T13 re-derive the Quickshell store path trap text — existing row.
11. T18 scripted click-through probe (virtual-pointer tool in devShell/SystemNix) — existing row.
12. T20 animated flutter demo beside preview.png — existing row.
13. T24 module-unit test asserting the module's hardening flags — existing row.
14. T24 four-runs case-study paragraph in AGENTS.md — existing row.
15. CONTRIBUTING note on branch protection and required status gates — existing row.
16. Graduate the Quickshell screens probe QML into tools/ — existing row.
17. CI: nix store caching — existing row.
18. CI: split the flake gate and the go-job — existing row.
19. CI: post coverage numbers as a PR comment or job summary — existing row.
20. CI: weigh markdown-lint/gitleaks/codespell — existing row.
21. DOMAIN_LANGUAGE.md: "temporary transform" + "verification by two instruments" entries — existing row.
22. Weigh a `pink-ribbon-doctor` subcommand — existing row.
23. Review whether `SetLayout` keeps a disappeared output's name — existing row.
24. Sweep scratch/ — existing row.
25. Unify the three stderr journal formats (main prefix, note prefix, bare logger) — session lead.
26. Decide the dead `if !ok` branch in serve (close the channel or delete it) — session lead.
27. Add the oversized-overlay-line test (>1 MiB → `ErrTooLong` → failures channel) — session lead.
28. Re-measure cmd coverage after the error-path additions — session lead.
29. Run one clean end-to-end `nix flake check -L` after the next change batch — session lead.
30. Pin the accepted art-dupl groups as an enforced baseline (2 actionable groups or red) — session lead.
31. Drop `--type-aware` from future art-dupl runs (`--suggest-generics` supersedes it) — session lead.
32. Verify and document the auto-commit daemon's staged-file behavior (it skipped a staged AGENTS.md; unstaging let it sweep) — session lead; file upstream if it is a blind spot.
33. Archive `docs/status/2026-12-19_10-32_*.md` (all items resolved; banner + MANIFEST row + README table removal) — session lead.
34. Archive `docs/status/2026-12-19_21-42_*.md` the same way — session lead.
35. README troubleshooting: document the new journal note shapes — session lead.
36. Cross-link the stub's `ErrNoCGO` message to the AGENTS.md header/PKG_CONFIG_PATH recipe so a stub-build error tells the whole fix — session lead.
37. Consider pinning or deleting the unreachable `App.Sync` marshal-failure branch (struct-of-primitives cannot fail) — session lead.
38. ROADMAP: adaptive emit pacing (the fixed 4 ms floor is fine today; revisit only with a measured problem).
39. ROADMAP: multi-seat support (the tracker hardcodes one udev seat by flag; a doctor/multi-seat design belongs on the roadmap).
40. ROADMAP: libinput gesture/scroll events (currently converted to nothing; only needed if the bow should react).
41. ROADMAP: direct layer-shell rendering without Quickshell (a large rewrite; only if Quickshell becomes a liability).
42. ROADMAP: estimated-vs-fixed drift telemetry (how often the probe fires would say whether 1000 px/s disarm is right).
43. Harvest the reports again after the next session that writes a status report (this one included) so the freshness gate stays green.
44. Keep `.docs-gates-preflight.json` out of commits (now gitignored; verify it stays ignored).
45. When rows get struck, use `docs-gates purge` to fold them into a CHANGELOG entry rather than hand-editing.
46. After the archive ritual, re-run the cadence gate to confirm the thresholds relax.
47. Re-check the deliberate non-fixes list (stub mirroring, transform mapping, acceleration profile, erraudit advisories, structure-linter noise) on the next lint sweep so nobody "repairs" them.
48. Keep the two-version trap (flake.nix + module.nix) on the radar until T7 lands: any release bump touches both.
49. When the v0.1.3 tag lands, verify `nix profile install` from the GitHub URL (the proof the TODO row 4's evidence cites as healed).
50. Re-run the full status-report ritual after the release push so the next session starts from a fresh snapshot.

## g) Questions I cannot figure out myself

1. **Release boundary**: does the dedup + error-management work fold into the pending v0.1.3 tag (write the CHANGELOG section, re-stamp the release-ready claim, then push and tag), or does it become its own 0.1.4? This decides rows 1-3 and I have no basis to choose.
2. **Acceptance gate**: should the two accepted art-dupl groups be pinned as an enforced baseline (CI/gate red when a third group appears), or is prose acceptance in AGENTS.md enough for a repo this size?
3. **Daemon behavior**: the auto-commit daemon skipped a _staged_ AGENTS.md and swept it only after `git reset` — is skipping staged files intended, or is this the known blocker class again (the global AGENTS.md documents a staged-entry suspect from 2026-12-13)? I observed it once; confirming intent needs either the daemon's source or your answer.

_Waiting for instructions._
