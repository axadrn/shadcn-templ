# upstream-sync: everything shadcn shipped since the pin, except the UI SDK base

- **Planner**: Claude
- **Executor**: Claude, with a workflow of agents
- **Status**: review
- **Branch**: `feat/upstream-sync`

## Context

The pin is `c257f688` (2026-09-24). shadcn's main is `00d00f6a` (2026-12-29), 323 commits later. No existing file in `registry/bases/base/ui` changed, and `@base-ui/react` is still 1.6.0. Our eight styles and `shadcn-tailwind.css` equal the pin except for the header line, so they can be taken over verbatim.

New upstream:

- `trace` (on collapsible, 16 examples) and `code-block` (on button, 25 examples), both with a create example.
- AI Elements: 21 patterns in `content/docs/ai-elements/base`, 43 examples.
- A fix in `@shadcn/react`'s message scroller (`4aaea19d`): a tail spacer released by a manual scroll drains.
- `tailwind.css`: shimmer respects reduced motion with a variant. `typeset.css`: elements with a `data-slot` keep their own styles.
- `tw-animate-css` 1.5.0. The create page starts with rhea.

## Decisions

- **Everything 1:1**: look, DOM, behavior and motion, in every style, light and dark, desktop and mobile. What cannot match goes to the Executor log as an owner question, never silently.
- **No UI SDK.** The `*-ui-sdk` classes come along in the style files because those are vendored verbatim. No fourth base, no docs for it.
- **Go where Go makes sense instead of React.** The owner's rule, 2026-12-29. Upstream's AI SDK chats become states rendered by templ, a small example script plays them with upstream's timing.
- **Shiki stays on the server.** Our Shiki service colors the examples' code with the themes upstream uses there (`github-light`, `github-dark`), and the build bakes the result like the docs' code. No Shiki in the visitor's browser. `code-block` itself has no highlighter, like upstream.
- **Base UI stays at 1.6.0**, because shadcn's does.
- **The rules of `AGENTS.md` hold**, above all: no `templ generate` by hand (the watcher does it), a look change goes into every style, people and texts stay in the Go and templ universe.

## Tasks

- [x] 1. Vendored CSS to the new pin: eight styles, `shadcn-tailwind.css`, `typeset.css`, `tw-animate.css`, `style-classes.txt`. Done when each equals upstream except for its header line.
- [x] 2. Message scroller: port `4aaea19d`. Done when upstream's two browser tests for it pass as steps in `parity/behavior.mjs` and fail without the port.
- [x] 3. `trace`: component, registry item, docs page, create example, 16 examples.
- [x] 4. `code-block`: component, copy button script, registry item, docs page, create example, 25 examples, the server highlighter for examples.
- [x] 5. AI Elements: 43 examples, 21 docs pages with an index, the sidebar section.
- [x] 6. The create page starts with rhea.
- [x] 7. The docs changes of the existing pages, a changelog entry, `UPSTREAM.md` with the new pin.
- [x] 8. The full run: `compare.mjs` over every example on desktop, over the new ones at 390x844 and in dark, `behavior.mjs`, `a11y.mjs`, `escape.mjs`, `errors.mjs`, htmx, `go test ./...`.

Every task: done when its checks pass in Chromium against the reference app.

## How the agents work

- One checkout, no worktrees: 15 GB of memory is shared with the owner's desktop.
- An agent edits only the files it is given. Registrations (`all.go`, `registry.json`, `examples.txt`, `scenarios.json`) are done before the fan-out by one hand.
- One templ watcher generates for everybody. An agent checks its own package with `go vet`.
- Browser checks take a lock (`flock tmp/parity.lock`), one at a time, as `parity/README.md` asks.
- Nobody commits but the Executor, one commit per task.

## Executor log

**2026-12-30, tasks 1 to 8.** Twelve units, each ported by one agent and checked by a second one in the browser, then the full run by the Executor.

- Fixed on the way: docs pages restyled as a whole on every DOM change (910 to 31 ms on the code block docs), the combobox clear button stayed in the DOM without a value, closing trace panels jumped, `sidebar.setOpen` opened the sheet on mobile, the RTL transform changed the classes of `table-rtl` itself, `/create` put a margin around the full page examples, `/typeset` placed its pickers by an old rule, `demo` and `resizable-example` were missing on `/create`.
- Numbers in `plans/UPSTREAM.md`, Final run.

Owner questions:

1. `collapsible-file-tree` and `input-otp` work where upstream's class is broken. Keep ours or copy the bug?
2. The "New" dots in the sidebar follow upstream's list now, 11 older components lost theirs.
3. Should there be a registry item for a highlighter, the pendant of upstream's `useHighlightedCode`? The docs show chroma instead.

Release order: the new `add --all` reads `/r/styles/{style}/registry.json`, so the site has to be deployed before the CLI is released.
