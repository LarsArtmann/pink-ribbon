# TODO List

> Short-term, actionable, bounded work items, each with the evidence that it is open.
> For long-term vision and unrefined ideas, use ROADMAP.md.

## Open

| Task                                                                                              | Status     | Effort | Evidence                                                                                                                                                                |
| ------------------------------------------------------------------------------------------------- | ---------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Explain the four runs of 2026-12-15 between 17:12 and 17:40 that logged state 1 but showed no bow | [watch]    | 1h     | `nix build .#pink-ribbon-cursor` launches showed nothing in three crops; every run after 17:59 rendered. Read the deployed unit's `tick` lines before changing anything |
| Support rotated outputs: map the estimate through the output transform                            | TODO       | 3h     | `tracker/internal/estimate` assumes identical axes; untested on a rotated screen                                                                                        |
| Read the pointer acceleration profile from the compositor instead of assuming `flat`              | [decision] | 2h     | niri's config carries the profile; the tracker integrates unaccelerated deltas only                                                                                     |
| A GitHub Actions workflow that runs `nix flake check` on every push                               | TODO       | 30min  | No workflow exists under `.github/workflows/`                                                                                                                           |
| Soften the fur outline of the `plush` style                                                       | TODO       | 1h     | `artwork/plush/svg.nix`: the edge reads slightly rough at 2x on a light background                                                                                      |

## Done

See `CHANGELOG.md`.
