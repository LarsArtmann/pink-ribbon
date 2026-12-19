# Pareto Execution Plan: pink-ribbon

**Created:** 2026-12-19 10:48 CET · pareto-planning session · input: TODO_LIST.md (6 open rows), ROADMAP.md (5 raw ideas), status report `docs/status/2026-12-19_10-32_docs-health-audit-session.md` (50-item list, written minutes ago at the same HEAD) · HEAD `0fbaaf6`

**Errata (stale-backlog corrections, skill Step 0):** none. Every ranked task was
verified open in this session's audit (every file read, gates run at `97a2d1d`).
Two status-report items are deliberate NO-OPs and are not planned: #33 (no
`.docs-gates.json` — fleet defaults suffice), #45 (`.config/metadata.yaml`
importance — outside this repo's control). #50 (re-run the audit) is a standing
ritual, not a task.

**The result this plan maximizes:** pink-ribbon's promise — a pointer bow that
works on every setup, never interferes, installable with one line, and
documented truthfully — _believed by evidence, not by claims_.

**Verschlimmbesser guardrails (per the skill and the owner):** no corpus
reformats, no rewriting of historical docs (CHANGELOG is append-only except the
already-made same-day refile), no new dependencies (STACK.md: standard library
only), no touching the artwork pipeline, every change re-runs
`nix flake check -L` + `docs-gates run .` before it is called done.

---

## Step 1 — Pareto breakdown

### The 1% that delivers 51% — prove the front door

**One thing: prove that what README promises actually works, then release it.**
CI green (T1) + `nix profile install` executed once (T1) + release 0.1.3 tagged
with the version split closed (T2). Every visitor's first two commands are the
README's two commands; if either lies, nothing else in the repo matters. Today
FEATURES.md rates these FULLY_FUNCTIONAL on _shape alone_.

### The 4% that delivers 64% — make truth permanent

The 1% plus **enforcement**: `docs-gates run .` wired into the repo gate (T3)
and `go vet` + `govulncheck` + a scheduled run added to CI (T4). This session
proved doc rot and stale claims are this repo's dominant failure mode
(false CI claim, stale buildflow traps, version split-brain, disordered
CHANGELOG). Manual checking rotted once already; gates do not.

### The 20% that delivers 80% — the correctness batch

The 4% plus eight bounded tasks (T5–T10): golangci warnings to zero (pending
owner answer Q1), the three untested error paths in the tracker daemon, the
version single-sourced (kills the bump-both trap class forever), one buildflow
pass over the new docs, the four small hygiene decisions, and the README/docs
polish batch. These close every factual or structural debt the audit found.

### The other 80% of work → the last 20% (completeness)

T11–T24: rotated outputs, multi-monitor testing (blocked on Q3), re-stamping
live facts, QML constants, restart-layer reconciliation, seat/size contracts,
click and screencast probes, animated demo, preview regeneration docs,
aarch64, ROADMAP refinements, module-check extension, and the four-runs case
study. Valuable, mostly independent, none blocking the tiers above.

---

## Step 2 — Comprehensive plan (30–100 min tasks, 24 tasks, ALL todos)

| #   | Tier | Task                                                                                                                   | Covers (status-report items) | Effort  | Impact                       |
| --- | ---- | ---------------------------------------------------------------------------------------------------------------------- | ---------------------------- | ------- | ---------------------------- |
| T1  | 1%   | Verify CI green on GitHub and prove the README install path end-to-end                                                 | 2, 3                         | 40 min  | Trust in every claim         |
| T2  | 1%   | Cut release 0.1.3: bump version in flake + module, Unreleased → 0.1.3, tag; decide v0.1.1 gap (Q2)                     | 5, 6, 38                     | 60 min  | Release integrity            |
| T3  | 4%   | Wire `docs-gates run .` into the flake check or `check.yml`                                                            | 1                            | 45 min  | Doc rot becomes a red CI     |
| T4  | 4%   | CI hardening: `go vet`, govulncheck (or vulnix), weekly schedule                                                       | 15, 16, 17, 43               | 50 min  | Catches what tests miss      |
| T5  | 20%  | Satisfy the curated golangci set to zero warnings (Q1)                                                                 | 10, 11                       | 100 min | Lint gate fully green        |
| T6  | 20%  | Test the tracker's error paths: seat Close, output Flush, scanner error, emit-timer reset                              | 4, 25, 26                    | 60 min  | The daemon is the product    |
| T7  | 20%  | Single-source the version (flake → module via specialArgs), delete the bump-both trap                                  | 12                           | 90 min  | Split-brain killed           |
| T8  | 20%  | One deliberate `buildflow` pass (dprint + linters) over the whole tree incl. new docs                                  | 13, 49                       | 30 min  | Formatter-stable docs        |
| T9  | 20%  | Hygiene decisions batch: Dependabot gomod entry, TODO-row merge, platforms truth in FEATURES                           | 18, 19, 41                   | 30 min  | Smaller honest backlog       |
| T10 | 20%  | README/docs polish: Known-limits ↔ FEATURES cross-links, `--emit` doc, vet line, plush example, branch-protection note | 29, 31, 32, 40, 44           | 45 min  | Reader never hits a dead end |
| T11 | 80%  | Rotated outputs: map the estimate through the output transform + tests                                                 | 7                            | 100 min | Correctness on rotation      |
| T12 | 80%  | Multi-monitor and rotated live testing session (Q3 hardware)                                                           | 8                            | 100 min | Second-screen trust          |
| T13 | 80%  | Re-stamp live design facts: probe latency re-measure, Quickshell store path, glossary cross-ref                        | 30, 37, 39                   | 60 min  | AGENTS.md stays true         |
| T14 | 80%  | QML magic numbers to named constants: hold 60 ms, fix throttle 12 ms                                                   | 23                           | 30 min  | Probe behavior legible       |
| T15 | 80%  | Reconcile restart layers: QML backoff vs systemd Restart/StartLimit, verify or simplify                                | 24                           | 90 min  | No restart fights            |
| T16 | 80%  | Test the `-seat` flag path (non-default seat)                                                                          | 27                           | 30 min  | Flag not paper               |
| T17 | 80%  | Size-override contract: size ≠ 160 with px-based hole/anchor — decide and test                                         | 28                           | 60 min  | No silent distortion         |
| T18 | 80%  | Scripted click-through probe: prove clicks pass except the warning window                                              | 36                           | 60 min  | Core promise proven          |
| T19 | 80%  | Screencast verification: niri `block-out-from` actually hides the bow                                                  | 35                           | 45 min  | Privacy claim proven         |
| T20 | 80%  | Animated demo (flutter GIF/MP4) for the README                                                                         | 22                           | 100 min | Sell the motion              |
| T21 | 80%  | Document how `docs/preview.png` is regenerated                                                                         | 21                           | 30 min  | Reproducible artwork         |
| T22 | 80%  | aarch64-linux: run `nix flake check --all-systems` or state the omission in FEATURES                                   | 14                           | 30 min  | Platform claims honest       |
| T23 | 80%  | ROADMAP refinement + plan harvest: absolute pointers, HM module, pointer-API watch                                     | 20, 46, 47, 48               | 60 min  | Backlog stays living         |
| T24 | 80%  | Module-check extension (Restart/hardening asserts) + four-runs case study in AGENTS.md                                 | 34, 42                       | 60 min  | Unit shape pinned forever    |

Answers needed: Q1 gates T5, Q2 gates half of T2, Q3 gates T12. Defaults if
unanswered: fix warnings to zero; document the v0.1.1 gap in CHANGELOG; treat
multi-monitor as hardware-blocked.

Total: 24 tasks ≈ 29.5 h.

---

## Step 3 — Fine breakdown (≤ 12 min micro-tasks, 78 tasks, ALL todos)

Sorted in execution order (tier, then impact/effort). "—" = applies to all.

| #   | Tier | Micro-task (≤ 12 min)                                                                         | Task | Effort |
| --- | ---- | --------------------------------------------------------------------------------------------- | ---- | ------ |
| M1  | 1%   | `gh run list --limit 5`; read latest check.yml run log                                        | T1   | 5 min  |
| M2  | 1%   | If red: triage the failing step, capture the error                                            | T1   | 12 min |
| M3  | 1%   | `nix profile install github:LarsArtmann/pink-ribbon`                                          | T1   | 8 min  |
| M4  | 1%   | Launch `pink-ribbon-cursor` from the profile; verify window + journal                         | T1   | 8 min  |
| M5  | 1%   | Uninstall profile copy (`nix profile remove`); record verdict                                 | T1   | 4 min  |
| M6  | 1%   | Decide Q2: v0.1.1 tag backfill vs documented gap                                              | T2   | 5 min  |
| M7  | 1%   | `flake.nix` + `module.nix`: version → 0.1.3                                                   | T2   | 5 min  |
| M8  | 1%   | CHANGELOG: `Unreleased` → `0.1.3 (2026-12-19)`; add v0.1.1 note per M6                        | T2   | 8 min  |
| M9  | 1%   | `nix flake check -L` green; commit release                                                    | T2   | 8 min  |
| M10 | 1%   | `git tag -a v0.1.3 -m …`; push with tags                                                      | T2   | 4 min  |
| M11 | 1%   | Re-confirm `lib.getExe` both packages post-bump                                               | T2   | 5 min  |
| M12 | 4%   | Choose the gate: flake check derivation vs CI step                                            | T3   | 10 min |
| M13 | 4%   | Implement docs-gates invocation (flake check derivation)                                      | T3   | 12 min |
| M14 | 4%   | Prove red: plant a stale claim, watch the gate fail, revert                                   | T3   | 10 min |
| M15 | 4%   | `go vet ./...` as a check derivation                                                          | T4   | 8 min  |
| M16 | 4%   | Add govulncheck step (or vulnix via buildflow parity) to CI                                   | T4   | 12 min |
| M17 | 4%   | Add `schedule:` weekly trigger to check.yml                                                   | T4   | 5 min  |
| M18 | 4%   | Watch first scheduled/gated CI run green                                                      | T4   | 8 min  |
| M19 | 20%  | Ask/apply Q1 default: warnings to zero; run golangci, save list                               | T5   | 12 min |
| M20 | 20%  | Fix mnd findings: name constants in main.go, estimate.go, policy.go                           | T5   | 12 min |
| M21 | 20%  | Fix mnd (cont.): wire/cmd/app constants                                                       | T5   | 12 min |
| M22 | 20%  | Fix wrapcheck: wrap flag.Parse / libinput.Open errors                                         | T5   | 10 min |
| M23 | 20%  | Fix err113: static sentinel errors in policy.ParseWindow/parseClock                           | T5   | 12 min |
| M24 | 20%  | Fix gocognit: extract the run() select loop into helpers                                      | T5   | 12 min |
| M25 | 20%  | Fix varnamelen + remaining names per the saved list                                           | T5   | 12 min |
| M26 | 20%  | Decide paralleltest policy: add t.Parallel() or nolint with reason                            | T5   | 10 min |
| M27 | 20%  | Re-run golangci to zero; commit                                                               | T5   | 8 min  |
| M28 | 20%  | Test: seat.Close error path (inject failing writer/seat)                                      | T6   | 12 min |
| M29 | 20%  | Test: output Flush error path                                                                 | T6   | 10 min |
| M30 | 20%  | Test: scanner error → failures channel                                                        | T6   | 10 min |
| M31 | 20%  | Test: emit-timer reset (`case <-emit`)                                                        | T6   | 10 min |
| M32 | 20%  | `go test -tags libinput ./cmd/... -cover`; update TODO row → delete                           | T6   | 8 min  |
| M33 | 20%  | Sketch single-source design: specialArgs `_module.args.version`                               | T7   | 12 min |
| M34 | 20%  | Implement: flake passes version into nixosModules eval                                        | T7   | 12 min |
| M35 | 20%  | module.nix drops its local `version` constant                                                 | T7   | 5 min  |
| M36 | 20%  | Prove the module-unit check still passes with the stub eval                                   | T7   | 10 min |
| M37 | 20%  | Update AGENTS.md trap: replace "bump both" with the single source                             | T7   | 5 min  |
| M38 | 20%  | Full flake check green; commit                                                                | T7   | 8 min  |
| M39 | 20%  | Run `buildflow`; collect findings                                                             | T8   | 12 min |
| M40 | 20%  | Apply format fixes (dprint) over markdown/nix/yaml                                            | T8   | 10 min |
| M41 | 20%  | Verify scratch/.tq ignore holds post-regeneration                                             | T8   | 5 min  |
| M42 | 20%  | `check-rows` + docs-gates after formatting (formatter-order canon)                            | T8   | 8 min  |
| M43 | 20%  | Decide Dependabot gomod: remove or keep-as-guardrail (1-line why)                             | T9   | 8 min  |
| M44 | 20%  | Merge/cross-link the two rotated-output TODO rows                                             | T9   | 5 min  |
| M45 | 20%  | FEATURES platforms row: state x86_64-only-checked truth                                       | T9   | 8 min  |
| M46 | 20%  | README Known limits ↔ FEATURES cross-links                                                    | T10  | 10 min |
| M47 | 20%  | README: document `--emit` (report-rate bound)                                                 | T10  | 8 min  |
| M48 | 20%  | README Development block: add the `go vet` line                                               | T10  | 4 min  |
| M49 | 20%  | README: add `style = "plush"` settings example                                                | T10  | 5 min  |
| M50 | 20%  | CONTRIBUTING: branch-protection / required-checks note                                        | T10  | 5 min  |
| M51 | 80%  | Design rotated-output transform (rotate dx/dy + clamp box)                                    | T11  | 12 min |
| M52 | 80%  | Implement transform in `internal/estimate`                                                    | T11  | 12 min |
| M53 | 80%  | Table-driven tests for 90/180/270/flip transforms                                             | T11  | 12 min |
| M54 | 80%  | Wire the compositor transform into the layout line (wire format)                              | T11  | 12 min |
| M55 | 80%  | flake check + delete the rotated-outputs TODO row                                             | T11  | 8 min  |
| M56 | 80%  | Set up second output (or Q3 answer: relabel rows hardware-blocked)                            | T12  | 12 min |
| M57 | 80%  | Exercise probe/fix on the second screen; capture journal                                      | T12  | 12 min |
| M58 | 80%  | Rotate one output; exercise estimate; record drift behavior                                   | T12  | 12 min |
| M59 | 80%  | Write findings into AGENTS.md design facts                                                    | T12  | 8 min  |
| M60 | 80%  | Re-run hole-probe latency measurement (armed enter/exit)                                      | T13  | 12 min |
| M61 | 80%  | Re-measure exit-after-move (~21 ms) and re-stamp AGENTS.md                                    | T13  | 10 min |
| M62 | 80%  | Re-derive Quickshell store path; update the 0.3.2 trap                                        | T13  | 8 min  |
| M63 | 80%  | Cross-ref latency facts from DOMAIN_LANGUAGE.md into AGENTS.md                                | T13  | 8 min  |
| M64 | 80%  | Name the QML constants: holdMs 60, fix throttle 12                                            | T14  | 10 min |
| M65 | 80%  | Comment each constant with its measured rationale                                             | T14  | 8 min  |
| M66 | 80%  | Manual smoke test after QML edit (`nix run .`)                                                | T14  | 8 min  |
| M67 | 80%  | Map both restart layers on paper (QML timer vs systemd unit)                                  | T15  | 10 min |
| M68 | 80%  | Reproduce a tracker crash loop; observe which layer fires                                     | T15  | 12 min |
| M69 | 80%  | Decide: keep both (document) or drop QML backoff                                              | T15  | 10 min |
| M70 | 80%  | Implement/document the decision; flake check                                                  | T15  | 8 min  |
| M71 | 80%  | Test parseOptions with `-seat seat1` (existing test covers it) — extend to libinput stub path | T16  | 10 min |
| M72 | 80%  | Size-override contract: note or test size ≠ 160 scaling vs px hole                            | T17  | 12 min |
| M73 | 80%  | Decide + write the contract into module.nix option descriptions                               | T17  | 10 min |
| M74 | 80%  | Build a scripted click probe (wtype/ydotool into the hole)                                    | T18  | 12 min |
| M75 | 80%  | Verify the click lands in the app below; verify warning window                                | T18  | 12 min |
| M76 | 80%  | Record a screencast with `block-out-from`; verify bow invisible                               | T19  | 12 min |
| M77 | 80%  | Screenshot still shows the bow; note the recipe in README                                     | T19  | 8 min  |
| M78 | 80%  | Capture 12-frame flutter clip; encode GIF/MP4 (HyperFrames or wf-recorder)                    | T20  | 12 min |
| M79 | 80%  | Optimize size/loop; add to README beside preview.png                                          | T20  | 12 min |
| M80 | 80%  | Write preview.png regeneration steps into AGENTS.md or artwork README                         | T21  | 8 min  |
| M81 | 80%  | `nix flake check --all-systems`; record aarch64 result                                        | T22  | 12 min |
| M82 | 80%  | State platform truth in FEATURES (or fix the failing system)                                  | T22  | 8 min  |
| M83 | 80%  | ROADMAP: refine absolute-pointer idea into acceptance criteria                                | T23  | 10 min |
| M84 | 80%  | ROADMAP: refine Home Manager module idea                                                      | T23  | 8 min  |
| M85 | 80%  | Add niri pointer-API watch note; sweep this plan into TODO_LIST                               | T23  | 12 min |
| M86 | 80%  | module-unit check: assert Restart, RestartSec, NoNewPrivileges                                | T24  | 12 min |
| M87 | 80%  | module-unit check: assert remaining hardening flags                                           | T24  | 10 min |
| M88 | 80%  | Four-runs case study paragraph in AGENTS.md                                                   | T24  | 8 min  |
| M89 | 80%  | Final gate run: flake check + docs-gates + go test; close out                                 | —    | 10 min |

Total: 89 micro-tasks ≈ 13 h (micro-tasks exclude the thinking the tiers need;
comprehensive estimates above remain the honest totals).

---

## Execution graph

```mermaid
flowchart TD
    Start([Plan approved]) --> T1

    subgraph P0["1% → 51% : prove the front door"]
        T1["T1 · CI green + install proven (40m)"]
        T2["T2 · Release 0.1.3 + tag + v0.1.1 decision (60m)"]
    end
    T1 --> T2

    subgraph Q["Owner answers gate tasks"]
        Q1["Q1 golangci: zero or accept?"]
        Q2["Q2 v0.1.1 tag?"]
        Q3["Q3 second monitor available?"]
    end
    Q1 -.->|gates| T5
    Q2 -.->|gates| T2
    Q3 -.->|gates| T12

    T2 --> T3
    T2 --> T4
    subgraph P1["4% → 64% : enforce truth forever"]
        T3["T3 · docs-gates into the gate (45m)"]
        T4["T4 · CI: vet + govulncheck + schedule (50m)"]
    end

    T3 --> P2
    T4 --> P2
    subgraph P2["20% → 80% : correctness batch (parallelizable)"]
        T5["T5 · golangci to zero (100m)"]
        T6["T6 · tracker error-path tests (60m)"]
        T7["T7 · version single-sourced (90m)"]
        T8["T8 · buildflow/dprint pass (30m)"]
        T9["T9 · hygiene decisions (30m)"]
        T10["T10 · README/docs polish (45m)"]
    end

    P2 --> P3
    subgraph P3["remaining 80% of items → last 20% : completeness (parallelizable)"]
        T11["T11 · rotated outputs (100m)"]
        T12["T12 · multi-monitor live (100m)"]
        T13["T13 · re-stamp live facts (60m)"]
        T14["T14 · QML constants (30m)"]
        T15["T15 · restart layers (90m)"]
        T16["T16 · -seat test (30m)"]
        T17["T17 · size contract (60m)"]
        T18["T18 · click probe (60m)"]
        T19["T19 · screencast verify (45m)"]
        T20["T20 · animated demo (100m)"]
        T21["T21 · preview regen doc (30m)"]
        T22["T22 · aarch64 (30m)"]
        T23["T23 · ROADMAP + harvest (60m)"]
        T24["T24 · module check + case study (60m)"]
    end

    P3 --> Done(["100% · re-run docs-health audit as the standing ritual"])
```

**Execution order:** 1% → 4% → 20% → 80%, tiers sequential, tasks inside
P2/P3 parallelizable. T7 lands before T2 ideally (one release carries the
single-sourced version); if Q2 is answered late, T2 splits into T2a (release
0.1.3) and T2b (tag policy note).

**Harvest:** the four tier-1%/4% tasks were added to `TODO_LIST.md` in this
session (the living source). The rest stays plan-side until each tier starts —
per the docs-health HARVEST rule, extras are routed when actioned, not dumped.
