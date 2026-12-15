---
name: pr-description
description: Use whenever you open, edit or finish a pull request in the pr-brief repo, or when the user says the PR description is poor or thin. A PR here must show what it introduces: a brief, the changed flows, and a Before and after view when it changes a process. Never leave a feature PR with a plain bullet list or a skip line.
---

# PR descriptions in this repo

pr-brief exists to give every PR a description a reviewer can read at once. A PR to this repo that does not do that is a bug. Write the description with the repo's own tool, from your working tree.

## Rules

- Never use `> pr-brief skipped:` on a PR that changes `cmd/`, `internal/`, `schema/`, `plugin/skills/` or `action.yml`. The skip line is for a release PR (a version bump only).
- Never open a PR with a hand-written bullet list as the whole description. A feature PR shows: the Brief, one flow for each changed path, a Read-these-first table, and, when the change alters a process of 3 steps or more, the Before and after view.
- A new CLI behavior, a new setting or a new rule gets a visible example in the description: the command and its output, or the chart it draws. Say what a user sees that they did not see before.
- State the risks a reviewer must weigh: a changed default, a rule an older gate rejects, anything not checked on a live host.

## Steps

1. Build the binary from your tree. The installed one may be older than your change:

   ```bash
   go build -buildvcs=false -o /tmp/prb ./cmd/pr-brief
   PRB=/tmp/prb
   ```

2. Read the shape against the remote base: `"$PRB" shape --base origin/main` (local `main` can be old). It is a regex draft. Check each flow against the code, and fix the labels, edges and outputs. For a large PR write the flow files by hand, with `file` and `line` on each node, so each box links to its function.
3. Follow `plugin/skills/pr-brief/SKILL.md` for the rest: the Brief, the flows with `{{diagram FILE}}`, the Review guide, the prose style (`"$PRB" lint`), then `"$PRB" assemble --body draft.md --pr <n> --no-tickets`.
4. If the PR changes a process (the steps of writing a description, a CI job, a request path), also draw the Before and after view: write `process.json` and run `"$PRB" diagram --process process.json`. Read `plugin/skills/pr-brief/references/process.md`.
5. Run `"$PRB" gate --file final.md`. Fix each finding. Do not edit the gate to pass.
6. Write it to the PR with `gh pr edit <n> --body-file final.md` (pin the account first: `GH_TOKEN=$(gh auth token --user gagoar)`). Then run `gh pr checks <n>` and read the `description` check.

## The bootstrap trap

The `description` check runs the last **released** gate: it checks out the base commit and runs `uses: ./` from there. A rule or marker that this PR adds fails that check until a release ships it. For example, a begin marker with `process=on` is read as broken markers.

So, in a PR that adds a marker or a rule:

- Write the pr-brief block in the layout the released gate accepts.
- Put the new view after `<!-- pr-brief:end -->`, as its own section, drawn by your fresh binary. Say in one sentence why it sits there. The released gate ignores text after the end marker.
- Check the description with your fresh binary, and wait for the `description` check to pass with the released one. Both must pass.

Never work around a failing check with the skip line.

## Before you say it is done

- The description opens with a Brief a stranger can follow, and shows the new thing: a chart, a command with its output, or both.
- `"$PRB" gate --file final.md` exits 0, and `gh pr checks <n>` shows `description` green.
- The docs list in `AGENTS.md` is done in the same PR (the pages that describe the behavior), and the version is not bumped.
