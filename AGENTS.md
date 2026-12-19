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