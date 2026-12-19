# AGENTS.md

Collaboration rules for this repository.

## This file

`AGENTS.md` is uppercase and written in English. Keep it that way: any edit to this
file stays in English, and the filename stays uppercase.

## Frontend UI must dispatch experts

Any change to the frontend UI (`web/index.html` and its styles, interactions, copy) is
not a single-person edit. Dispatch these domain experts to take part:

- **UI Designer**: visuals, layout, design-language consistency.
- **Frontend Developer**: implementation, performance, responsive behaviour,
  accessibility.
- **Product Manager**: information architecture, user goal, whether the change actually
  solves the problem.
- **Acceptance reviewer** (Evidence Collector / UI Finish-Gate Reviewer): accept against
  the real artifact and call out generic, interchangeable UI.

Several may run in parallel, but each must return a checkable conclusion; "looks fine"
does not count. There is no size exemption: a one-line change to the UI still gets the
expert pass, because the failures that reach the user are rarely the big edits.

## Design goal: usable and easy

Every design element, design concept and design language targets one thing — being
usable and easy to use:

- State visible, predictable, undoable.
- Sensible defaults; never make the user remember parameters.
- Errors carry a reason and a next step, not just red text.
- Works at phone width.
- Reuse the existing design language (see [docs/DESIGN.md](docs/DESIGN.md)); do not invent
  a new palette.

## Verification

The frontend is `go:embed`, so a change is only visible after a **rebuild**; acceptance
is judged on the rebuilt page, never on the source.

<<<<<<< HEAD
=======
## Repositories and branches

- `origin` = elvuel/freefall-mgr, the public stable release channel.
- `priv` = elvuel/freefall-mgr-private, the experimental home. One working tree, two
  remotes; never two clones.
- Private `main` is the verified line; private `develop` is the experiment line; every
  feature branch is `F-<number>-<slug>` off develop. The public repo only ever receives
  promoted merges from develop, never a feature branch.
- Never rebase a pushed branch.

>>>>>>> origin/develop
## Feature points

Every experiment gets a unique number and a branch `F-<number>-<slug>`, and a entry in
`docs/EXPERIMENTS.md` with four fixed sections: 编号 / 目的 / 方法 / 结果与结论. Failed
experiments get a conclusion too, so they are not redone.

**The record is part of the change, not a follow-up.** Adding or adjusting a feature
point updates its EXPERIMENTS entry in the same commit; a promotion updates the 结果与
结论 line in the same commit as the public push. An entry that lags the code is a defect.

<<<<<<< HEAD
=======
## Syncing private to public

Promotion is human-invoked and then automatic. The human chooses the feature point;
from there `skills/promote/SKILL.md` runs to completion without further questions:
gates (build, probe, EXPERIMENTS entry), merge onto private develop, then merge onto
public develop with conflicts auto-resolved, rebuild, and push. `scripts/promote.sh`
is the same procedure as a script. Never rewrite public history; never push a feature
branch to public directly.

>>>>>>> origin/develop
## Other rules

- Rebuild after any `web/index.html` change; judge the rebuilt page.
- On macOS a client rebuild drops the TCC grants (per cdhash); re-grant and restart mgr.
- API keys live only in the user-dir profiles.json; scan history for secrets before
  pushing to priv.
- Bump the version and note it in EXPERIMENTS on every promotion.
- A public hotfix enters the experiment line by cherry-pick onto develop, never by
  rewriting develop history.