# The Before and after view

Read this when `config show --json` says `diagram.parts.process` is `on`, and `shape` says there is a flow to draw
(`smallPR` and `configOnly` are both false). A small PR and a config-only PR keep the no-diagram marker and get no
process view and no fold.

A flow shows how the changed code connects. It does not show what the whole process did before and does now. The
Before and after view does: one chart with two panes, the same process drawn as it was and as it is. It is the first
part of the Change map. Under a preset layout the flows sit in a collapsed drop-down below it.

## The parts and the layouts

The Change map holds up to two parts. `diagram.layout` picks them:

- `big-picture` (default): the process view first, the flows folded. The marker says `process=on flows=folded`.
- `code-first`: the flows visible, no process view. This is how every description looked before. The marker has no
  `process=` and no `flows=`.
- `custom`: `diagram.parts.process` (`on` or `off`) and `diagram.parts.flows` (`visible`, `folded` or `off`) choose
  each part. Both off is not allowed.

Read the resolved parts from `"$PRB" config show --json`: `diagram.parts.process` and `diagram.parts.flows`. Write them
in the begin marker, after the theme and the format: `<!-- pr-brief:begin v1 style=ste+iceberg theme=github-dark process=on flows=folded -->`.
The marker records the two parts, never the layout name.

## When there is no process to draw

A preset (`big-picture`) falls back to `code-first` for one PR when the diff changes no process of 3 steps or more:
a library function, a one-file fix, a rename. Write that description the old way: no `process=`, no `flows=`, the flows
visible. Say nothing about it. The gate accepts this fallback under `big-picture`.

A process is a pipeline, a workflow, a job, a request path or a sequence of stages that the diff changes. Read the
workflow and pipeline files, the entry point and the stages it calls. Do not invent steps to reach 3.

`custom` is literal: with `process=on` the description gets the view. If you cannot draw one with at least 3 steps in
the After pane, ask the user.

## How to draw it

1. Write `process.json` (schema: `schema/pr-brief-process.schema.json`). Two panes, the process as it was (`before`,
   ids `B1`, `B2`, ...) and as it is (`after`, ids `A1`, `A2`, ...):

   ```json
   {
     "version": 1,
     "before": {
       "nodes": [
         { "id": "B1", "label": "Admin submits invite", "kind": "start" },
         { "id": "B2", "label": "Email already known?", "kind": "decision" },
         { "id": "B3", "label": "Show an error" },
         { "id": "B4", "label": "Build a plain invite link", "status": "removed" }
       ],
       "edges": [
         { "from": "B1", "to": "B2" },
         { "from": "B2", "to": "B3", "label": "yes" },
         { "from": "B2", "to": "B4", "label": "no" }
       ]
     },
     "after": {
       "nodes": [
         { "id": "A1", "label": "Admin submits invite", "kind": "start" },
         { "id": "A2", "label": "Email already known?", "kind": "decision" },
         { "id": "A3", "label": "Show an error" },
         { "id": "A4", "label": "Make a one-time code", "status": "added" }
       ],
       "edges": [
         { "from": "A1", "to": "A2" },
         { "from": "A2", "to": "A3", "label": "yes" },
         { "from": "A2", "to": "A4", "label": "no" }
       ]
     }
   }
   ```

   | Field | Meaning |
   |---|---|
   | `kind` | `step` (the default, a box), `start` or `end` (a stadium), `decision` (a diamond) |
   | `status` | `context` (the default: the step did not change), `modified` (in both panes, its behaviour changed), `removed` (Before only), `added` (After only) |
   | `label` | 28 characters at most. No parentheses, `<`, `>`, quotes, `#`, backslash or backtick |
   | `edges[].label` | The answer of a decision, such as `yes`. 12 characters at most |

   A step that exists in both panes gets an id in each (`B2` and `A2`). The tool draws a call that touches an added
   step as new (thick), and a call that touches a removed step as removed (dashed). Write no edge status.

2. Limits: 9 steps and 14 edges in each pane, at least 3 steps in the After pane, at least one step that is not
   `context`. There is no cap on `context` steps: unchanged steps are the normal case here. The tool refuses a
   process that breaks one, and says which.

3. **Mermaid**: write `{{process process.json}}` on its own line under the heading. Step 7 expands it into the hidden
   process comment, the chart and the Legend. Run `"$PRB" diagram --process process.json` yourself only to see an error.
   **Plain text**: `"$PRB" diagram --process process.json --format ascii` prints a skeleton on stdout and the spec on
   stderr. Draw it as `diagram-ascii.md` says: the line `Before`, its boxes, a blank line, the line `After`, its boxes.
   Write the answer of a decision (`yes`, `no`) beside the arrow, never between two `|`, because the gate reads
   `| text |` as a box. The gate checks the boxes against the hidden comment. It does not check the lines.

4. Write the heading, the placeholder and the table, in this order:

   ```
   ## Change map
   ### Before and after
   {{process process.json}}
   | Step | Before | After |
   |---|---|---|
   | Invite link | The link was plain and never expired. | The code is one-time and expires in 7 days. |

   ### Flow 1: Input 1 -> invite created
   {{diagram flow1.json}}
   ...
   ```

   The table has one row for each step that changed. Before and After are short sentences in plain words: what the step
   did, what it does now. Write `-` where the step did not exist. These cells are prose: the style pipeline and the
   lint apply to them.

5. Do not write the fold. With `flows=folded`, `assemble` wraps every `### Flow N` part in
   `<details><summary>Flows (N): the changed code behind each step</summary>` and closes it before `## Review guide`.

## Where it fits in the steps of SKILL.md

- **Step 1.** Keep `diagram.parts.process` and `diagram.parts.flows` from `config show --json`.
- **Step 2.** Decide whether the PR gets the view (see above). `smallPR` and `configOnly` never do.
- **Step 4.** Draw the view first, then the flows.
- **Step 5.** Write the marker with the two parts, then the table. The Before and After cells of the table are prose:
  put them in the scratch file of step 5b (the cold-reader pass) and of step 6 (the style pipeline and the lint), and put each
  back. Never put the chart, the comment or the Legend in it.
- **Step 7.** `assemble` expands `{{process FILE}}` next to `{{diagram FILE}}`, folds the flows when the marker says
  `flows=folded`, and fails for a plain-text view (you draw those by hand). The gate then checks the result. With `quiet`,
  wrap after `assemble` as before: the flows fold stays inside the quiet fold.

## The description

With the view on and the flows folded (layout `big-picture`):

````
<!-- pr-brief:begin v1 style=ste+iceberg theme=github-dark process=on flows=folded -->
## Brief
...

## Change map
### Before and after
<the output of `pr-brief diagram --process`: the hidden process comment, the ```mermaid fence, then the Legend line>
| Step | Before | After |
|---|---|---|
| Invite link | The link was plain and never expired. | The code is one-time and expires in 7 days. |

<details>
<summary>Flows (2): the changed code behind each step</summary>

### Flow 1: Input 1 -> <what the flow does>
...
### Flow 2: Input 2 -> <what the flow does>
...

</details>

## Review guide
...
<!-- pr-brief:end -->
````

With `flows=visible` there is no `<details>`. With `flows=off` there is no `### Flow` part. For `code-first`, and for a PR
with no process to draw, the marker has no `process=` and no `flows=`, and the description is the one in `body-template.md`.

## What the gate checks

- The marker's `process=` and `flows=` match the Change map. `process=on` needs `### Before and after` first, once,
  outside the fold. `flows=folded` needs every flow inside one fold that closes before the Review guide, with a blank
  line after `</summary>`. `flows=visible` allows no fold. `flows=off` allows no flow.
- The hidden `<!-- pr-brief:process ... -->` comment sits directly above the chart. A Mermaid chart must equal what
  `pr-brief diagram --process` draws for that comment, in the theme. A hand edit of a colour, a label or an edge fails.
- A plain-text drawing holds exactly the boxes of the comment, at most 78 characters wide, and the Legend line.
- The Step | Before | After table sits directly under the Legend and has at least one row with all three cells.
- When a config sets `diagram.layout`, the marker must match it. `big-picture` also accepts the `code-first` layout,
  which is the fallback above.
