---
title: Queue
description: Displays the agent's todo list, split into what is left and what is done.
---

<ComponentPreview styleName="base-rhea" name="queue-demo" previewClassName="h-auto" />

Queue is the agent's todo list. Todos sit in two sections, To do and Completed, and the icon on each todo shows its status. The agent updates the list as it works, so a todo moves from one section to the other when it is done.

Queue is built with `trace.Trace` with a `trace.Collapsible` for each section.

## Installation

Queue is built with the [Trace](/docs/components/trace) component.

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
				@trace.Icon() {
					@icon.ListTodo()
				}
				@trace.Title() {
					2 to do
				}
			}
		}
		@trace.CollapsibleContent() {
			@trace.Trace() {
				@trace.Line() {
					@trace.Icon() {
						@icon.Circle()
					}
					@trace.Title() {
						Update the registry snapshots
					}
				}
				@trace.Line() {
					@trace.Icon() {
						@icon.Circle()
					}
					@trace.Title() {
						Add tests for the combobox
					}
				}
			}
		}
	}
	@trace.Collapsible() {
		@trace.CollapsibleTrigger() {
			@trace.Line() {
				@trace.Icon() {
					@icon.ListChecks()
				}
				@trace.Title() {
					1 completed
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
						Add a changeset
					}
				}
			}
		}
	}
}
```

## Descriptions

A todo with a description is a `trace.Collapsible` that opens to show it. A todo without one stays a `trace.Line`.

<ComponentPreview styleName="base-rhea" name="queue-descriptions" previewClassName="h-auto" />

```templ showLineNumbers
@trace.Collapsible() {
	@trace.CollapsibleTrigger() {
		@trace.Line() {
			@trace.Icon() {
				@icon.Circle()
			}
			@trace.Title() {
				Fix the focus ring on the select trigger
			}
		}
	}
	@trace.CollapsibleContent() {
		It is clipped by overflow-hidden on the field.
	}
}
```

## On the Server

The agent writes its todos with a tool, `writeTodos` in this example. Each call sends the whole list, so render the last call and skip one whose input is still streaming.

```go showLineNumbers
type Todo struct {
	Content string `json:"content"`
	Status  string `json:"status"` // "pending", "in_progress" or "completed"
}

// parseTodos reads the input of a finished writeTodos call.
func parseTodos(input []byte) ([]Todo, error) {
	var call struct {
		Todos []Todo `json:"todos"`
	}
	err := json.Unmarshal(input, &call)
	return call.Todos, err
}
```

Map each todo status to a section, an icon and a `trace.Line` status. Set `trace.StatusRunning` on the todo in progress only while the reply streams, so its title stops shimmering when the agent stops.

| Todo status   | Section   | Icon               | `trace.Line` status                            |
| ------------- | --------- | ------------------ | ---------------------------------------------- |
| `pending`     | To do     | `icon.Circle`      | none                                           |
| `in_progress` | To do     | `icon.CircleDot`   | `trace.StatusRunning` while the reply streams  |
| `completed`   | Completed | `icon.CircleCheck` | none                                           |

## API Reference

See [Trace](/docs/components/trace#api-reference).
