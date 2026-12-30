---
title: Terminal
description: Displays a command the agent runs, with its output as it streams.
---

<ComponentPreview styleName="base-rhea" name="terminal-demo" previewClassName="h-auto" />

Terminal is a shell command the agent runs, such as a lint, a test run or a build. The line shows the command, and its output streams in underneath while it runs.

Terminal is built with `trace.Trace` with a `trace.Collapsible` for each command.

## Installation

Terminal is built with the [Trace](/docs/components/trace) and [Code Block](/docs/components/code-block) components.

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
					Ran task build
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

## Exit Code

A command that exits with any code other than `0` failed. Set `Status: trace.StatusError`.

<ComponentPreview styleName="base-rhea" name="terminal-error" previewClassName="h-auto" />

| Command                  | `Status`              | Title                        |
| ------------------------ | --------------------- | ---------------------------- |
| Running                  | `trace.StatusRunning` | Running task build           |
| Exited with `0`          | none                  | Ran task build               |
| Exited with another code | `trace.StatusError`   | task lint exited with code 1 |

The command is a tool call, so its states map the same way as in [Tool](/docs/ai-elements/tool#states).

## Open While Running

Open the line once the first output arrives, so the output is visible while the command runs. Leave it open or closed after that, as in [Trace](/docs/components/trace#open-state).

## On the Server

Send the output while the command runs. `Stream` and `Part` are the types from [Streaming](/docs/ai-elements#streaming): the first line of output renders the part again as a collapsible, the next ones are added to its text.

```go showLineNumbers
func runCommand(ctx context.Context, stream Stream, part Part) error {
	if err := stream.Put(part); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "sh", "-c", part.Input)
	output, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return err
	}
	lines := bufio.NewScanner(output)
	for lines.Scan() {
		if err := stream.Write(&part, lines.Text()+"\n"); err != nil {
			cmd.Wait()
			return err
		}
	}
	part.State = "done"
	if err := cmd.Wait(); err != nil {
		part.State = "failed"
	}
	return stream.Put(part)
}
```

Only run commands the person has approved, as in [Confirmation](/docs/ai-elements/confirmation), or run them in a sandbox.

## API Reference

See [Trace](/docs/components/trace#api-reference).
