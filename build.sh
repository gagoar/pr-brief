#!/usr/bin/env bash
# Cross-compile pr-brief into runtime-free binaries under ./bin.
# Needs Go once, on the maintainer or CI machine. Users need nothing installed.
# The Go version is pinned in .go-version so a rebuild reproduces the committed bytes.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$here"
bin="$here/plugin/bin"
mkdir -p "$bin"

# ./build.sh gallery   redraw docs/gallery/ from the tool (needs node and network once, for mermaid-cli)
# ./build.sh assets    redraw docs/assets/*.png from docs/assets/*.html (needs Chrome)
# ./build.sh release-check [--require] [BASE]
#                      list what a release would ship: the files that changed between the newest
#                      v* tag and BASE (default HEAD), without tests and without the version itself.
#                      A bump must ship something. With --require the command fails when the list is
#                      empty. Without it, the command fails only when HEAD changes the version and
#                      the list is empty, so CI can run it on every pull request.
#                      A release must also carry its notes: release-notes/vX.Y.Z.md, drafted with
#                      /foghorn:draft before the bump (CI has no AI). The check applies to a bump,
#                      and to --require on a version that has no tag yet. Each entry must show its change
#                      in a fenced block: a feature the notes only describe fails the check.
#                      --drift fails when main holds shipped files and the version is still the last
#                      tag's: a release is overdue.
case "${1:-}" in
  release-check)
    shift
    require=0
    drift=0
    if [ "${1:-}" = "--require" ]; then require=1; shift; fi
    if [ "${1:-}" = "--drift" ]; then drift=1; shift; fi
    base="${1:-HEAD}"
    last="$(git describe --tags --abbrev=0 --match 'v*' "$base" 2>/dev/null || true)"
    if [ -z "$last" ]; then echo "release-check: no v* tag before $base (fetch the tags)" >&2; exit 1; fi
    # What a user gets: the skill and agents, the launcher, the CLI and its packages, the schemas,
    # the action. Docs pages, the README, workflows, tests and AGENTS.md reach users without a release.
    shipped="$(git diff --name-only "$last" "$base" -- \
        plugin/skills plugin/agents plugin/bin/pr-brief cmd internal schema action.yml examples go.mod .go-version \
      | grep -v '_test\.go$' | grep -v '/testdata/' || true)"
    version_at() { git show "$1:plugin/.claude-plugin/plugin.json" 2>/dev/null | sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' | head -1; }
    bumping=0
    if [ "$base" != HEAD ] && [ "$(version_at "$base")" != "$(version_at HEAD)" ]; then bumping=1; fi
    if [ -n "$shipped" ]; then
      echo "a release would ship, since $last:"; echo "$shipped" | sed 's/^/  /'
      if [ "$drift" = 1 ] && [ "$(version_at HEAD)" = "${last#v}" ]; then
        n="$(echo "$shipped" | wc -l | tr -d ' ')"
        echo "release-check: $n shipped file(s) are unreleased since $last. Cut a release: draft the notes with /foghorn:draft $last..HEAD into release-notes/vX.Y.Z.md, bump the version, merge." >&2
        exit 1
      fi
      ver="$(version_at HEAD)"
      if [ "$drift" = 0 ] && { [ "$bumping" = 1 ] || { [ "$require" = 1 ] && ! git rev-parse -q --verify "refs/tags/v$ver" >/dev/null; }; }; then
        notes="release-notes/v$ver.md"
        if [ ! -s "$notes" ] || ! head -5 "$notes" | grep -q "$ver"; then
          echo "release-check: $notes is missing, empty, or does not name $ver in its first lines." >&2
          echo "Draft it with /foghorn:draft $last..HEAD and commit it in this PR. The release workflow publishes that file." >&2
          exit 1
        fi
        # Show, do not tell: every entry carries a fenced block, such as a command with its output or
        # the chart the tool draws. An entry that only describes a feature fails.
        bare="$(awk '/^\* /{ if (open && !fence) print title; title=$0; open=1; fence=0; next } /^ *```/{ fence=1 } END{ if (open && !fence) print title }' "$notes")"
        if [ -n "$bare" ]; then
          echo "release-check: $notes has entries with no example. Show each one: a command and its output, or the chart the tool draws, in a fenced block." >&2
          echo "$bare" | sed 's/^/  /' >&2
          exit 1
        fi
      fi
      exit 0
    fi
    echo "release-check: nothing has changed for users since $last (only docs, README, workflows, tests or AGENTS.md)." >&2
    if [ "$require" = 1 ] || [ "$bumping" = 1 ]; then
      echo "Do not bump the version for that. The pages on docs/ deploy from main when a PR merges." >&2
      exit 1
    fi
    exit 0
    ;;
  gallery)
    prb="$here/plugin/bin/pr-brief"
    dir="$here/docs/gallery"
    mmdc="npx -y @mermaid-js/mermaid-cli@11"
    sha() { shasum -a 256 "$1" | awk '{print $1}'; }
    entries=""
    for t in $("$prb" theme list | awk '{print $1}'); do
      echo "drawing $t..."
      "$prb" diagram --flow "$dir/flow.json" --theme "$t" --raw > "$dir/$t.mmd" 2>/dev/null
      bg="$("$prb" theme show "$t" --json | python3 -c 'import json,sys; print(json.load(sys.stdin)["derived"]["BG"])')"
      $mmdc -i "$dir/$t.mmd" -o "$dir/$t.svg" -b transparent >/dev/null
      $mmdc -i "$dir/$t.mmd" -o "$dir/$t.png" -s 2 -b "$bg" >/dev/null
      entries="$entries${entries:+,}
    \"$t\": \"$(sha "$dir/$t.mmd")\""
    done
    printf '{\n  "flow": "%s",\n  "renderer": "@mermaid-js/mermaid-cli@11",\n  "themes": {%s\n  }\n}\n' "$(sha "$dir/flow.json")" "$entries" > "$dir/manifest.json"
    echo "done: docs/gallery/ (commit the .mmd, .svg, .png files and manifest.json)"
    exit 0
    ;;
  assets)
    chrome="${CHROME:-}"
    for c in "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" google-chrome chromium chromium-browser; do
      [ -n "$chrome" ] && break
      if [ -x "$c" ] || command -v "$c" >/dev/null 2>&1; then chrome="$c"; fi
    done
    [ -n "$chrome" ] || { echo "build.sh: set CHROME to a Chrome or Chromium binary" >&2; exit 1; }
    shot() { # html width height out
      "$chrome" --headless --hide-scrollbars --force-device-scale-factor=2 --window-size="$2,$3" \
        --screenshot="$here/docs/assets/$4" "file://$here/docs/assets/$1" >/dev/null 2>&1
      echo "wrote docs/assets/$4"
    }
    for mode in light dark; do
      shot "hero.html?mode=$mode" 1100 640 "hero-$mode.png"
    done
    for spec in "social 1280 640" "og 1200 630"; do
      set -- $spec
      shot "$1.html" "$2" "$3" "$1.png"
    done
    exit 0
    ;;
esac

want="go$(tr -d '[:space:]' < .go-version)"
have="$(go env GOVERSION)"
if [ "$have" != "$want" ] && [ "${ALLOW_GO_MISMATCH:-}" != "1" ]; then
  echo "build.sh: need $want (see .go-version), have $have. Set ALLOW_GO_MISMATCH=1 to build anyway." >&2
  exit 1
fi

version="$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' plugin/.claude-plugin/plugin.json | head -1)"
[ -n "$version" ] || { echo "build.sh: no version in plugin/.claude-plugin/plugin.json" >&2; exit 1; }

build() {
  local goos="$1" goarch="$2" ext="${3:-}"
  echo "building $goos/$goarch..."
  GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 \
    go build -trimpath -buildvcs=false -ldflags "-s -w -X main.version=$version" \
    -o "$bin/pr-brief-$goos-$goarch$ext" ./cmd/pr-brief
}

build darwin arm64
build darwin amd64
build linux amd64
build linux arm64
build windows amd64 .exe

echo "done: pr-brief $version"
ls -l "$bin" | awk 'NR>1 {print $5, $9}'
