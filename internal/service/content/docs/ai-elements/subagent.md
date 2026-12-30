---
title: Subagent
description: Displays a subagent run, with its tool calls and result.
---

<ComponentPreview styleName="base-rhea" name="subagent-demo" previewClassName="h-auto" />

Subagent is a line for work the agent hands to a subagent. The run is the title, like "Ran the research agent". Open it for the tool calls the subagent made and what it found.

Subagent is built with `trace.Trace` with a `trace.Collapsible` for the run and a nested `trace.Trace` for its tool calls.

## Installation

Subagent is built with the [Trace](/docs/components/trace), [Code Block](/docs/components/code-block) and [Badge](/docs/components/badge) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add trace code-block badge
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add collapsible code-block badge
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

```templ showLineNumbers
@trace.Trace() {
	@trace.Collapsible() {
		@trace.CollapsibleTrigger() {
			@trace.Line() {
				@trace.Icon() {
					@icon.CircleCheck()
				}
				@trace.Title() {
					Ran the research agent
				}
			}
		}
		@trace.CollapsibleContent(trace.CollapsibleContentProps{KeepMounted: true, Class: "flex flex-col gap-3"}) {
			@trace.Trace() {
				@trace.Line() {
					@trace.Icon() {
						@icon.CircleCheck()
					}
					@trace.Title() {
						Ran grep -rn cacheKey scripts
					}
				}
			}
			<p>The cache is keyed on the commit SHA.</p>
		}
	}
}
```

## Running

While the subagent runs, the line has `Status: trace.StatusRunning` and its content shows the tool calls so far. Add the result when the subagent finishes.

<ComponentPreview styleName="base-rhea" name="subagent-running" previewClassName="h-auto" />

## Details

Put the task the subagent was given at the top of the content, with its model and tools as [Badge](/docs/components/badge) items. Show how long it ran in a `trace.Description` after the title.

<ComponentPreview styleName="base-rhea" name="subagent-details" previewClassName="h-auto" />

## On the Server

A subagent is a tool that has parts of its own. Render the tool part as the line and the subagent's parts as the nested `Trace`. Map each nested tool part as in [Tool](/docs/ai-elements/tool#states). Send the line again whenever the subagent adds a part.

| State                                        | `trace.Line` status                           | Title           |
| -------------------------------------------- | --------------------------------------------- | --------------- |
| `"running"`                                  | `trace.StatusRunning` while the reply streams | Running …       |
| `"done"`                                     | none                                          | Ran …           |
| `"failed"`, or `"running"` after the stream  | `trace.StatusError`                           | Failed to run … |

## API Reference

See [Trace](/docs/components/trace#api-reference).
