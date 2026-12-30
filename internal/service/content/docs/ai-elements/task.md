---
title: Task
description: Displays the steps the agent takes, as it takes them.
---

<ComponentPreview styleName="base-rhea" name="task-demo" previewClassName="h-auto" />

Task is a piece of work the agent is doing, such as finding the project files or updating a page. Each step, like a search, a read or an edit, appears under the task when the agent takes it.

Task is built with `trace.Trace` with a `trace.Collapsible` for each task.

## Task or Plan

Both are a list of steps under a collapsible line. The difference is when the steps are known.

Use [Plan](/docs/ai-elements/plan) when the agent decides the steps before it starts. Use Task when the steps come from the work itself, and the agent only knows the next one once it has taken the last.

|               | Plan                                   | Task                                            |
| ------------- | -------------------------------------- | ----------------------------------------------- |
| Steps         | Every step, from the start             | Each step, once the agent takes it              |
| Pending steps | Yes, waiting their turn                | None                                            |
| Title         | The goal, with progress: "2 of 4 done" | What the agent is doing, then what it did       |
| Per reply     | One plan                               | One or more tasks, each closing when it is done |

## Installation

Task is built with the [Trace](/docs/components/trace) component.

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
			@trace.Line() {
				@trace.Title() {
					Found the project files
				}
			}
		}
		@trace.CollapsibleContent(trace.CollapsibleContentProps{KeepMounted: true}) {
			@trace.Trace() {
				@trace.Line() {
					@trace.Icon() {
						@icon.Search()
					}
					@trace.Title() {
						Searched for ui/home.templ
					}
				}
				<a href="/files/ui/home.templ">
					@trace.Line() {
						@trace.Icon() {
							@icon.FileText()
						}
						@trace.Title() {
							Read ui/home.templ
						}
					}
				</a>
			}
		}
	}
}
```

## Status

Set the task's status from its steps. Write the title in the present tense while the task runs, and in the past tense once it is done.

| Steps                   | `Status`              | Title                              |
| ----------------------- | --------------------- | ---------------------------------- |
| A step is still running | `trace.StatusRunning` | Updating the page metadata         |
| A step failed           | `trace.StatusError`   | Failed to update the page metadata |
| Every step is done      | none                  | Updated the page metadata          |

Put several tasks in one `Trace`. Keep the running task open, and close each task once it is done.

## On the Server

Give each task its own ID and send it again with every new step. The browser replaces the element with the same ID, so the task updates in place.

```go showLineNumbers
type Task struct {
	ID    string
	Title string
	Steps []Part
}

// Status is the status of the task's line, from its steps.
func (t Task) Status() trace.Status {
	var status trace.Status
	for _, step := range t.Steps {
		switch step.State {
		case "running":
			return trace.StatusRunning
		case "failed":
			status = trace.StatusError
		}
	}
	return status
}
```

See [Streaming](/docs/ai-elements#streaming) for the handler and the script.

## API Reference

See [Trace](/docs/components/trace#api-reference).
