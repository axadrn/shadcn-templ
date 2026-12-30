# Parity harness

Checks that shadcn-templ is the 1:1 pendant of shadcn's `bases/base/ui` at the pin in `plans/UPSTREAM.md`. It opens every example on the shadcn reference app and on our preview and compares them in headless Chromium. Chromium only, by the owner's decision on 2026-10-04; every script still takes `webkit` as its engine argument. The plans in `plans/parity-*.md` say which checks a task runs.

## Setup

**Dependencies.** Once per machine:

    cd parity && npm install && npx playwright install chromium

Headless Chromium needs no desktop. On a bare Linux server it needs a few system libraries, on Fedora `install-fedora-server.sh` from the dotfiles installs them.

**The shadcn reference app** on port 3100. `shadcn-ui/ui` at the pinned commit, outside the repository or in the ignored `tmp/`:

    git clone https://github.com/shadcn-ui/ui tmp/parity-runtime/reference
    cd tmp/parity-runtime/reference && git checkout <commit from plans/UPSTREAM.md>
    pnpm install && pnpm --filter=v4 registry:build
    parity/reference-next.sh          # build once, then serve on 3100
    parity/reference-next.sh start    # serve an existing build

Use the production build: `next dev` grows to tens of GB over a full run. `reference-next.sh` builds `apps/v4` reduced to the root layout and the examples route (the other routes move into a private `app/_off` folder): about 80 s and 4 GB to build, under 200 MB to serve. It serves every upstream example alone at `http://localhost:3100/examples/base/<name>`. On Linux, swap (zram, `install-fedora-server.sh` of the dotfiles) keeps the build and our Go builds from the OOM killer on an 8 GB machine.

Where even that does not fit, `reference-vite/serve.sh` serves the same route from the same checkout with Vite: the example modules and the providers of `app/layout.tsx` rendered straight into `<body>`, `next/image` and `next/link` as the HTML they render, and examples without `"use client"` treated like server components for render props (a `<Button />` passed as `render` keeps its own slot, as it reaches the client already rendered). It needs only `pnpm install` and `registry:build` in the checkout.

**Our app.** `task dev` serves `http://localhost:8090/preview/<name>`. Another port works too, set `TEMPL_URL`:

    PORT=8190 BASE_URL=http://localhost:8190 go tool templ generate --watch --cmd="go run ./cmd/docs/main.go"
    export TEMPL_URL=http://localhost:8190

The Tailwind and script watchers of `task dev` must run as well.

## Checks

| Command | What it checks |
| --- | --- |
| `node compare.mjs chromium <example...\|all\|family:<prefix>> [--quiet] [--jobs=N] [--viewport=390x844] [--dark] [--touch]` | Per example and step: the rendered DOM tree, the focused element, the scroll lock, a screenshot pixel diff. Failing screenshots land in `out/<engine>/`. |
| `node stream.mjs <example> [selector...]` | An example that streams: clicks through it (Replay by default), records every painted DOM state on both apps and compares their order, their text and when each appeared (250 ms tolerance). Texts are compared as they are, so an example whose texts moved to Go differs in those. |
| `node errors.mjs chromium` | Every docs page of the sitemap and every preview in `examples.txt`: page errors, console errors and warnings, failed requests, HTTP status 400 and above. `compare.mjs` checks the same per example: ours fail, the reference's are a note. |
| `./all.sh` | `compare.mjs` over every example in `examples.txt`, in chunks. Results in `all-<engine>.log`, `all-<engine>-fails.log`, `all-summary.log` (ends with `done`). `ENGINES="chromium webkit" ./all.sh` adds WebKit. |
| `node behavior.mjs [engine] [component...]` | Interaction suites on our docs pages. |
| `node a11y.mjs [engine]` | Accessibility checks on our docs pages. |
| `node escape.mjs [engine]` | Escape and focus across nested overlays. |
| `node htmx/htmx.mjs [engine]` | Overlays inside htmx swaps, against the fixture: `go run ./parity/htmx/server` from the repository root (port 8099, `HTMX_URL` to change). |
| `node htmx/morph.mjs [engine]` | Every overlay through htmx's `innerMorph`, the swap Datastar and idiomorph do: unique ids, no stale portaled content, each overlay opens, highlights, posts and closes after a morph. Runs on `/` with a fixed `ID` per probe and on `/plain` without one, as the docs render it. Same fixture. |
| `node htmx/boost.mjs [engine]` | Boosted page changes and history restores with a toast on screen: the page keeps painting, the old toaster leaves no observer or window listener. Same fixture. |

Run one compare at a time: two in parallel make the reference app and the pixel checks flaky.

## Files

- `examples.txt`: the examples both sides have, the list `compare.mjs all` and `all.sh` run. A new example goes in here once ours exists.
- `shadcn-examples.txt`: every upstream example at the pin.
- `scenarios.json`: the steps after the initial render, per example (`"button-demo"`) or per family (`"family:button"`, every example starting with `button-`). A step is `{"click": selector}`, `{"hover": selector}`, `{"key": "Escape"}`, `{"wheel": [dx, dy]}`.
- `htmx/`: the htmx 4 build and the Go fixture `htmx.mjs` drives.

| Variable | Default |
| --- | --- |
| `SHADCN_URL` | `http://localhost:3100` |
| `TEMPL_URL` | `http://localhost:8090` |
| `HTMX_URL` | `http://localhost:8099` |
