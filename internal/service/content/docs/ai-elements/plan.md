---
title: Plan
description: Displays the steps the agent plans to take, and how far it has got.
---

<ComponentPreview styleName="base-rhea" name="plan-demo" previewClassName="h-auto" />

Plan is the list of steps the agent decides on before it starts, such as the steps of a migration. Each step is done, running or pending, and the title counts how many are done.

Plan is built with `trace.Trace` with a `trace.Collapsible` for the plan.

When the steps are not known up front, use [Task](/docs/ai-elements/task#task-or-plan) instead.

## Installation

Plan is built with the [Trace](/docs/components/trace) component.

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
	@trace.Collapsible(trace.CollapsibleProps{DefaultOpen: true}) {
		@trace.CollapsibleTrigger() {
			@trace.Line(trace.LineProps{Status: trace.StatusRunning}) {
				@trace.Icon() {
					@icon.Route()
				}
				@trace.Title() {
					Plan: migrate to templ
				}
				@trace.Description() {
					2 of 5 done
				}
			}
		}
		@trace.CollapsibleContent() {
			@trace.Trace() {
				@trace.Line() {
					@trace.Icon() {
						@icon.CircleCheck()
					}
					@trace.Title() {
						Replace html/template imports
					}
				}
				@trace.Line(trace.LineProps{Status: trace.StatusRunning}) {
					@trace.Icon() {
						@icon.CircleDot()
					}
					@trace.Title() {
						Rename .gohtml to .templ
					}
				}
				@trace.Line(trace.LineProps{Status: trace.StatusPending}) {
					@trace.Icon() {
						@icon.Circle()
					}
					@trace.Title() {
						Run the type checker
					}
				}
			}
		}
	}
}
```

## Details

Put a description above the steps, inside `trace.CollapsibleContent`.

<ComponentPreview styleName="base-rhea" name="plan-description" previewClassName="h-auto" />

## On the Server

Render the plan from its steps and send it with a fixed ID. When a step changes, send the plan again. The browser replaces the element with the same ID, so it updates in place.

```go showLineNumbers
type Plan struct {
	ID    string
	Title string
	Steps []Step
}

type Step struct {
	Title string
	State string // "pending", "running" or "done"
}

// Done counts the finished steps.
func (p Plan) Done() int {
	done := 0
	for _, step := range p.Steps {
		if step.State == "done" {
			done++
		}
	}
	return done
}
```

## API Reference

See [Trace](/docs/components/trace#api-reference).
