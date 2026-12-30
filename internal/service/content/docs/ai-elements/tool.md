---
title: Tool
description: Displays a tool call the agent makes, from input to output.
---

<ComponentPreview styleName="base-rhea" name="tool-demo" previewClassName="h-auto" />

Tool is a tool call the agent makes, such as running a command or reading a file. The line follows the call from input to output, including errors and calls that wait for approval.

Tool is built with `trace.Trace` with a `trace.Collapsible` for each call that has output.

## Installation

Tool is built with the [Trace](/docs/components/trace) and [Code Block](/docs/components/code-block) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add trace code-block
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add collapsible code-block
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
	"github.com/axadrn/shadcn-templ/v2/components/codeblock"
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
					@icon.Terminal()
				}
				@trace.Title() {
					Ran git status --short
				}
			}
		}
		@trace.CollapsibleContent() {
			@codeblock.CodeBlock(codeblock.Props{Size: codeblock.SizeSm}) {
				@codeblock.Content(codeblock.ContentProps{Wrap: true, Class: "max-h-64"}) {
					{ output }
				}
			}
		}
	}
}
```

## States

Trace does not read tool parts. Map each part's `State` to a `Status` and a title.

<ComponentPreview styleName="base-rhea" name="tool-states" previewClassName="h-auto" />

| Tool part state                     | `Status`                                      | Title                                                                          |
| ----------------------------------- | --------------------------------------------- | ------------------------------------------------------------------------------ |
| `"running"`                         | `trace.StatusRunning` while the reply streams | Running …                                                                      |
| `"running"` after the stream stops  | `trace.StatusError`                           | Failed to run …                                                                |
| `"approval"`                        | -                                             | Not a line. An `item.Item` outside `trace.Trace` with Approve and Deny buttons. |
| `"done"`                            | none                                          | Ran …                                                                          |
| `"failed"`                          | `trace.StatusError`                           | Failed to run …                                                                |
| `"denied"`                          | none                                          | Denied …                                                                       |

A tool is a plain `trace.Line` while it runs, and a `trace.Collapsible` once its output arrives. `Part` is the type from [Streaming](/docs/ai-elements#parts).

```templ showLineNumbers
templ ToolLine(part Part, streaming bool) {
	{{ running := streaming && part.State == "running" }}
	{{ failed := part.State == "failed" || part.State == "running" && !streaming }}
	{{ status := utils.IfElse(running, trace.StatusRunning, utils.IfElse(failed, trace.StatusError, "")) }}
	{{ verb := "Ran" }}
	switch {
		case running:
			{{ verb = "Running" }}
		case failed:
			{{ verb = "Failed to run" }}
		case part.State == "denied":
			{{ verb = "Denied" }}
	}
	if part.Text == "" {
		@toolTitle(part.ID, status, verb+" "+part.Input)
	} else {
		@trace.Collapsible(trace.CollapsibleProps{Attributes: templ.Attributes{"id": part.ID}, DefaultOpen: running}) {
			@trace.CollapsibleTrigger() {
				@toolTitle("", status, verb+" "+part.Input)
			}
			@trace.CollapsibleContent() {
				@codeblock.CodeBlock(codeblock.Props{Size: codeblock.SizeSm}) {
					@codeblock.Content(codeblock.ContentProps{Wrap: true, Class: "max-h-64"}) {
						{ part.Text }
					}
				}
			}
		}
	}
}

templ toolTitle(id string, status trace.Status, title string) {
	@trace.Line(trace.LineProps{ID: id, Status: status}) {
		@trace.Icon() {
			@icon.Terminal()
		}
		@trace.Title() {
			{ title }
		}
	}
}
```

```templ showLineNumbers
@trace.Trace() {
	for _, part := range reply.Parts {
		if part.Type == "tool" {
			@ToolLine(part, streaming)
		}
	}
}
```

A tool that waits for something outside the reply, such as a job in a queue, stays `"running"` after the stream stops. Treat it as waiting, not failed.

## Output in a Sheet

For long output, put the `trace.Line` in a `<button>` with `sheet.Trigger(ctx)` and show the output in the sheet.

<ComponentPreview styleName="base-rhea" name="tool-sheet" previewClassName="h-auto" />

See [Trace](/docs/components/trace#dialog).

## Approval

A pending approval is a question for the person, not a step the agent took, so it sits outside `Trace` as an `Item`. Once the person answers, the tool goes back to being a line. See [Confirmation](/docs/ai-elements/confirmation).

<ComponentPreview styleName="base-rhea" name="tool-approval" previewClassName="h-auto" />

```templ showLineNumbers
if part.State == "approval" {
	@ConfirmationItem(part)
} else {
	@ToolLine(part, streaming)
}
```

`ConfirmationItem` is on the [Confirmation](/docs/ai-elements/confirmation#usage) page. The tool waits on the server until its form arrives.

## API Reference

See [Trace](/docs/components/trace#api-reference).
