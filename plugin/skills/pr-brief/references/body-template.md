# The description template

The PR title is never touched. Only the description changes.

````
**Tickets:** Closes ENG-45 · [ABC-123](https://acme.atlassian.net/browse/ABC-123)

<!-- pr-brief:begin v1 style=ste+iceberg theme=github-dark -->
## Brief
One paragraph, 3 to 5 sentences. Conceptual: the problem or capability, what the system does
differently now, and the effect. No file names. No implementation detail.

## Change map
### Flow 1: Input 1 -> <what the flow does>
<the output of `pr-brief diagram`: the ```mermaid fence, then the Legend line>
| Ref | What | Detail |
|---|---|---|
| Input 1 | ... | ... |
| Output 1 | ... | ... |

### Flow 2: Input 2 -> <what the flow does>
<the output of `pr-brief diagram`: the ```mermaid fence, then the Legend line>
| Ref | What | Detail |
|---|---|---|
| Input 2 | ... | ... |
| Output 1 | see Flow 1 | |

## Review guide
**Size**: 20 files changed, 8 of them tests (40%)

**What changed**:
- `InviteCommand.Handle`: what it does now.
- `CodeGenerator.Next`: what it does now.

**Read these first**
| File | Why it is delicate | What to check |
|---|---|---|
| `src/Invite/CodeGenerator.cs:42` | It makes the secret code. | Check the random source. |

**Review order**: Start at `InviteCommand.Handle`, then follow the arrows in Flow 1.
<details><summary>Other changed files (14) · tests: 6 · docs: 1 · generated: 0</summary>

- `src/Invite/InviteRequest.cs`
- `src/Invite/InviteResponse.cs`

</details>
<!-- pr-brief:end -->
````

## Rules

- **Brief**: no code spans with paths, no bullets, one paragraph.
- **What changed**: group by flow, in diagram order. One bullet per Functions node, using the node's
  label. Flows with no diagram are listed by name. Folded nodes (`+N more`) list their members.
- **Read these first**: take the top rows of `filesRanked` (at most 7). Read the file, then write why
  it is delicate and one concrete thing to check. A row with no reason you can state is not delicate:
  drop it. The table must keep at least 1 row. Write each file as `path:line` in code font, with the `line` of its `filesRanked` row. `pr-brief links`
  turns it into a link to the file in the PR (step 7 of the skill), and the gate requires the link.
- **Size**: one visible line from the report's `size`, before **What changed**: the number of files and how many
  are tests, as a percent. It tells a reviewer that a long file list is mostly tests. Leave it out when no file
  is a test. The gate does not check it.
- **Review order**: one line. Name the first thing to read.
- **Other changed files**: everything else, grouped by folder, plus the counts of tests, docs and
  generated files (`noiseCounts`).
- **Before and after, and the flows fold**: see `process.md`. The begin marker then ends with `process=on flows=folded`.
- **Plain-text diagrams**: when `diagram.format` is `ascii` (or `auto` on Azure DevOps), the begin marker is
  `<!-- pr-brief:begin v1 style=ste+iceberg theme=github-dark format=ascii -->`, and each flow is the hidden flow
  comment, a `text` fence holding your drawing, and the Legend that `pr-brief diagram --format ascii` prints, in place
  of the `mermaid` fence. The heading, the References table and
  every other rule are unchanged.
- **No diagram**: replace the whole Change map body with the marker
  `<!-- pr-brief:no-diagram: <reason> -->` and, under it, one visible sentence for the reader, because
  the marker is a hidden comment: `No diagram: this PR changes N code files, 3 or fewer.` (small PR) or
  `No diagram: this PR changes no code files.` (config-only). Use both for 3 code files or fewer
  (`smallPR`) and for config-only PRs (`configOnly`). Still write What changed and Read these first.
  For a dependency bump, put a table of old and new versions under What changed.
- **Repo PR template**: put its headings after `<!-- pr-brief:end -->`. Fill them from the past
  writing where it answers them. Leave the rest empty. The gate ignores them.
- **Past writing**: with `improve.previous: fold` (the default), `pr-brief body improve` appends the
  collapsed `pr-brief:fold` block; with `comment`, the hidden `pr-brief:previous` block. Text that
  pr-brief wrote is never kept. Never write either block by hand.
- **Signature** (optional): only when the user asks (`/pr-brief sign`). One line just before
  `<!-- pr-brief:end -->`: `<sub>Written with [pr-brief](https://github.com/gagoar/pr-brief) v<version></sub>`.
  The gate does not require it.
- **Skip**: a line `> pr-brief skipped: <reason>` replaces the whole pr-brief description.
