# Upstream pin

The reference every parity plan ports from and compares against.

- **shadcn**: `shadcn-ui/ui` commit `00d00f6a6c64c5854dcfa5be1351d9f00c57383c`, `main` on 2026-12-29. Components in `apps/v4/registry/bases/base/ui`, style `base-nova`.
- **Base UI**: `@base-ui/react` `1.6.0`, the version in `apps/v4/package.json` at that commit. Sources from `mui/base-ui` tag `v1.6.0`.
- **Floating UI**: `@floating-ui/dom` `1.7.6` with `@floating-ui/core` `1.7.5`, what `@base-ui/react` 1.6.0 resolves at that commit (through `@floating-ui/react-dom` `2.1.8`). `components/floatingui/` vendors their UMD builds.
- **Pinned**: 2026-12-29, in `plans/upstream-sync.md` task 7. Before that `c257f688cf4de7ec10cc1be84cad29cd4631182c` of 2026-09-24, in `plans/parity-attributes.md` task 1.

Moving the pin is its own plan.

## Accepted differences

- **No sonner.** shadcn ships `ui/sonner.tsx` next to `ui/toast.tsx`. shadcn-templ ports only the Base UI toast, by the owner's decision on 2026-10-01 (`plans/parity-components.md`).
- **Sonner's toasts in examples.** Where an upstream example calls sonner's `toast(...)` (`questionnaire-freeform`, `questionnaire-multiple`, `questionnaire-shortcuts`, `sidebar-group-action`), ours adds a Base UI toast: same message, the toast's own place and look (pixels only).
- **Reference bugs.** Upstream's `command-dialog` crashes on its shortcut (`Cannot read properties of undefined (reading 'subscribe')`); ours opens and closes. Upstream's prebuilt calendar keeps `cn-calendar-dropdown-root` unflattened, so its dropdowns have no border; ours do, within the pixel tolerance. Upstream's prebuilt `input-otp` keeps `cn-input-otp` unflattened too, so its groups have no gap; ours have the style's `gap-2`. The chevrons of `collapsible-file-tree` never turn upstream (`group-data-[state=open]` is Radix' attribute); ours do. Upstream's RTL headings render Arabic through the Geist stack (no Arabic glyphs, tofu); ours do the same.
- **Scheduling.** In `select-demo`, upstream's first outside focus guard misses `data-base-ui-inert` for one frame after the click (a render that has not committed yet); ours sets it at once.
- **Go and templ content.** The examples' people, avatars and texts stay in the Go and templ universe by the owner's decision on 2026-10-04 (`AGENTS.md`): `avatar-demo`, `empty-avatar-group`, `hover-card-demo`, `item-group`, under 0.4 % of the pixels.
- **Stacked radial charts.** Recharts 3.8.0 (shadcn's version, unchanged on Recharts main at 3.11 canary) leaves a `RadialBar` stack out of the angle axis domain and then clips the stacked segments to it: the demo's 570 and 1260 render 81.4 and 98.6 degrees, a third segment past the largest value no path at all. Ours spans the stack total like Recharts 2.15 (PR #618, owner's decision on 2026-10-04): 56.1 and 123.9 degrees.
- **Calendar locales.** react-day-picker formats with the date-fns locale object a page passes. Ours takes `Locale` as a code and carries date-fns' data for `en-US`, `ar-SA` and `fa-IR` only; every other locale formats through `Intl` (`lun.` where date-fns' `fr` writes `lu`). react-day-picker's `formatWeekdayName` and `formatMonthDropdown` formatters change the labels (issue #659).
- **No UI SDK.** shadcn's `ui-sdk` base and everything only it needs (its registry, its presets, the base picker in the docs and on `/create`) has no pendant, by the owner's decision (`plans/upstream-sync.md`).
- **Scripted chats, Shiki on the server.** Upstream's AI SDK chats are states rendered by templ and played by a small script with upstream's timing, and the server colors their code with upstream's Shiki themes, by the owner's rule on 2026-12-29 (`plans/upstream-sync.md`).
- **The /create dialog.** Upstream's prompt first installs the shadcn skill; there is no skill for shadcn-templ, so ours installs the CLI. Go has one toolchain and `init` one template, so there are no package manager tabs and no Template and Base grids. `init` has no flag for RTL or the pointer cursor, so the dialog has no switches for them.
- **`group/layout` only on designer pages.** Upstream's layout carries the class on every page. Ours only on `/create` and `/typeset`, where its rules match: elsewhere the browser restyled the whole page on every DOM change (910 ms each on the code block docs, 31 ms without it) and streaming examples stood still.
- **Closed panels stay in the DOM.** Base UI unmounts a closed collapsible panel or a hidden tab, ours is `hidden`. Nested collapsibles reset like upstream's, unless the panel has `KeepMounted`.
- **AI Elements in Go.** `prompt-input-demo` keeps files picked after typing; upstream loses them, its input is cleared before React reads it. `checkpoint-demo` ignores Restore for the 180 ms its reply streams; upstream mixes the two chats there. A disabled copy button of a streaming block already holds the whole text. The docs have no React-only parts (AI SDK helper, `useHighlightedCode`, migration from the AI SDK's elements), their "AI SDK" sections are Go.
- **Collapsible timing.** A panel's height starts to move one frame earlier than in React.
- **Newer lucide.** `components/icon` has newer icon data than upstream's `lucide-react`, some icons are drawn slightly differently (20 to 30 pixels each).
- **Lucide for tabler.** Where upstream renders `@tabler/icons-react` icons, ours renders the nearest lucide icon, by the owner's decision on 2026-10-04 (for now).

## Final run

`plans/upstream-sync.md` task 8, 2026-12-30, Chromium, against `parity/reference-vite` at the new pin, 595 examples (DOM, focus, scroll lock, pixels, errors per step):

- Desktop: 7974 checks, 7727 pass, 247 fail.
- Dark and 390x844 with touch: every example in both, the ones a memory shortage cut off run again afterwards.

The fails are the accepted differences above, two defects fixed and checked again (`table-rtl`, `sidebar-controlled`), the server component examples Vite renders as client components (`attachment-trigger`, `pagination-simple`, `sidebar-rsc`; they passed against the Next build below, upstream has not changed them), and hover states that depend on where the pointer was left (`tooltip-disabled`, `scroll-area-horizontal-demo`).

`behavior.mjs` 32 suites, `a11y.mjs` 30 checks, `escape.mjs`, `htmx.mjs`, `morph.mjs` and `boost.mjs` pass. `errors.mjs`: 913 pages without an error.

### Before that

`plans/parity-components.md` task 18, 2026-10-04, Chromium, against `parity/reference-next.sh` (the real `next build` of `apps/v4`): 557 examples, 5789 checks (DOM, focus, scroll lock, pixels, console and network errors per step), 5729 pass, 60 fail. Every fail is one of the accepted differences above, or an Escape step that passes alone and failed only with three compares in parallel (`alert-dialog-media`, `alert-dialog-small-media`, `dialog-demo`, `dialog-scrollable-content`, `sheet-no-close-button`, `drawer-nested`). `parity/errors.mjs`: 705 pages (every docs page and every preview), no page error, console error or warning, failed request or HTTP error.

Release run for `v2.0.0-beta.11`, 2026-10-04, after templ `v0.3.1070` regenerated every template: 5873 checks, 5820 pass, 53 fail, every fail an accepted difference above or a step that passes alone. `parity/errors.mjs`: 705 pages without an error.
