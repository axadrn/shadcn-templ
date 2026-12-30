---
title: Stack Trace
description: Displays a failed tool call and its stack frames.
---

<ComponentPreview styleName="base-rhea" name="stack-trace-demo" previewClassName="h-auto" />

Stack Trace is a line for a tool call that failed. The error is the title, like "Failed: TypeError". Open it for the stack frames, which can link to the file and line.

Stack Trace is built with `trace.Trace` with a `trace.Collapsible` for the frames.

## Installation

Stack Trace is built with the [Trace](/docs/components/trace) and [Code Block](/docs/components/code-block) components.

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
	"github.com/axadrn/shadcn-templ/v2/components/icon"
	"github.com/axadrn/shadcn-templ/v2/components/trace"
)
```

```templ showLineNumbers
@trace.Trace() {
	@trace.Collapsible() {
		@trace.CollapsibleTrigger() {
			@trace.Line(trace.LineProps{Status: trace.StatusError}) {
				@trace.Icon() {
					@icon.CircleX()
				}
				@trace.Title() {
					Failed: { message }
				}
			}
		}
		@trace.CollapsibleContent() {
			<div class="flex flex-col gap-2 rounded-md bg-muted p-3 font-mono text-xs">
				<p class="text-destructive">{ message }</p>
				<ol>
					for _, frame := range frames {
						<li class={ templ.KV("text-foreground", frame.Own()) }>
							{ frame.Func } ({ frame.File }:{ frame.Line })
						</li>
					}
				</ol>
			</div>
		}
	}
}
```

The title truncates, so repeat the full error at the top of the content. Frames from other modules stay muted, so your own frames stand out.

## Frame Links

Turn your own frames into links that open the file at the line. Fold the framework frames into a collapsible line of their own, so the frames you can fix come first.

<ComponentPreview styleName="base-rhea" name="stack-trace-frames" previewClassName="h-auto" />

## On the Server

An `error` in Go carries no stack, only its message. A tool that panics has one. Recover it where you call the tool:

```go showLineNumbers
// Frame is one call of a stack.
type Frame struct {
	Func string
	File string
	Line int
}

// Own reports whether the frame is in your module.
func (f Frame) Own() bool {
	return strings.HasPrefix(f.Func, "your-app/")
}

// runTool runs a tool. A panic becomes an error with its stack.
func runTool(tool func() (string, error)) (output string, frames []Frame, err error) {
	defer func() {
		if reason := recover(); reason != nil {
			err = fmt.Errorf("%v", reason)
			frames = panicFrames()
		}
	}()
	output, err = tool()
	return output, nil, err
}

func panicFrames() []Frame {
	// Skips runtime.Callers, this function, the deferred one and the panic.
	pcs := make([]uintptr, 32)
	calls := runtime.CallersFrames(pcs[:runtime.Callers(4, pcs)])
	var frames []Frame
	for {
		call, more := calls.Next()
		frames = append(frames, Frame{call.Function, call.File, call.Line})
		if !more {
			return frames
		}
	}
}
```

A stack shows file paths from your server, so only send it in development.

Map the other tool states as in [Tool](/docs/ai-elements/tool#states).

## API Reference

See [Trace](/docs/components/trace#api-reference).
