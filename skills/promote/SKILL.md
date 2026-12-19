---
name: promote
description: Apply one selected feature point (F-<number>) from this private repo to the public freefall-mgr repo, auto-resolving conflicts and finishing the revision on public.
---

# promote

Harness-neutral: plain instructions any agent or harness can read and run. Invoked by a
human choosing a feature point; once invoked it runs to completion without further
questions.

Given a feature number `F-<n>`:

1. Confirm branch `F-<n>-<slug>` exists locally and `docs/EXPERIMENTS.md` has its entry.
2. Gates before touching public: `go build .` passes and `.probe` passes.
3. On the private repo, `git checkout develop` and `git merge --no-ff F-<n>-<slug>`.
4. Push develop to `priv`.
5. Apply to public: fetch `origin`, checkout a temp branch off `origin/develop`,
   `git merge --no-ff` the feature branch (or cherry-pick its commits), auto-resolving
   every conflict — never stop to ask.
6. Re-run the gates on the merged result; rebuild (`go build`) since web is go:embed.
7. Commit the merge on the public temp branch and push it to `origin/develop`.
8. Report: commits moved, conflicts resolved, gate results, and the public ref.

Never rewrite public history; never rebase a pushed branch; never push a feature branch
to public directly — only the merged develop line.