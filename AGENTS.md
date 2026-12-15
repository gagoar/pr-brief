# AGENTS.md

pr-brief is a Go CLI (standard library only) shipped with a Claude Code plugin and a GitHub Action.

Rules an agent cannot infer from the code:

- Never commit a binary. `./build.sh` writes them to `plugin/bin/` (ignored by git) for local use, and CI fails if one is tracked. The release workflow builds the ones users get. Only the launcher `plugin/skills/pr-brief/scripts/pr-brief` and its shim `plugin/bin/pr-brief` are tracked.
- The skill follows the Agent Skills spec (agentskills.io), so any harness can load it. Keep `SKILL.md` self-contained: nothing in the skill directory may read outside it. `metadata.version` in its front matter must equal the version in `plugin.json`; a test checks it. Harness-only files (`agents/openai.yaml`, `plugin/agents/`, `.claude-plugin/`) stay thin and point into the skill.
- Add no third-party Go modules. CI fails if `go.mod` has a `require`.
- Go is pinned in `.go-version`. Builds use `-buildvcs=false`, so the same source gives the same bytes.
- After a change to a theme or the renderer, run `./build.sh gallery` and commit `docs/gallery/`. After a change to `docs/assets/*.html`, run `./build.sh assets`.
- The README's first `mermaid` block must equal the output of `pr-brief diagram` for `internal/diagram/testdata/doc.flow.json` in `github-dark`. Do not edit it by hand.
- The limits live in `internal/convention`. `docs/convention.html` and `plugin/skills/pr-brief/references/convention.md` must show the same numbers. A test checks this.
- The footer of every page in `docs/` must show the version in `plugin/.claude-plugin/plugin.json`.
- Do not add a setting. There are six on purpose: style, improve.previous, diagram.theme, diagram.format, diagram.layout and tickets.pattern. `diagram.layout` has two more keys, `diagram.parts.process` and `diagram.parts.flows`, that work only when it is `custom`. It is the one setting that picks what the reader sees first (a presentation choice a team can disagree on), so it is not a limit the gate must hold exact. A new rule is a release, not an option.
- Three kinds of change, three paths. **Docs** (`docs/`, `README.md`, `plugin/README.md`), **workflows**, tests and `AGENTS.md` never bump the version: the site deploys from `main` when the PR merges. **Shipped** code and skill text (`cmd/`, `internal/`, `schema/`, `plugin/skills/`, `plugin/agents/`, `action.yml`) reach users only in a release. A release is a version-only PR, merged after the feature PRs.
- Finish the docs in the feature PR, before any bump. For a behavior change, read each page that describes it: `docs/index.html`, `gate.html`, `reference.html`, `faq.html`, `convention.html`, `themes.html`, `hook.html`, the README, and `plugin/skills/pr-brief/references/`. Fix every statement that is now false, and fix a false statement you find on the way. Release notes (`/foghorn:draft <last tag>..<new tag>`) come after the release workflow publishes.
- Before a bump, run `./build.sh release-check --require`. It lists what the release ships and fails when nothing shipped since the last tag. CI runs it on a PR that changes the version, and the release workflow runs it again. A bump for docs only is a mistake: merge the docs and stop.
- A release is a version bump in `plugin/.claude-plugin/plugin.json` merged to main. Never tag by hand: `.github/workflows/release.yml` tests, builds the binaries, tags, publishes and moves `v0`. Check it with `actionlint`.
- The model draws the plain-text diagram. The tool prints a spec and a skeleton, and the gate checks the boxes against the hidden flow comment, not the lines. Never write in a doc that the gate checks a drawing exactly. The test drawings are in `internal/diagram/testdata/drawings/`: make them by hand, as the model would.
- Use `--base origin/main` with `pr-brief shape`. Local `main` can be old.
- A change to a gate rule fails in the hook until it is released, because the hook runs the installed gate. To test it before then, set `PR_BRIEF_BIN` in your own `settings.json` `env` to the binary `./build.sh` writes (see `plugin/skills/pr-brief/references/hook.md`). Never make the hook pick a binary from the repo it checks.
- Write every PR description with this repo's own tool. The project skill `.claude/skills/pr-description` has the steps, and the bootstrap trap: the `description` check runs the last released gate, so a new marker or rule goes after the end marker until it ships. Never use the skip line on a PR that changes shipped code.
- Check: `go test ./... && gofmt -l . && go vet ./... && claude plugin validate --strict .`
