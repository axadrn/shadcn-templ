---
title: Trace
description: The building block for reasoning, tool calls, sources and more.
---

<ComponentPreview styleName="base-rhea" name="trace-demo" previewClassName="h-auto" />

`Trace` is a list of lines. Each line has an icon, a title, and an optional description and status. A line can expand to show more detail, link to a page, or open a dialog or sheet.

Every line has the same shape, so reasoning, tool calls, sources and plans built from `Trace` look and behave the same.

Use `Trace` for the steps an agent takes, like calling a tool, running a subagent or editing a file. Use [Message](/docs/components/message) for its reply, and [Marker](/docs/components/marker) for notes and dividers between turns.

## Built with Trace

Every pattern below is a composition of `Trace` parts. See [AI Elements](/docs/ai-elements) for examples and code.

| Pattern                                                | Shows                                                            |
| ------------------------------------------------------ | ---------------------------------------------------------------- |
| [Chain of Thought](/docs/ai-elements/chain-of-thought) | A summary that expands into the steps behind it.                 |
| [Plan](/docs/ai-elements/plan)                         | The steps the agent plans to take, and how far it has got.       |
| [Queue](/docs/ai-elements/queue)                       | The agent's todo list, split into what is left and what is done. |
| [Reasoning](/docs/ai-elements/reasoning)               | The agent's thinking as it streams.                              |
| [Sources](/docs/ai-elements/sources)                   | The links the agent used for a reply.                            |
| [Stack Trace](/docs/ai-elements/stack-trace)           | A failed tool call and its stack frames.                         |
| [Subagent](/docs/ai-elements/subagent)                 | A subagent run, with its tool calls and result.                  |
| [Task](/docs/ai-elements/task)                         | The steps the agent takes, as it takes them.                     |
| [Terminal](/docs/ai-elements/terminal)                 | A command the agent runs, with its output as it streams.         |
| [Test Results](/docs/ai-elements/test-results)         | A test run by the agent, with its suites and failures.           |
| [Tool](/docs/ai-elements/tool)                         | A tool call the agent makes, from input to output.               |

## Installation

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add trace
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add collapsible
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="trace" title="components/trace/trace.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

```go showLineNumbers
import (
	"github.com/axadrn/shadcn-templ/v2/components/icon"
	"github.com/axadrn/shadcn-templ/v2/components/trace"
)
```

Use a `trace.Line` for a single step:

```templ showLineNumbers
@trace.Trace() {
	@trace.Line() {
		@trace.Icon() {
			@icon.Search()
		}
		@trace.Title() {
			Searched for minimumReleaseAge
		}
	}
}
```

Put the line in a `trace.Collapsible` to show more detail when it expands:

```templ showLineNumbers
@trace.Trace() {
	@trace.Collapsible() {
		@trace.CollapsibleTrigger() {
			@trace.Line() {
				@trace.Icon() {
					@icon.Terminal()
				}
				@trace.Title() {
					Ran node --version
				}
			}
		}
		@trace.CollapsibleContent() {
			v24.18.0
		}
	}
}
```

## Composition

Use the following composition to build a trace line:

```text
trace.Trace
└── trace.Line
    ├── trace.Icon
    ├── trace.Title
    ├── trace.Description
    └── trace.Icon
```

Put the line in a `trace.Collapsible` to show more detail when it expands:

```text
trace.Trace
└── trace.Collapsible
    ├── trace.CollapsibleTrigger
    │   └── trace.Line
    └── trace.CollapsibleContent
```

`trace.Line` is always the line. To make a line do something, wrap it in that thing's trigger.

## Features

- One row for reasoning, tool calls, sources, plans and tasks
- Rows that expand, link out, or open a dialog, sheet, drawer or popover
- `running`, `error` and `pending` states, with a shimmer while running
- Nested rows, so a summary expands into steps and a step into its output
- Rendered on the server, so it works with the output of any model
- Keyboard and screen reader support from the trigger that wraps each row
- Customizable styling through the `Class` prop on every part

## Trace Line

Use a `trace.Line` on its own for a step with no detail to show. It reads as plain text.

<ComponentPreview styleName="base-rhea" name="trace-static" previewClassName="h-auto" />

## Status

Set `Status` on `trace.Line` when a step is running, has failed or hasn't started yet.

<ComponentPreview styleName="base-rhea" name="trace-status" previewClassName="h-auto" />

| Status          | Use for                                                                       |
| --------------- | ----------------------------------------------------------------------------- |
| none            | Work that is done: "Ran pnpm install".                                        |
| `StatusError`   | Work that failed. Say so in the title: "Failed to run pnpm lint".             |
| `StatusRunning` | Work in progress. Write the title in the present tense: "Running pnpm build". |
| `StatusPending` | Work that has not started, such as a plan step: "Run pnpm test".              |

## Description

Put secondary text such as a diff stat, a duration or a count in a `trace.Description` after the `trace.Title`. It does not truncate.

<ComponentPreview styleName="base-rhea" name="trace-description" previewClassName="h-auto" />

## Collapsible

Put the line in a `trace.Collapsible` to show more detail when it expands. The `trace.Line` goes inside `trace.CollapsibleTrigger` and the detail in `trace.CollapsibleContent`.

<ComponentPreview styleName="base-rhea" name="trace-collapsible" previewClassName="h-auto" />

## Open State

Rows start closed. Use `DefaultOpen` on `trace.Collapsible` to start open, or `Open` to control a row.

<ComponentPreview styleName="base-rhea" name="trace-open" previewClassName="h-auto" />

A controlled row does not open on its own. It dispatches `collapsible-open-change` with the next state, and your page sets it:

```templ showLineNumbers
@trace.Collapsible(trace.CollapsibleProps{Attributes: templ.Attributes{"id": "build"}, Open: utils.Ptr(false)}) {
	@trace.CollapsibleTrigger() {
		@trace.Line() {
			@trace.Title() {
				Ran pnpm build
			}
		}
	}
	@trace.CollapsibleContent() {
		{ text }
	}
}
```

```js showLineNumbers
document.getElementById("build").addEventListener("collapsible-open-change", (event) => {
  window.templ.collapsible.setOpen(event.target, event.detail.open)
})
```

To open a row while it streams and let the reader's click win, render it with `DefaultOpen: running` and close it with `setOpen` when the work is done, unless the reader has clicked it. [Streaming](/docs/ai-elements#browser) has the script.

## Link

Wrap the `trace.Line` in an anchor. For a new tab, use an arrow-up-right icon and sr-only "(opens in a new tab)".

<ComponentPreview styleName="base-rhea" name="trace-link" previewClassName="h-auto" />

```templ showLineNumbers
<a href="https://docs.astro.build" target="_blank" rel="noreferrer">
	@trace.Line() {
		@trace.Title() {
			Install Astro<span class="sr-only">{ " (opens in a new tab)" }</span>
		}
		@trace.Icon() {
			@icon.ArrowUpRight()
		}
	}
</a>
```

## Dialog

Put the `trace.Line` in a button with the dialog's trigger attributes. The dialog owns its open state, Escape and focus return.

<ComponentPreview styleName="base-rhea" name="trace-dialog" previewClassName="h-auto" />

```templ showLineNumbers
@dialog.Dialog() {
	<button type="button" { dialog.Trigger(ctx)... }>
		@trace.Line() {
			@trace.Title() {
				Searched the web for cache keys
			}
			@trace.Icon() {
				@icon.ChevronRight()
			}
		}
	</button>
	@dialog.Content() {
		// the results
	}
}
```

## Sheet

The same shape as the dialog. Drawer and Popover work the same way.

<ComponentPreview styleName="base-rhea" name="trace-sheet" previewClassName="h-auto" />

## Group

Put rows that sit next to each other in a `trace.Trace`. It also styles any trigger or link that wraps a `trace.Line`.

<ComponentPreview styleName="base-rhea" name="trace-group" previewClassName="h-auto" />

## Sources

A collapsible row whose detail is a `Trace` of link rows.

<ComponentPreview styleName="base-rhea" name="trace-sources" previewClassName="h-auto" />

See [Sources](/docs/ai-elements/sources) for more examples.

## Chain of Thought

A chain of thought is a collapsible row with step rows inside. Set the parent's status and title from its children.

<ComponentPreview styleName="base-rhea" name="trace-steps" previewClassName="h-auto" />

See [Chain of Thought](/docs/ai-elements/chain-of-thought) and [Task](/docs/ai-elements/task) for more examples.

## Commit

A commit is a collapsible row with a line for each changed file. Say what changed in the title, Added, Edited or Deleted, and put the line counts in the description. Each file opens its diff in a [Sheet](#sheet).

<ComponentPreview styleName="base-rhea" name="trace-commit" previewClassName="h-auto" />

## Whole Turn

Three levels: the turn, a summary, and the rows. Text between steps sits between two `Trace` lists.

<ComponentPreview styleName="base-rhea" name="trace-turn" previewClassName="h-auto" />

## Reasoning

Render the thinking of a model. The row is a `trace.Line` until the first text arrives. See [Open State](#open-state).

<ComponentPreview styleName="base-rhea" name="trace-thinking" previewClassName="h-auto" />

See [Reasoning](/docs/ai-elements/reasoning) for more examples.

## Tool

Render the tool calls of an agent. Map the state of a call as in [Tool](/docs/ai-elements/tool#states).

<ComponentPreview styleName="base-rhea" name="trace-tool-calls" previewClassName="h-auto" />

See [Tool](/docs/ai-elements/tool) for more examples.

## Accessibility

`Trace` adds no roles of its own. Each line gets its semantics from the element that wraps it.

- A `trace.Line` on its own is a `span`. It is read as text and is not a tab stop.
- Put it in a `trace.CollapsibleTrigger` and it becomes a button with `aria-expanded`. Put it in a link, or in the trigger for a dialog or sheet, and it takes the keyboard and focus behavior of that element.
- `trace.Icon` is hidden from assistive tech, so `trace.Title` is the accessible name. Write it as a sentence that says what happened, like "Edited trace.templ", not just "trace.templ".
- When a link opens a new tab, add "(opens in a new tab)" to the title with `sr-only`.
- Status is shown with color and motion, so put it in the title too. Write "Running pnpm build" while it runs and "Failed to run pnpm build" when it errors.
- The shimmer on a running title stops when the reader prefers reduced motion. The title still says what is happening.
- Inside a [Message Scroller](/docs/components/message-scroller), each line is announced once when it is added.
- `trace.CollapsibleContent` mutes its text. If you put a block with a muted background inside it, give the block `text-foreground` so it keeps its contrast. `CodeBlock` sets its own text color.

## API Reference

Every part also takes `ID` and `Attributes`, except `trace.CollapsibleContent`, which takes no `ID`. The `ID` of `trace.Collapsible` is the ID of its panel, as the trigger points to it. For an ID on the row, set `id` in its `Attributes`.

### Trace

A list of rows. It also styles any trigger or link that wraps a `trace.Line`.

| Prop    | Type     | Default | Description                              |
| ------- | -------- | ------- | ---------------------------------------- |
| `Class` | `string` | -       | Additional classes to apply to the list. |

### Line

One line: an icon and a title. It is a span, so it is not a button or a tab stop. Put it in a trigger or a link to make it do something.

| Prop     | Type                                            | Default | Description                              |
| -------- | ----------------------------------------------- | ------- | ---------------------------------------- |
| `Status` | `StatusRunning \| StatusError \| StatusPending` | -       | The state of the work the line reports.  |
| `Class`  | `string`                                        | -       | Additional classes to apply to the line. |

### Icon

A decorative icon slot, hidden from assistive tech. Before the title it names the action; after it, it is the indicator.

| Prop    | Type     | Default | Description                                   |
| ------- | -------- | ------- | --------------------------------------------- |
| `Class` | `string` | -       | Additional classes to apply to the icon slot. |

### Title

One sentence on one line. It truncates and shimmers while the line is running.

| Prop    | Type     | Default | Description                               |
| ------- | -------- | ------- | ----------------------------------------- |
| `Class` | `string` | -       | Additional classes to apply to the title. |

### Description

Secondary text after the title, such as a count or a duration. It does not truncate.

| Prop    | Type     | Default | Description                                     |
| ------- | -------- | ------- | ----------------------------------------------- |
| `Class` | `string` | -       | Additional classes to apply to the description. |

### Collapsible

A row that expands. Its props are the props of [`Collapsible`](/docs/components/collapsible).

| Prop          | Type     | Default | Description                                                                      |
| ------------- | -------- | ------- | -------------------------------------------------------------------------------- |
| `Open`        | `*bool`  | -       | The controlled open state. Handle `collapsible-open-change` to change it.        |
| `DefaultOpen` | `bool`   | `false` | Whether the row starts open.                                                     |
| `Disabled`    | `bool`   | `false` | Whether the row ignores clicks.                                                  |
| `Class`       | `string` | -       | Additional classes to apply to the row.                                          |

### CollapsibleTrigger

The button that opens and closes the row. Put a `trace.Line` inside it. It adds a chevron after the line.

| Prop    | Type     | Default | Description                                 |
| ------- | -------- | ------- | ------------------------------------------- |
| `Class` | `string` | -       | Additional classes to apply to the trigger. |

### CollapsibleContent

The detail of a row that expands. Its children are back at their default when the row closes, unless you set `KeepMounted`.

| Prop          | Type               | Default | Description                                                                  |
| ------------- | ------------------ | ------- | ---------------------------------------------------------------------------- |
| `KeepMounted` | `bool`             | `false` | Keep the detail as it is while closed, so nested rows keep their open state. |
| `Class`       | `string`           | -       | Additional classes to apply to the content.                                  |
| `Attributes`  | `templ.Attributes` | -       | Attributes for the panel, the element that expands.                          |
