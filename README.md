<p align="center"><img src="docs/assets/icon.svg" alt="pr-brief icon" width="96" height="96"></p>

<h1 align="center">pr-brief</h1>

<p align="center"><b>PR descriptions a reviewer can read: a brief, a flow diagram, a reading order.</b></p>

<p align="center">
  <a href="https://github.com/gagoar/pr-brief/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/gagoar/pr-brief/actions/workflows/ci.yml/badge.svg"></a>
  <a href="https://github.com/gagoar/pr-brief/releases"><img alt="Release" src="https://img.shields.io/github/v/release/gagoar/pr-brief?color=D97757"></a>
  <img alt="License: MIT" src="https://img.shields.io/github/license/gagoar/pr-brief?color=788C5D">
</p>

<p align="center">
  <a href="https://gagoar.github.io/pr-brief/"><b>Website</b></a> ·
  <a href="#install">Install</a> ·
  <a href="https://gagoar.github.io/pr-brief/convention.html">Convention over configuration</a> ·
  <a href="https://gagoar.github.io/pr-brief/themes.html">Themes</a> ·
  <a href="https://gagoar.github.io/pr-brief/gate.html">The gate</a>
</p>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/hero-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/hero-light.png">
  <img alt="Before: a one-line PR description over 34 changed files. After: a brief, an Input to Functions to Output diagram, and a ranked read-these-first table." src="docs/assets/hero-light.png" width="880">
</picture>

Large pull requests are hard to review because nobody knows where to start. pr-brief writes the description for you, and a gate keeps every PR that way. It is a skill for Claude Code and Codex, a GitHub Action and a Go CLI. The PR title is never touched. Only the description changes.

## Install

### Requirements

pr-brief calls two other plugins. **Installing pr-brief from the gago-plugins marketplace installs both for you**: it declares them as dependencies. If one is missing anyway, for example because you copied the skill by hand, the skill stops and tells you what to install. It never switches style on its own.

| Needs | What it is | Install | Required by style |
|---|---|---|---|
| [unmistakable](https://github.com/gagoar/unmistakable) | A plugin: the ASD-STE100 writing rules (the skill `unmistakable:asd-ste100`) and the `ste-lint` linter | `/plugin marketplace add gagoar/gago-plugins`, then `/plugin install unmistakable@gago-plugins` | `ste`, `ste+iceberg` (the default) |
| greenhorn | A plugin: the cold-reader check (`/greenhorn:test`). `/pr-brief` uses it to find where a newcomer would get lost in the Brief and the What-changed bullets | `/plugin marketplace add gagoar/gago-plugins`, then `/plugin install greenhorn@gago-plugins` | every style |
| iceberg | A plugin: the Hemingway-style editor (`iceberg:edit`) | `/plugin marketplace add gagoar/gago-plugins`, then `/plugin install iceberg@gago-plugins` | `iceberg`, `ste+iceberg` (the default) |

To need only one of them, change the style: `/pr-brief config style iceberg` needs only iceberg, and `ste` needs only unmistakable. The CI check and the CLI need neither.

### The plugin

```
/plugin marketplace add gagoar/gago-plugins
/plugin install pr-brief@gago-plugins
```

Or straight from this repo: `/plugin marketplace add gagoar/pr-brief`, then `/plugin install pr-brief@pr-brief`.

The repository holds no compiled binary. On first use the launcher `plugin/skills/pr-brief/scripts/pr-brief` (shim: `plugin/bin/pr-brief`) downloads the binary for your machine from this repo's GitHub release for the plugin's version, checks it against the release's `SHA256SUMS` (and, with a logged-in `gh`, its build attestation), and keeps it in `~/.cache/pr-brief/`. That download is the only network use. The binary itself makes none. To build your own instead, run `./build.sh`: a binary next to the launcher wins, and `PR_BRIEF_BIN` overrides both.

Then, on any branch, run `/pr-brief`. To rewrite a PR that exists, run `/pr-brief improve 123`. It saves the old description first and asks before it writes.

### Optional: block a bad description on your machine

The plugin runs the gate when you run `/pr-brief`, and CI runs it on every PR. A hand-typed `gh pr create` is not blocked on your machine unless you turn the hook on. The plugin cannot ship it for you, because the plugin directory refuses a command hook declared by a plugin. You turn it on once, yourself. The shortest way is `/pr-brief hook`: it asks where, installs and tells you to restart. [Turn on the hook](https://gagoar.github.io/pr-brief/hook.html) has the same steps on the site, with Windows notes. The manual way:

1. Open Claude Code in any repository where the plugin is installed.
2. At the prompt, run `! pr-brief hook install --scope user`. The `!` runs the command in your session. You can also ask Claude to run it.
3. Restart the session. Claude Code reads `settings.json` when a session starts.

Where to run it: inside a Claude Code session. The plugin puts its `bin/` folder on the shell path of the session, so `pr-brief` resolves there. In a plain terminal `pr-brief` is not on your PATH. Use the full path of the launcher instead, `~/.claude/plugins/cache/<marketplace>/pr-brief/<version>/bin/pr-brief`, or put a binary from the [releases page](https://github.com/gagoar/pr-brief/releases) on your PATH.

`--scope user` writes `~/.claude/settings.json` and covers every repository. `--scope repo`, run inside a repository, writes `.claude/settings.json` there. The entry finds the newest installed version when it runs, so a plugin update needs no change. An entry from an older install names one version: `pr-brief hook check` says whether it is out of date, and `pr-brief hook install --scope user` replaces it. `pr-brief hook remove --scope user` takes it out.

### Codex and other agent tools

The skill follows the open [Agent Skills](https://agentskills.io) format, so tools other than Claude Code can load it. pr-brief has been run on Claude Code and on Codex. Other tools read the same folder but are untested.

- **Codex:** `codex plugin marketplace add gagoar/pr-brief`, then `codex plugin add pr-brief@pr-brief`. Run `$pr-brief` on a branch. Codex reads this repo's existing plugin files, so no second manifest exists. Tested with Codex 0.167.
- **Other tools that read `.agents/skills/`** (Gemini CLI, Cursor, GitHub Copilot, opencode): untested. They should find the skill. Run `npx skills add gagoar/pr-brief --skill pr-brief`, or copy `plugin/skills/pr-brief` to `~/.agents/skills/pr-brief`. The skill carries its own launcher, so the copy needs nothing else from this repo. It downloads the binary on first use, as above.
- **Style skills on Codex:** the plugin dependencies above are a Claude Code feature, so install the three yourself: `codex plugin marketplace add gagoar/gago-plugins`, then `codex plugin add iceberg@gago-plugins` and `codex plugin add greenhorn@gago-plugins`. For unmistakable, use its own marketplace: `codex plugin marketplace add gagoar/unmistakable`, then `codex plugin add unmistakable@unmistakable`. If a skill the style needs is missing, `/pr-brief` stops and says which one.
- **Subagents:** a tool without subagents does the flow-reading step itself, one flow at a time, from `references/cluster.md`.

The CI rewrite job still uses the Claude Code GitHub Action. The gate and the CLI need no AI tool.

## What you get

1. **Brief.** One paragraph. What the system does differently now, and the effect. No file names.
2. **Change map.** First a **Before and after** view of the whole process the PR changes (a pipeline, a job, a request path), then, in a collapsed block under it, one Input → Functions → Output diagram for each flow. [Before and after](#before-and-after) says more, and how to turn it off. Each flow is drawn by the tool in a theme. The Input and Output boxes show the word and a number (`Input 1`, `Output 1`); a References table explains them, so the diagram stays small. Function boxes show names only, with no parentheses. A Legend line directly under the diagram names every colour it uses, in one row. On GitHub, each Functions box is a link: click it to open its function, in the PR diff for a changed function and on the branch for an unchanged one. The link follows the PR, never a commit. Azure DevOps and GitLab diagrams have no links.
3. **Review guide.** What changed, a ranked table of the files that carry logic and risk, and where to start reading. Each file in that table is a link to its diff in the PR, at the changed block on GitHub. A `Size` line says how many of the changed files are tests, so a long file list does not look worse than it is.

A rewrite never loses a **Jira or Linear ticket**. `/pr-brief improve` reads every ticket in the old description (links, bare keys such as `ABC-123`, and words such as `Closes ENG-45`) and in the branch name, and keeps them in a `**Tickets:**` line above the markers. It refuses to write if one would be lost. For a new PR, `pr-brief tickets` does the same from the branch name. The gate warns when a ticket in the branch name is missing from the description. What counts as a ticket is the `tickets.pattern` setting. The default is a guess at keys such as `ABC-123`. It can match a word such as `lodash-4`, so name your projects: `pr-brief config set tickets.pattern "(PAY|OPS|ENG)-[0-9]+" --scope repo`. The pattern may also match Azure DevOps work items (`AB#[0-9]+`) or GitHub issues (`#[0-9]+`).

```mermaid
%%{init: {"theme":"base","flowchart":{"curve":"step","nodeSpacing":28,"rankSpacing":48,"diagramPadding":40},"themeVariables":{"darkMode":true,"background":"#0d1117","fontFamily":"Inter, Helvetica, Arial","fontSize":"13px","dropShadow":"none","primaryColor":"#14181e","primaryTextColor":"#e6edf3","primaryBorderColor":"#383d43","nodeTextColor":"#e6edf3","textColor":"#e6edf3","mainBkg":"#14181e","nodeBorder":"#383d43","lineColor":"#3d444d","clusterBkg":"#0d1117","clusterBorder":"#383d43","titleColor":"#9198a1","edgeLabelBackground":"#0d1117"}}}%%
graph LR
  subgraph IN["Input"]
    I1(["Input 1"])
  end
  subgraph FN["Functions"]
    F1["InviteCommand.Handle"]:::added
    F2["!CodeGenerator.Next"]:::riskadded
    F3["UserQuery.Get"]:::context
  end
  subgraph OUT["Output"]
    O1[("Output 1")]
    O2>"Output 2"]
  end
  I1 ==> F1
  F1 ==> F2
  F1 --> F3
  F1 ==> O1
  F1 ==> O2
  F2 ~~~ O1
  F2 ~~~ O2
  classDef default fill:#14181e,stroke:#383d43,stroke-width:0.75px,color:#e6edf3,font-weight:500
  classDef added fill:#12221d,stroke:#3fb950,stroke-width:1px,color:#e6edf3,font-weight:500
  classDef modified fill:#211f18,stroke:#d29922,stroke-width:1px,color:#e6edf3,font-weight:500
  classDef removed fill:#24171c,stroke:#f85149,stroke-width:1px,stroke-dasharray:4 4,color:#e6edf3,font-weight:500
  classDef context fill:#14181e,stroke:#383d43,stroke-width:0.75px,color:#9198a1,font-weight:500
  classDef risk fill:#14181e,stroke:#f85149,stroke-width:2px,color:#e6edf3,font-weight:500
  classDef riskadded fill:#12221d,stroke:#f85149,stroke-width:2px,color:#e6edf3,font-weight:500
  classDef zone fill:#0d1117,stroke:#383d43,stroke-width:1px,color:#9198a1,font-weight:600,font-size:12px
  class IN,FN,OUT zone
  linkStyle 2 stroke:#3d444d,stroke-width:1px
  linkStyle 0,1,3,4 stroke:#3d444d,stroke-width:2px
```

**Legend:** 🟩 added · ⬜ unchanged context · 🔴 risk (! and a thick red border)

Green is added, amber is modified, a dashed red border is removed, grey is context, and a thick red border marks risk. The diagram text, style included, comes from `pr-brief diagram`. The gate recomputes it, so a hand-edited colour fails.

## How it works

```mermaid
graph LR
  A["/pr-brief"] --> B["pr-brief shape"]
  B --> C["a reader agent for each flow"]
  C --> D["pr-brief diagram"]
  D --> H["cold-reader check: greenhorn"]
  H --> E["prose style: ASD-STE100, iceberg"]
  E --> F["pr-brief gate"]
  F --> G["gh pr create / edit"]
```

`shape` reads the git diff, finds the changed functions, entry points and outputs, follows the call graph, and builds the flows. A reader agent checks each flow against the code. `diagram` draws it. A cold reader (greenhorn) finds where a newcomer would get lost in the Brief and the bullets, and the gaps are fixed from the code. The prose is edited by the style you chose and linted. The gate checks the whole description. Then the PR is created or updated, after you confirm.

## Themes

Four are built in. `github-dark` is the default. The style follows [beautiful-mermaid](https://github.com/lukilabs/beautiful-mermaid) (MIT, Craft Docs). `alucard` is Dracula's official light theme. Every theme below is the tool's own output.

<details>
<summary><b>github-dark</b> (default)</summary>

```mermaid
%%{init: {"theme":"base","flowchart":{"curve":"step","nodeSpacing":28,"rankSpacing":48,"diagramPadding":40},"themeVariables":{"darkMode":true,"background":"#0d1117","fontFamily":"Inter, Helvetica, Arial","fontSize":"13px","dropShadow":"none","primaryColor":"#14181e","primaryTextColor":"#e6edf3","primaryBorderColor":"#383d43","nodeTextColor":"#e6edf3","textColor":"#e6edf3","mainBkg":"#14181e","nodeBorder":"#383d43","lineColor":"#3d444d","clusterBkg":"#0d1117","clusterBorder":"#383d43","titleColor":"#9198a1","edgeLabelBackground":"#0d1117"}}}%%
graph LR
  subgraph IN["Input"]
    I1(["Input 1"])
  end
  subgraph FN["Functions"]
    F1["handleInvite"]:::added
    F2["checkQuota"]:::modified
    F3["sendLegacyMail"]:::removed
    F4["UserQuery.Get"]:::context
    F5["!CodeGenerator.Next"]:::risk
    F6["!saveInvite"]:::riskadded
  end
  subgraph OUT["Output"]
    O1[("Output 1")]
    O2>"Output 2"]
  end
  I1 ==> F1
  F1 --> F2
  F1 --> F4
  F2 --> F5
  F1 ==> F6
  F1 -.-> F3
  F6 ==> O1
  F6 ==> O2
  F5 ~~~ O1
  F5 ~~~ O2
  classDef default fill:#14181e,stroke:#383d43,stroke-width:0.75px,color:#e6edf3,font-weight:500
  classDef added fill:#12221d,stroke:#3fb950,stroke-width:1px,color:#e6edf3,font-weight:500
  classDef modified fill:#211f18,stroke:#d29922,stroke-width:1px,color:#e6edf3,font-weight:500
  classDef removed fill:#24171c,stroke:#f85149,stroke-width:1px,stroke-dasharray:4 4,color:#e6edf3,font-weight:500
  classDef context fill:#14181e,stroke:#383d43,stroke-width:0.75px,color:#9198a1,font-weight:500
  classDef risk fill:#14181e,stroke:#f85149,stroke-width:2px,color:#e6edf3,font-weight:500
  classDef riskadded fill:#12221d,stroke:#f85149,stroke-width:2px,color:#e6edf3,font-weight:500
  classDef zone fill:#0d1117,stroke:#383d43,stroke-width:1px,color:#9198a1,font-weight:600,font-size:12px
  class IN,FN,OUT zone
  linkStyle 1,2,3 stroke:#3d444d,stroke-width:1px
  linkStyle 0,4,6,7 stroke:#3d444d,stroke-width:2px
  linkStyle 5 stroke:#3d444d,stroke-width:1px,stroke-dasharray:4 4
```

</details>

<details>
<summary><b>github-light</b></summary>

```mermaid
%%{init: {"theme":"base","flowchart":{"curve":"step","nodeSpacing":28,"rankSpacing":48,"diagramPadding":40},"themeVariables":{"darkMode":false,"background":"#ffffff","fontFamily":"Inter, Helvetica, Arial","fontSize":"13px","dropShadow":"none","primaryColor":"#f8f8f9","primaryTextColor":"#1f2328","primaryBorderColor":"#d2d3d4","nodeTextColor":"#1f2328","textColor":"#1f2328","mainBkg":"#f8f8f9","nodeBorder":"#d2d3d4","lineColor":"#d1d9e0","clusterBkg":"#ffffff","clusterBorder":"#d2d3d4","titleColor":"#59636e","edgeLabelBackground":"#ffffff"}}}%%
graph LR
  subgraph IN["Input"]
    I1(["Input 1"])
  end
  subgraph FN["Functions"]
    F1["handleInvite"]:::added
    F2["checkQuota"]:::modified
    F3["sendLegacyMail"]:::removed
    F4["UserQuery.Get"]:::context
    F5["!CodeGenerator.Next"]:::risk
    F6["!saveInvite"]:::riskadded
  end
  subgraph OUT["Output"]
    O1[("Output 1")]
    O2>"Output 2"]
  end
  I1 ==> F1
  F1 --> F2
  F1 --> F4
  F2 --> F5
  F1 ==> F6
  F1 -.-> F3
  F6 ==> O1
  F6 ==> O2
  F5 ~~~ O1
  F5 ~~~ O2
  classDef default fill:#f8f8f9,stroke:#d2d3d4,stroke-width:0.75px,color:#1f2328,font-weight:500
  classDef added fill:#e8f2eb,stroke:#1a7f37,stroke-width:1px,color:#1f2328,font-weight:500
  classDef modified fill:#f5f0e6,stroke:#9a6700,stroke-width:1px,color:#1f2328,font-weight:500
  classDef removed fill:#fae9ea,stroke:#cf222e,stroke-width:1px,stroke-dasharray:4 4,color:#1f2328,font-weight:500
  classDef context fill:#f8f8f9,stroke:#d2d3d4,stroke-width:0.75px,color:#59636e,font-weight:500
  classDef risk fill:#f8f8f9,stroke:#cf222e,stroke-width:2px,color:#1f2328,font-weight:500
  classDef riskadded fill:#e8f2eb,stroke:#cf222e,stroke-width:2px,color:#1f2328,font-weight:500
  classDef zone fill:#ffffff,stroke:#d2d3d4,stroke-width:1px,color:#59636e,font-weight:600,font-size:12px
  class IN,FN,OUT zone
  linkStyle 1,2,3 stroke:#d1d9e0,stroke-width:1px
  linkStyle 0,4,6,7 stroke:#d1d9e0,stroke-width:2px
  linkStyle 5 stroke:#d1d9e0,stroke-width:1px,stroke-dasharray:4 4
```

</details>

<details>
<summary><b>dracula</b></summary>

```mermaid
%%{init: {"theme":"base","flowchart":{"curve":"step","nodeSpacing":28,"rankSpacing":48,"diagramPadding":40},"themeVariables":{"darkMode":true,"background":"#282a36","fontFamily":"Inter, Helvetica, Arial","fontSize":"13px","dropShadow":"none","primaryColor":"#2e303c","primaryTextColor":"#f8f8f2","primaryBorderColor":"#52535c","nodeTextColor":"#f8f8f2","textColor":"#f8f8f2","mainBkg":"#2e303c","nodeBorder":"#52535c","lineColor":"#6272a4","clusterBkg":"#282a36","clusterBorder":"#52535c","titleColor":"#6272a4","edgeLabelBackground":"#282a36"}}}%%
graph LR
  subgraph IN["Input"]
    I1(["Input 1"])
  end
  subgraph FN["Functions"]
    F1["handleInvite"]:::added
    F2["checkQuota"]:::modified
    F3["sendLegacyMail"]:::removed
    F4["UserQuery.Get"]:::context
    F5["!CodeGenerator.Next"]:::risk
    F6["!saveInvite"]:::riskadded
  end
  subgraph OUT["Output"]
    O1[("Output 1")]
    O2>"Output 2"]
  end
  I1 ==> F1
  F1 --> F2
  F1 --> F4
  F2 --> F5
  F1 ==> F6
  F1 -.-> F3
  F6 ==> O1
  F6 ==> O2
  F5 ~~~ O1
  F5 ~~~ O2
  classDef default fill:#2e303c,stroke:#52535c,stroke-width:0.75px,color:#f8f8f2,font-weight:500
  classDef added fill:#2c3f3d,stroke:#50fa7b,stroke-width:1px,color:#f8f8f2,font-weight:500
  classDef modified fill:#3e383b,stroke:#ffb86c,stroke-width:1px,color:#f8f8f2,font-weight:500
  classDef removed fill:#3e2e39,stroke:#ff5555,stroke-width:1px,stroke-dasharray:4 4,color:#f8f8f2,font-weight:500
  classDef context fill:#2e303c,stroke:#52535c,stroke-width:0.75px,color:#6272a4,font-weight:500
  classDef risk fill:#2e303c,stroke:#ff5555,stroke-width:2px,color:#f8f8f2,font-weight:500
  classDef riskadded fill:#2c3f3d,stroke:#ff5555,stroke-width:2px,color:#f8f8f2,font-weight:500
  classDef zone fill:#282a36,stroke:#52535c,stroke-width:1px,color:#6272a4,font-weight:600,font-size:12px
  class IN,FN,OUT zone
  linkStyle 1,2,3 stroke:#6272a4,stroke-width:1px
  linkStyle 0,4,6,7 stroke:#6272a4,stroke-width:2px
  linkStyle 5 stroke:#6272a4,stroke-width:1px,stroke-dasharray:4 4
```

</details>

<details>
<summary><b>alucard</b></summary>

```mermaid
%%{init: {"theme":"base","flowchart":{"curve":"step","nodeSpacing":28,"rankSpacing":48,"diagramPadding":40},"themeVariables":{"darkMode":false,"background":"#fffbeb","fontFamily":"Inter, Helvetica, Arial","fontSize":"13px","dropShadow":"none","primaryColor":"#f8f4e5","primaryTextColor":"#1f1f1f","primaryBorderColor":"#d2cfc2","nodeTextColor":"#1f1f1f","textColor":"#1f1f1f","mainBkg":"#f8f4e5","nodeBorder":"#d2cfc2","lineColor":"#6c664b","clusterBkg":"#fffbeb","clusterBorder":"#d2cfc2","titleColor":"#6c664b","edgeLabelBackground":"#fffbeb"}}}%%
graph LR
  subgraph IN["Input"]
    I1(["Input 1"])
  end
  subgraph FN["Functions"]
    F1["handleInvite"]:::added
    F2["checkQuota"]:::modified
    F3["sendLegacyMail"]:::removed
    F4["UserQuery.Get"]:::context
    F5["!CodeGenerator.Next"]:::risk
    F6["!saveInvite"]:::riskadded
  end
  subgraph OUT["Output"]
    O1[("Output 1")]
    O2>"Output 2"]
  end
  I1 ==> F1
  F1 --> F2
  F1 --> F4
  F2 --> F5
  F1 ==> F6
  F1 -.-> F3
  F6 ==> O1
  F6 ==> O2
  F5 ~~~ O1
  F5 ~~~ O2
  classDef default fill:#f8f4e5,stroke:#d2cfc2,stroke-width:0.75px,color:#1f1f1f,font-weight:500
  classDef added fill:#e8edd4,stroke:#14710a,stroke-width:1px,color:#1f1f1f,font-weight:500
  classDef modified fill:#f6ead6,stroke:#a34d14,stroke-width:1px,color:#1f1f1f,font-weight:500
  classDef removed fill:#fae8d8,stroke:#cb3a2a,stroke-width:1px,stroke-dasharray:4 4,color:#1f1f1f,font-weight:500
  classDef context fill:#f8f4e5,stroke:#d2cfc2,stroke-width:0.75px,color:#6c664b,font-weight:500
  classDef risk fill:#f8f4e5,stroke:#cb3a2a,stroke-width:2px,color:#1f1f1f,font-weight:500
  classDef riskadded fill:#e8edd4,stroke:#cb3a2a,stroke-width:2px,color:#1f1f1f,font-weight:500
  classDef zone fill:#fffbeb,stroke:#d2cfc2,stroke-width:1px,color:#6c664b,font-weight:600,font-size:12px
  class IN,FN,OUT zone
  linkStyle 1,2,3 stroke:#6c664b,stroke-width:1px
  linkStyle 0,4,6,7 stroke:#6c664b,stroke-width:2px
  linkStyle 5 stroke:#6c664b,stroke-width:1px,stroke-dasharray:4 4
```

</details>

Your own theme is a JSON file: `pr-brief config set diagram.theme ./design/theme.json --scope repo`. See the [themes page](https://gagoar.github.io/pr-brief/themes.html) for the format and the rules.

## Diagram formats

A diagram is Mermaid or plain text. `diagram.format` picks one:

| Value | Draws |
|---|---|
| `auto` (default) | `ascii` on Azure DevOps, `mermaid` on GitHub and GitLab. An unknown host gets `mermaid`. |
| `mermaid` | The themed Mermaid chart above. |
| `ascii` | Plain text in a code fence. No renderer needed. |

The host comes from the repo's git remote, so one person can work on GitHub in one repo and Azure DevOps in another with no change. To pin a repo, run `pr-brief config set diagram.format ascii --scope repo`. The gate then rejects a description drawn the other way.

Plain text has no colour, so a status is a marker in the box: `+` added, `~` modified, `-` removed, `.` unchanged context. A risky function keeps its `!` and gets a double border. A call that is new is drawn with `=` and `#`, an existing call with `-` and `|`, and a removed call with `.` and `:`. The Legend line under the drawing says which of these the flow uses.

The drawing below is the same flow as the Mermaid chart above. The block is about half the size of the Mermaid block (950 characters against 1,914), which matters on a host that stops at 4,000.

```text
                   .---------.
                   | Input 1 |
                   '---------'
                        #
                        V
            +------------------------+
            | + InviteCommand.Handle |
            +------------------------+
              #               |   # #
              #               |   +=+==============+
              #               |     +==============+============+
              V               v                    V            V
+=======================+ +-----------------+ .----------. .----------.
| + !CodeGenerator.Next | | . UserQuery.Get | | Output 1 | | Output 2 |
+=======================+ +-----------------+ '----------' '----------'
```

**The model draws it.** `pr-brief diagram --format ascii` does not draw. It prints the exact text of every box and every call, as a spec, and a skeleton: a hidden flow comment, a `text` fence holding one placeholder line, and the Legend. The `/pr-brief` skill draws the boxes and arrows from the spec and replaces the placeholder. The hidden comment (`<!-- pr-brief:flow ... -->`) keeps the true nodes and calls in the description.

**What the gate checks, and what it cannot.** The gate reads the comment and checks that the drawing has one box for each node, with exactly that text and status, and no other box. It checks the width (78 characters) and the Legend. It cannot check the lines. An arrow that points the wrong way, or joins the wrong boxes, passes. The Mermaid form has the same limit: the gate checks its text against the tool, not against the code. Read the drawing before you trust it.

**Colours and themes do not carry over.** A theme only styles Mermaid. Pass `--format ascii` or `--format mermaid` to `pr-brief diagram` to try one, and `--host github|gitlab|azure-devops` to see what `auto` would pick for a host.

**Does Azure DevOps draw Mermaid?** Microsoft's [Sprint 274 release note](https://learn.microsoft.com/en-us/azure/devops/release-notes/2026/wiki/sprint-274-update) (May 2026) says standard fenced Mermaid now renders in wikis, pull requests and work items. Older tenants and Azure DevOps Server may not have it yet, and one report says fenced blocks still show as source. That is why `auto` stays on `ascii` for Azure DevOps. If your organisation draws Mermaid, set `diagram.format` to `mermaid`.

GitLab is supported for the hook (`glab mr create|update`, and MCP tools named `create_merge_request` or `update_merge_request`) and for the gate (`pr-brief gate --host gitlab`). GitLab draws fenced Mermaid in merge request descriptions. There is no GitLab CI file yet: `pr-brief init --workflow` refuses a GitLab repo, so run the gate in a job yourself. Wherever this page says pull request, GitLab says merge request.

## Before and after

A flow shows how the changed code connects. It does not show what the whole process did before and does now. The **Before and after** view does: one chart with two panes, the same process drawn as it was and as it is. Green steps are new, amber steps changed, a dashed red step is gone, grey steps did not change. A table under it, `Step | Before | After`, holds the detail that a 28-character box label cannot.

```mermaid
%%{init: {"theme":"base","flowchart":{"curve":"step","nodeSpacing":28,"rankSpacing":48,"diagramPadding":40},"themeVariables":{"darkMode":true,"background":"#0d1117","fontFamily":"Inter, Helvetica, Arial","fontSize":"13px","dropShadow":"none","primaryColor":"#14181e","primaryTextColor":"#e6edf3","primaryBorderColor":"#383d43","nodeTextColor":"#e6edf3","textColor":"#e6edf3","mainBkg":"#14181e","nodeBorder":"#383d43","lineColor":"#3d444d","clusterBkg":"#0d1117","clusterBorder":"#383d43","titleColor":"#9198a1","edgeLabelBackground":"#0d1117"}}}%%
graph LR
  subgraph BEFORE["Before"]
    direction TB
    B1(["Admin submits invite"]):::context
    B2{"Email already known?"}:::context
    B3["Show an error"]:::context
    B4["Build a plain invite link"]:::removed
    B5["Store the link"]:::modified
    B6["Link never expires"]:::modified
    B7["Mail the link"]:::modified
  end
  subgraph AFTER["After"]
    direction TB
    A1(["Admin submits invite"]):::context
    A2{"Email already known?"}:::context
    A3["Show an error"]:::context
    A4["Make a one-time code"]:::added
    A5["Store code with expiry"]:::modified
    A6["Mail the code"]:::modified
    A7["Emit InviteCreated event"]:::added
    A8["Log the invite"]:::added
  end
  B1 --> B2
  B2 -->|yes| B3
  B2 -.->|no| B4
  B4 -.-> B5
  B5 --> B6
  B6 --> B7
  A1 --> A2
  A2 -->|yes| A3
  A2 ==>|no| A4
  A4 ==> A5
  A5 --> A6
  A6 ==> A7
  A6 ==> A8
  BEFORE ~~~ AFTER
  classDef default fill:#14181e,stroke:#383d43,stroke-width:0.75px,color:#e6edf3,font-weight:500
  classDef added fill:#12221d,stroke:#3fb950,stroke-width:1px,color:#e6edf3,font-weight:500
  classDef modified fill:#211f18,stroke:#d29922,stroke-width:1px,color:#e6edf3,font-weight:500
  classDef removed fill:#24171c,stroke:#f85149,stroke-width:1px,stroke-dasharray:4 4,color:#e6edf3,font-weight:500
  classDef context fill:#14181e,stroke:#383d43,stroke-width:0.75px,color:#9198a1,font-weight:500
  classDef risk fill:#14181e,stroke:#f85149,stroke-width:2px,color:#e6edf3,font-weight:500
  classDef riskadded fill:#12221d,stroke:#f85149,stroke-width:2px,color:#e6edf3,font-weight:500
  classDef zone fill:#0d1117,stroke:#383d43,stroke-width:1px,color:#9198a1,font-weight:600,font-size:12px
  class BEFORE,AFTER zone
  linkStyle 0,1,4,5,6,7,10 stroke:#3d444d,stroke-width:1px
  linkStyle 8,9,11,12 stroke:#3d444d,stroke-width:2px
  linkStyle 2,3 stroke:#3d444d,stroke-width:1px,stroke-dasharray:4 4
```
**Legend:** 🟩 added · 🟧 modified · 🟥 removed (dashed) · ⬜ unchanged context

The model reads the pipeline, workflow or request path that the PR changes and writes a small process file ([schema](schema/pr-brief-process.schema.json)). The tool draws the chart from it with `pr-brief diagram --process`, in the same theme as the flows. A hidden `<!-- pr-brief:process ... -->` comment above the chart holds the process. The gate reads it, draws the chart again and compares the text, so a hand-edited colour or label fails. For plain text, the gate checks that the boxes equal the comment. It does not check the lines.

A description with the view puts the flows in a collapsed block under it, so the page opens on the whole picture:

```
## Change map
### Before and after
<chart, Legend, and the Step | Before | After table>

<details>
<summary>Flows (2): the changed code behind each step</summary>

### Flow 1: ...
### Flow 2: ...

</details>

## Review guide
```

The layout is a setting, `diagram.layout`:

- `big-picture` (the default): the Before and after view first, the flows folded under it. Pick it when reviewers think in the steps of a pipeline or a request first.
- `code-first`: the flows first and visible, with no process view. This is how a description looked before the layout existed. Pick it when you want the old look.
- `custom`: you choose each part. `diagram.parts.process` is `on` or `off`. `diagram.parts.flows` is `visible`, `folded` or `off`. Both off is refused.

```
pr-brief config set diagram.layout code-first --scope repo
pr-brief config set diagram.layout custom --scope repo
pr-brief config set diagram.parts.flows visible --scope repo
```

The begin marker records the two parts (`process=on flows=folded`), so a description written before the layout existed still passes the gate. When a config sets the layout, the gate holds new descriptions to it. An older pr-brief does not know the two parts in the marker and reports the markers as broken, so upgrade the plugin and the CI check together. A PR that changes no process of three steps or more gets no view, and under `big-picture` it keeps the flows visible. A small or config-only PR has no diagram at all, so it has neither part. Azure DevOps may not collapse `<details>` in a PR description, so look at the PR there.

`/pr-brief improve` keeps what a person wrote after the end marker, such as a Measurement or a Permissions section, between the new block and the folded earlier description.

## Convention over configuration

There are **six settings**. Everything else is fixed on purpose: the three parts of a description, at most 9 nodes and 3 diagrams, a gate that is always on. Fixed rules mean every PR reads the same, the gate can be exact, and nobody debates node limits. The [convention page](https://gagoar.github.io/pr-brief/convention.html) lists every rule, what you get in return, and what it costs.

```json
{
  "$schema": "https://raw.githubusercontent.com/gagoar/pr-brief/main/schema/pr-brief.schema.json",
  "version": 1,
  "style": "ste+iceberg",
  "improve": { "previous": "fold" },
  "diagram": { "theme": "github-dark", "format": "auto", "layout": "big-picture" },
  "tickets": { "pattern": "(PAY|OPS|ENG)-[0-9]+" }
}
```

| Setting | Values | Default |
|---|---|---|
| `style` | `ste+iceberg`, `ste`, `iceberg` | `ste+iceberg` |
| `improve.previous` | `fold` keeps an earlier description that pr-brief did not write in a collapsed section under the new one, `comment` hides it in the PR, `drop` replaces it | `fold` |
| `diagram.theme` | `github-dark`, `github-light`, `dracula`, `alucard`, or a path to a theme file | `github-dark` |
| `diagram.format` | `auto` follows the host, `mermaid`, `ascii` | `auto` |
| `diagram.layout` | `big-picture` puts the [Before and after](#before-and-after) view first and folds the flows under it, `code-first` shows the flows first, as before, `custom` uses the two keys below | `big-picture` |
| `diagram.parts.process` | Only with `diagram.layout` `custom`. `on` or `off`: the Before and after view | `on` |
| `diagram.parts.flows` | Only with `diagram.layout` `custom`. `visible`, `folded` or `off`: the flow diagrams. Both parts off is refused | `folded` |
| `tickets.pattern` | A regular expression for a ticket key, such as `(PAY\|OPS)-[0-9]+` or `AB#[0-9]+`. It decides what `improve` keeps and what the gate warns about. Jira and Linear links are always read | A guess at `ABC-123` style keys |

**Standardize a team** with one file at the repo root. It wins over personal settings, and CI reads it from the base branch:

```
pr-brief init --pr-template --workflow
```

## The gate

pr-brief has two halves. The **writer** is an AI: the `/pr-brief` skill in Claude Code reads the change and writes the Brief and the review guide. The **gate** is fixed code in the `pr-brief` binary. It makes no model call and no network call. Given a description, it passes or fails, and it lists what to fix. That makes every description that reaches review follow the same shape, whoever or whatever wrote it.

The same check runs in five places: as an optional Claude Code hook (you opt in with `pr-brief hook install`) that blocks `gh pr create|edit`, `az repos pr create|update`, `glab mr create|update` and the MCP pull request and merge request tools; as a GitHub Action; as an Azure pipeline; as the last job after a CI rewrite; and as `pr-brief gate --file body.md`. Exit 0 passes, 1 means findings, 2 means a usage or config error. `pr-brief gate --probe` only asks whether pr-brief already wrote the description (valid markers, and every check passes). It prints `written=true` or `written=false` and always exits 0. The rewrite job uses it to skip a description that is already written; the label `pr-brief` rewrites one anyway.

It checks the text between the markers, and the total length. It lists every finding it can in one run, each with a rule name:

| Rule | What it checks |
|---|---|
| `length` | At most 65,536 characters on GitHub, 4,000 on Azure DevOps |
| `skip`, `markers`, `previous` | The skip line has a reason. The begin and end markers are present, in order, with a style and a theme. The earlier-description block (fold or hidden) is well formed |
| `layout` | The begin marker's `process=` and `flows=` match the Change map: the Before and after view first and once, drawn from its hidden comment, with its Legend and its `Step \| Before \| After` table; the flows in one collapsed block that closes before the Review guide, or visible, or absent. A config's `diagram.layout` must match the marker |
| `sections`, `brief` | The three sections, in order. One paragraph of at most 5 sentences |
| `diagram`, `style` | One diagram per flow, at most 3, inside the limits. The chart and its colours equal what the theme requires, to the character. The Legend line sits directly under it. A Functions box may carry one link, the line the tool writes, and the gate checks it leads to the file and line in its tooltip |
| `references` | Every `Input n` and `Output n` has a row, and no row is unused |
| `review` | What changed, Read these first (1 to 7 rows, each file a link into the PR, at the changed line on GitHub), Review order |
| `ste` | No hard ASD-STE100 violations (styles `ste` and `ste+iceberg`) |
| `quiet` | In a quiet description: the fold closes before the end marker, and a blank line follows `</summary>` |

To show readers that pr-brief wrote a description, add `sign`: `/pr-brief sign` or `/pr-brief improve 12 sign`. The description then ends with `<sub>Written with [pr-brief](https://github.com/gagoar/pr-brief) v0.10.0</sub>`. This is off by default, and the gate never requires it.

For a quieter description, add `quiet`: `/pr-brief quiet` or `/pr-brief improve 12 quiet`. The Brief stays visible. The Change map and the Review guide sit under it in a collapsed `<details>` block, with a summary such as `Change map and review guide · pr-brief, Claude Opus 5.5 medium`. The idea comes from [Simon Willison](https://simonwillison.net/2026/Nov/9/details-summary/). It is off by default and not a setting. The gate never requires it, and it reads the same sections as for any description. The `quiet` rule only checks that the fold closes and that a blank line follows `</summary>`. Azure DevOps may not collapse `<details>` in a PR description, so look at the PR there. From a shell: `pr-brief body wrap --managed block.md --summary "..."`.

The [gate page](https://gagoar.github.io/pr-brief/gate.html) has the full rules, the usual fix for each, what the gate reads, and how to read a finding.

```yaml
on:
  pull_request:
    types: [opened, edited, synchronize, reopened, ready_for_review]
permissions:
  contents: read
jobs:
  description:
    if: github.event.pull_request.draft == false
    runs-on: ubuntu-latest
    steps:
      # The BASE commit, so a PR cannot edit the rules that check it.
      - uses: actions/checkout@v7
        with:
          ref: ${{ github.event.pull_request.base.sha }}
      - uses: gagoar/pr-brief@v0
```

### Set up CI

Run `/pr-brief ci` in Claude Code. It asks where you work (GitHub or Azure DevOps) and where the settings live, then writes the file. Or do it from a shell:

```
pr-brief init --workflow                        # GitHub, settings in .pr-brief.json
pr-brief init --workflow --config inline \
  --style iceberg --theme dracula               # GitHub, settings written in the workflow
pr-brief init --workflow --host azure-devops    # Azure Pipelines, .azuredevops/pr-brief.yml
```

The host comes from `git remote get-url origin`. `--host` overrides it. **The check needs no secret and no personal access token.** On GitHub the job needs `contents: read`. On Azure Pipelines the job reads the PR with its own `System.AccessToken`, and you add the pipeline as a Build Validation policy on the target branch.

Where the settings live:

- **`.pr-brief.json`** (the default). CI reads it from the base branch, so a PR cannot loosen its own rules.
- **In the workflow**: the Action inputs `style` and `theme` (the pipeline variables `PR_BRIEF_STYLE` and `PR_BRIEF_THEME` on Azure). They apply only when the base branch has no `.pr-brief.json`; the file wins, and the check prints a notice when it overrides an input. A theme here is a built-in name. Anyone who can edit the workflow in a PR can change these values, so use the file when that matters.

### Let CI rewrite the description

The gate only checks. On GitHub you can also let the Claude Code GitHub Action write the description when a PR opens:

```
pr-brief init --rewrite --auth federation
```

The workflow has two jobs. `rewrite` runs the pr-brief skill in CI mode (no questions, only the description changes). `description` is the gate. It reads the live description after the rewrite, and it is the job to make required. **Your team chooses how the job signs in to Claude**, so `--auth` has no default: `federation`, `bedrock` and `vertex` use GitHub OIDC with no stored secret, and `api-key` uses an `ANTHROPIC_API_KEY` secret. The rewrite job stays off until those credentials exist, and the gate runs either way. It runs only for PRs from the same repository. This workflow is not tested against a live repository yet. Azure DevOps has no rewrite job. See [Rewriting in CI](https://gagoar.github.io/pr-brief/gate.html#rewrite).

### Length

GitHub accepts 65,536 characters in a description. Azure DevOps accepts 4,000. GitLab accepts more, but its exact limit is not checked here yet, so GitLab gets the GitHub limit. The check counts characters, not bytes, and picks the limit from the host: the pipeline, the PR tool that opens the PR, or the git remote. An unknown host gets the GitHub limit. Write for the smaller limit when the same text must work on both. `pr-brief gate --host azure-devops` and `pr-brief body improve --host dev.azure.com` set it by hand.

To skip one PR, put a visible line in its description: `> pr-brief skipped: <reason>`. The gate is a quality control, not a security boundary: see [SECURITY.md](SECURITY.md).

### What the hook sees

The plugin declares no hook: the plugin directory does not accept a command hook from a plugin. You opt in yourself, from inside a Claude Code session (see [Optional: block a bad description on your machine](#optional-block-a-bad-description-on-your-machine)): `pr-brief hook install --scope user` (or `--scope repo`) adds the hook to your own `settings.json`, keeps a copy of the file as it was, and touches nothing else. `pr-brief hook remove` takes it out. `pr-brief hook show` prints the entry. Restart the Claude Code session after you install it, and run `install` again after a plugin update, because the entry holds the path of the binary.

On Codex, run `pr-brief hook install --harness codex --scope user` (or `--scope repo`). It writes `hooks.json` in `$CODEX_HOME` (default `~/.codex`) or in `.codex/` of the repository. Codex runs a hook only after you trust it: open `/hooks` and trust the pr-brief entry. Claude Code and Codex send the same payload, so the same gate runs. On Codex, treat the hook as a guardrail: it does not see hosted tools.

The hook receives every Bash command and every PR tool call that Claude Code is about to run. It runs on your machine. It matches patterns in the command text and **never runs that text**. It reads only files the command itself names, such as `--body-file`. It makes no network calls, keeps no log and sends nothing. It denies only PR create and edit commands whose description fails the gate, and it lets a call through if its own input is broken. It adds about 16 ms to a Bash call.

## Limits

- `pr-brief shape` is regex-based, not a compiler. It finds functions in Go, C#, Java, TypeScript, JavaScript and Python, and reads Terraform, Bicep and GitHub workflow files. It skips a call when two functions could match. A reader agent checks each draft, but read the diagram before you trust it.
- The Before and after chart is parse-checked and rendered with mermaid-cli 11.12 only. It is **not yet checked on GitHub** (Mermaid 11.17.2): look at the first one in a draft PR.
- The diagram styles are checked on GitHub (Mermaid 11.17.2, light and dark). **Azure DevOps and GitLab are not verified** for the init line, the invisible layout links or per-edge styling. The ASCII form has no such dependency, and was not yet checked in a live Azure DevOps or GitLab description either: look at the first one before you rely on it.
- The `glab` flags the hook reads (`--description`, `-d`, `--description-file`, `--fill`, `--template`, `--web`) come from GitLab's CLI documentation. The hook is not tested against a live GitLab.
- The GitHub Action does not run in Azure Pipelines. `pr-brief init --workflow --host azure-devops` writes a pipeline that runs `pr-brief gate --stdin`. **That pipeline is not tested against a live Azure DevOps organisation yet.** The 4,000-character limit is the documented Azure DevOps value; check it against your organisation.
- The ASD-STE100 lint is a Go port of the upstream linter, tested to match its output byte for byte. It checks the structural rules, not the full approved dictionary.

More questions: the [FAQ](https://gagoar.github.io/pr-brief/faq.html).

## Releasing

A release is a version bump in `plugin/.claude-plugin/plugin.json`, merged to `main`. Never tag by hand. The `release` workflow runs the tests, builds every binary (none is committed), publishes the binaries with `SHA256SUMS` and a build attestation, creates the tag `vX.Y.Z` and the release together, and moves the floating tag (`v0` for 0.x) that GitHub Action users pin. A merge that does not change the version releases nothing.

To release an older commit that was never released, or to rehearse, open Actions, pick `release`, and run it with a `ref` and `version`. `dry_run` is on by default: it tests and builds, and prints what it would publish. A manual run never marks the release as latest and never moves the floating tag.

## Documentation

[Website](https://gagoar.github.io/pr-brief/) · [Reference](https://gagoar.github.io/pr-brief/reference.html) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Changelog and releases](https://github.com/gagoar/pr-brief/releases)

## Credits

The diagram themes use the colours, the colour-mixing rule and the style constants of [beautiful-mermaid](https://github.com/lukilabs/beautiful-mermaid) by Craft Docs (MIT), and the Dracula colours (MIT). The prose lint is a port of [`ste-lint.py`](https://github.com/danyuchn/asd-ste100-skill) by Dustin Yuchen Teng (MIT). ASD-STE100 is a specification owned by ASD; this project does not redistribute it. See [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).

## License

MIT
