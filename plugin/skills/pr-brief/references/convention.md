# The convention

pr-brief has six settings: `style`, `improve.previous`, `diagram.theme`, `diagram.format`, `diagram.layout` and `tickets.pattern`. `diagram.layout` has two more keys, `diagram.parts.process` and `diagram.parts.flows`, that work only when it is `custom`. Everything else on this page is fixed.
A rule changes only in a plugin release. The constants live in `internal/convention`.

| Rule | Value |
|---|---|
| PR title | Never changed. Not by `/pr-brief`, not by `improve`. |
| Description parts, in order | `## Brief`, `## Change map`, `## Review guide` |
| Brief | One paragraph, 5 sentences at most, conceptual. No file names. |
| Diagrams per PR | 3 at most. One per flow. The Before and after view is not one of them. |
| Layout | `diagram.layout`: `big-picture` (default: the Before and after view first, the flows folded under it), `code-first` (the flows visible, no process view) or `custom` (`diagram.parts.process` `on` or `off`, `diagram.parts.flows` `visible`, `folded` or `off`; both off is refused). The begin marker records the two parts as `process=` and `flows=`. A marker with neither means `off` and `visible`. When a config sets the layout, the marker must match it. `big-picture` also accepts the `code-first` layout, the fallback for a PR with no process of 3 steps. |
| Before and after view | 1 per PR, first in the Change map, under `### Before and after`. 9 steps and 14 edges per pane. 28 characters per label. At least 3 steps in the After pane. At least one step added, modified or removed. No cap on unchanged steps. Drawn by `pr-brief diagram --process` from a process file. The hidden `<!-- pr-brief:process ... -->` comment above the chart is the truth: the gate draws the chart from it and compares exactly. Under it, a Legend line and a `Step \| Before \| After` table with one row for each changed step. |
| Flows fold | With `flows=folded`, every `### Flow` part sits in one `<details>` inside the Change map, closed before `## Review guide`, with a blank line after `</summary>`. `assemble` writes it. |
| Nodes per diagram | 9 at most, context nodes included |
| Edges per diagram | 14 at most |
| Label length | 28 characters at most |
| Context (grey) nodes per diagram | 2 at most |
| Diagram skeleton | `graph LR`, subgraphs `Input`, `Functions`, `Output`, in that order |
| Diagram style | Produced by `pr-brief diagram` from the theme. The gate recomputes it and compares exactly. Never written by hand. |
| Themes | `github-dark` (default), `github-light`, `dracula`, `alucard`, or a custom JSON file. The theme is the `diagram.theme` setting. |
| Custom theme | Hex colours only. Text needs a contrast ratio of 4.5:1 against the background and the node fill. A repo's theme file must be inside the repo. |
| Diagram format | `auto` (default), `mermaid` or `ascii`, the `diagram.format` setting. `auto` draws `ascii` on Azure DevOps and `mermaid` on GitHub and GitLab. A plain-text diagram is boxes joined by arrows in a `text` fence, 78 characters wide at most, under a hidden flow comment that `pr-brief diagram` prints. The model draws it from the spec. The gate checks the boxes against the comment (one box per node, exact text, no extra box), the width and the Legend. It does not check the lines. A theme styles Mermaid only. |
| Layout links | `F? ~~~ O?` from the deepest function to each output. Added by the tool. They do not count as edges. |
| Input and Output nodes | Show the full word and the number: `Input 1`, `Output 1`. A References table explains each. |
| Function labels | The name only. Never `(` or `)`. |
| Legend | One line of text directly under each diagram, naming each colour the diagram uses. Printed by `pr-brief diagram`. |
| Mermaid keywords | `graph` only. Never `flowchart`. No `click` or link you write: only the one `pr-brief diagram` puts on a Functions box. |
| Version stamp | `assemble` writes `<!-- pr-brief:tool v<version> -->` as the last line of the block. A gate older than the stamp does not know the rules that wrote the description, so it reports its findings as warnings, and the length limit still fails. CI runs the current gate and decides. |
| Small PR | 3 code files or fewer: no diagram. Write `<!-- pr-brief:no-diagram: <reason> -->`. |
| Config-only PR | No diagram. Same marker. |
| Tickets | Every ticket of the old description and the branch name stays, in one visible `**Tickets:**` line above the begin marker. A rewrite never drops one. `pr-brief body improve` and `pr-brief tickets` write it. What counts as a ticket comes from the `tickets.pattern` setting. By default that is any Jira or Linear style key such as `ABC-123`. Jira and Linear links are always read. |
| Read these first | 1 to 7 rows, ranked by risk. Each file is a link to the file in the PR, which follows the latest commit. A link never names a commit, a range of commits or an iteration. `pr-brief links` writes them. |
| Description length | 65,536 characters at most on GitHub. 4,000 characters at most on Azure DevOps. GitLab uses the GitHub limit until its own is checked. Counted in characters. |
| Prose with style `ste` or `ste+iceberg` | Zero hard STE100 violations |
| Cold-reader check, every style | greenhorn (`/greenhorn:test`) finds where a newcomer would get lost in the Brief and the What-changed bullets. The gate does not check it |
| iceberg flags | `--no-em-dash --no-weakeners --strip-ai-commentary` |
| Gate | Always on. It always blocks. |
| Writing to a PR | Always ask first. Show a before/after diff. |
| Opt out for one PR | A visible line: `> pr-brief skipped: <reason>` |

## Markers

```
<!-- pr-brief:begin v1 style=ste+iceberg theme=github-dark -->
...the description...
<!-- pr-brief:end -->

<!-- pr-brief:previous v1 saved=2026-10-05T14:02Z
...the earlier human description, with every "--" written as "-&#45;"...
pr-brief:previous:end -->
```

The begin marker names the style and the theme the description was written with. It may also name `format=ascii`, and the two
parts of the Change map: `process=on|off` and `flows=visible|folded|off`, in that order after the theme. A marker with neither
part means `process=off flows=visible`, which is how every description looked before the parts existed. The theme is a built-in
name, or `custom:<8 hex>` for a theme file. When a config names a theme, the gate uses the config's, and
the marker cannot weaken it.

The earlier description, when it was not written by pr-brief, follows the end marker in one of two blocks:

- `improve.previous: fold` (the default) writes a collapsed section. The text stays readable, and a marker
  inside it is escaped so it cannot forge one:

  ```
  <details>
  <summary>Previous description</summary>
  <!-- pr-brief:fold v1 saved=2026-10-05T14:02Z -->

  ...the earlier human description...
  <!-- pr-brief:fold:end -->
  </details>
  ```
- `improve.previous: comment` writes the hidden `previous` block shown above.

`drop` writes neither. The gate ignores the fold: a skip line inside it does not skip the check. The fold keeps the earlier text as it was, so an unclosed code fence in that text also swallows the fold's closing lines in the rendered PR. The new description above it is not affected. If there is no room under the host's length limit, the fold is left out and `body improve` says so; the local backup holds the text.

A description may end with a visible signature, on the line before the end marker:
`<sub>Written with [pr-brief](https://github.com/gagoar/pr-brief) v0.10.0</sub>`. It is opt-in: the skill
writes it only when the user asks (`/pr-brief sign`), and the gate never requires it. The gate does not
treat it as prose.

A description may be quiet: the Brief stays visible, and the Change map and the Review guide sit in a collapsed
`<details>` element inside the markers, between the Brief and the `## Change map` heading. The gate reads the same
sections as always, and the Brief ends where the fold starts. Under the `quiet` rule it checks two things: the
fold closes with `</details>` on the last line before the end marker, and a blank line follows `</summary>`
(without it the host shows the Markdown inside as plain text). It is opt-in (`/pr-brief quiet`) and the gate never
requires it. Azure DevOps may not collapse `<details>` in a PR description: check the PR there.

## What counts as noise

Tests, docs, generated files, lockfiles and binaries never become diagram nodes. The Review guide
reports them as counts: `tests: N · docs: N · generated: N`.

## Risk

A file or function is risky when its path matches auth, secret, credential, password, IAM, RBAC,
key vault, network, firewall, migration, `.proto`, OpenAPI or controllers, or when it changes more
than 300 lines, or when the added code touches locks, transactions, retries, timeouts, crypto or
permissions. Words inside strings and comments do not count.
