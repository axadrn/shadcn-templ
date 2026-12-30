---
title: Chain of Thought
description: Displays a summary that expands into the steps an agent took.
---

<ComponentPreview styleName="base-rhea" name="chain-of-thought-demo" previewClassName="h-auto" />

Chain of Thought is a summary line that expands into the steps an agent took. The summary says what happened, like "Researched in 3 steps". The steps sit inside it, each one a line of its own.

Chain of Thought is built with `trace.Trace` with a `trace.Collapsible` for the summary.

## Installation

Chain of Thought is built with the [Trace](/docs/components/trace), [Code Block](/docs/components/code-block) and [Badge](/docs/components/badge) components.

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
	@trace.Collapsible(trace.CollapsibleProps{DefaultOpen: true}) {
		@trace.CollapsibleTrigger() {
			@trace.Line() {
				@trace.Icon() {
					@icon.CircleCheck()
				}
				@trace.Title() {
					Researched in 3 steps
				}
			}
		}
		@trace.CollapsibleContent(trace.CollapsibleContentProps{KeepMounted: true}) {
			@trace.Trace() {
				@trace.Line() {
					@trace.Icon() {
						@icon.CircleCheck()
					}
					@trace.Title() {
						Read the build log for dpl_8Kx2
					}
				}
				@trace.Line() {
					@trace.Icon() {
						@icon.CircleCheck()
					}
					@trace.Title() {
						Searched the web for go build image cache key
					}
				}
				@trace.Line() {
					@trace.Icon() {
						@icon.CircleCheck()
					}
					@trace.Title() {
						Searched the code for cacheKey
					}
				}
			}
		}
	}
}
```

## Steps

Each step is a `trace.Line`. Set its `Status` and write the title in the matching tense.

| Step              | `Status`              | Title                           |
| ----------------- | --------------------- | ------------------------------- |
| Running           | `trace.StatusRunning` | Searching for …                 |
| Done, with detail | none                  | Searched for …                  |
| Done, links out   | none                  | Read the image package docs     |
| Failed            | `trace.StatusError`   | Failed to search for …          |

Add `KeepMounted` to the summary's `trace.CollapsibleContent`. Steps keep their open state when the summary closes.

## Search Results

When a step runs a web search, show the results as a `Badge` for each hostname in the step's content.

```templ showLineNumbers
@trace.CollapsibleContent(trace.CollapsibleContentProps{Class: "flex flex-wrap gap-1.5"}) {
	for _, source := range results {
		@badge.Badge(badge.Props{Variant: badge.VariantSecondary}) {
			{ source.Host() }
		}
	}
}
```

`Source` is the type on the [Sources](/docs/ai-elements/sources#on-the-server) page.

## On the Server

Render each tool call as a step. `running` is true while the agent calls tools and before the reply starts. Set the summary's status and title from the steps. The summary opens while the steps run, as in [Trace](/docs/components/trace#open-state).

```templ showLineNumbers
templ StepsView(id string, steps []Part, running bool) {
	{{ failed := slices.ContainsFunc(steps, func(p Part) bool { return p.State == "failed" }) }}
	{{ status := utils.IfElse(running, trace.StatusRunning, utils.IfElse(failed, trace.StatusError, "")) }}
	@trace.Collapsible(trace.CollapsibleProps{Attributes: templ.Attributes{"id": id}, DefaultOpen: running}) {
		@trace.CollapsibleTrigger() {
			@trace.Line(trace.LineProps{Status: status}) {
				@trace.Title() {
					if running {
						Researching
					} else {
						Researched in { len(steps) } steps
					}
				}
			}
		}
		@trace.CollapsibleContent(trace.CollapsibleContentProps{KeepMounted: true}) {
			@trace.Trace() {
				for _, step := range steps {
					@ToolLine(step, running)
				}
			}
		}
	}
}
```

`ToolLine` renders one tool call as a `trace.Line`, as in [Tool](/docs/ai-elements/tool#states). `Part` is the type from [Streaming](/docs/ai-elements#parts).

## API Reference

See [Trace](/docs/components/trace#api-reference).
