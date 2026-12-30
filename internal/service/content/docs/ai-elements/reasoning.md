---
title: Reasoning
description: Displays the agent's thinking as it streams.
---

<ComponentPreview styleName="base-rhea" name="reasoning-demo" previewClassName="h-auto" />

Reasoning is a line for the agent's thinking. It reads "Thinking" and opens while the model thinks, then reads "Thought" and closes when it is done. The thinking itself sits inside, and the line can show how long it took.

Reasoning is built with `trace.Trace` with a `trace.Collapsible` for the thinking.

## Installation

Reasoning is built with the [Trace](/docs/components/trace) component.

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

```templ showLineNumbers
@trace.Trace() {
	@trace.Collapsible() {
		@trace.CollapsibleTrigger() {
			@trace.Line() {
				@trace.Icon() {
					@icon.CircleCheck()
				}
				@trace.Title() {
					Thought
				}
			}
		}
		@trace.CollapsibleContent(trace.CollapsibleContentProps{Class: "whitespace-pre-wrap"}) {
			{ text }
		}
	}
}
```

## Duration

Measure the thinking on the server and show it in a `trace.Description` after the title.

<ComponentPreview styleName="base-rhea" name="reasoning-duration" previewClassName="h-auto" />

```templ showLineNumbers
@trace.Line() {
	@trace.Icon() {
		@icon.CircleCheck()
	}
	@trace.Title() {
		Thought
	}
	@trace.Description() {
		{ seconds }s
	}
}
```

## On the Server

Render each reasoning part as a line. It starts as a plain `trace.Line` and becomes a `trace.Collapsible` once text arrives, so there is nothing to open before the model has written anything. It opens while the model thinks and closes when it finishes. If the person opens or closes it, their choice wins. See [Open State](/docs/components/trace#open-state).

```templ showLineNumbers
templ ReasoningLine(part Part, streaming bool) {
	{{ running := streaming && part.State == "running" }}
	if part.Text == "" {
		@reasoningTitle(part.ID, running)
	} else {
		@trace.Collapsible(trace.CollapsibleProps{Attributes: templ.Attributes{"id": part.ID}, DefaultOpen: running}) {
			@trace.CollapsibleTrigger() {
				@reasoningTitle("", running)
			}
			@trace.CollapsibleContent(trace.CollapsibleContentProps{Class: "whitespace-pre-wrap"}) {
				{ part.Text }
			}
		}
	}
}

templ reasoningTitle(id string, running bool) {
	@trace.Line(trace.LineProps{ID: id, Status: utils.IfElse(running, trace.StatusRunning, "")}) {
		@trace.Icon() {
			if running {
				@icon.LoaderCircle(icon.Props{Class: "animate-spin"})
			} else {
				@icon.CircleCheck()
			}
		}
		@trace.Title() {
			{ utils.IfElse(running, "Thinking", "Thought") }
		}
	}
}
```

```templ showLineNumbers
@trace.Trace() {
	for _, part := range reply.Parts {
		if part.Type == "reasoning" {
			@ReasoningLine(part, streaming)
		}
	}
}
```

Some models send several reasoning parts in one message. Each one is a line in the same `Trace`. See [Streaming](/docs/ai-elements#streaming) for how the parts reach the browser.

## API Reference

See [Trace](/docs/components/trace#api-reference).
