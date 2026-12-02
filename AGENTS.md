# AGENTS.md

- After making changes, **never run `templ generate` / `go tool templ generate` and never manually rebuild `*.min.js` component assets**, since both JS minification and generated `_templ.go` files are handled automatically by the normal development workflow (`task dev` / watchers).

## Plans
Shared plans live in `plans/`. Read `plans/README.md` before working on one.

## Components
Every component is the 1:1 pendant of shadcn's `bases/base/ui` on Base UI, at the pin in `plans/UPSTREAM.md`. Three rules:

1. **Go props are Base UI props.** Same names in Go casing (`Open`, `DefaultOpen`, `SideOffset`), plus the props shadcn's wrapper adds (`Variant`, `Size`, `Spacing`) and the pass-through `ID`, `Class`, `Attributes`. Value props only, no callbacks or refs. Only what a component or example uses; add a prop under its Base UI name when it is needed. A prop that is not in the Base UI reference does not exist. Controlled means the `Open` or `Value` pointer is set, uncontrolled means `DefaultOpen` or `DefaultValue`.
2. **The DOM is shadcn.** `data-slot` as shadcn renders it, the state attributes Base UI renders (`data-open`, `data-checked`, `data-disabled`, `data-side`, ...), role and ARIA as Base UI. `data-horizontal` and `data-vertical` in class strings are Tailwind variants for `data-orientation` (`assets/css/shadcn-tailwind.css`), never attributes. The JS finds parts by `data-slot` and reads state from those attributes. A trigger finds its popup or panel through the port marker `data-templ-controls` (the link Base UI keeps in its store), because Base UI renders `aria-controls` only while the popup or panel is open, and a tooltip trigger none at all. That also covers a part merged onto another component's element (the `render` prop pendant, e.g. a trigger on `sidebar.MenuButton`): the part's attributes carry its slot and win (`if _, ok := p.Attributes["data-slot"]; !ok`), only an element of a server component example keeps its own slot (`serverRendered`). Tooltip and hover card triggers name their popup in `data-templ-tooltip-trigger` and `data-templ-hover-card-trigger`, because one element can be a tooltip trigger and another component's trigger at once. Never select by `cn-*` classes, the site's inliner flattens them to utilities. No other selector attribute.
3. **A Base UI prop that is never rendered is `data-templ-<prop>`.** The kebab case of the Base UI prop name, on the element of the part that receives it (`data-templ-side-offset`, `data-templ-close-delay`). A name that is not a Base UI prop is not allowed. Port markers React keeps in memory (portal node, owner links) use the same prefix.

The project prefix is `templ` everywhere: `window.templ` for the shared JS API, `_templ*` for element expandos. The scroll lock sets Base UI's own `data-base-ui-scroll-locked`.

A change to how a component looks goes into every style, `assets/css/styles/style-*.css`, like shadcn's registry styles. One style left out looks old or broken.

## Examples
Every example is upstream's example 1:1 in structure, classes and DOM. Its people, avatars and texts stay in the Go and templ universe (`@templ`, `a-h`, `axadrn`, `joerdav` and their GitHub avatars) where upstream shows shadcn, Vercel or Next.js ones. Keep them, never swap in upstream's; the parity runs list them as accepted pixel differences (`plans/UPSTREAM.md`).

## Commits and releases

- Commits follow Conventional Commits: `feat:`, `fix:`, `docs:`, `chore:`, `refactor:`, `test:`, with an optional scope like `feat(cli):`. A short first line, then a sentence or two of why when it helps.
- Commits and pull requests carry no AI attribution: no `Co-Authored-By` for a tool, no "Generated with" line.
- Release notes follow one format, the same in shadcn-templ, moin and goilerplate, so the eye finds things fast. They are the GitHub release; the docs changelog stays announcements, like shadcn/ui's:
  - First line: `**In short:**` and one sentence, what is new and why to update.
  - Then these sections in this order, empty ones left out: `### New` (what you can do now), `### Changed` (what behaves differently; breaking changes start with **Breaking**), `### Fixed` (what was broken and works now), `### Removed` (what is gone, and what to use instead), `### Upgrade` (always there: how to update, the exact commands).
  - One bullet per thing: `- **Name**: one sentence of what the user gets.` Commands in backticks. What the user sees, never internals or commit hashes.

