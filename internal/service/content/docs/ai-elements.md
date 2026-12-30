---
title: AI Elements
description: Patterns for agentic interfaces, built from shadcn-templ components.
---

AI Elements are patterns for building agentic interfaces. Each one is a composition of shadcn-templ components that you copy into your project. There is no package to install. The code is yours.

A [Chat](/docs/ai-elements/chat) is a list of [Message](/docs/ai-elements/message) turns inside a [Message Scroller](/docs/components/message-scroller). The steps an agent takes inside a turn, like [Reasoning](/docs/ai-elements/reasoning), [Tool](/docs/ai-elements/tool) and [Plan](/docs/ai-elements/plan), are built on [Trace](/docs/components/trace), so every step has the same shape.

**Building a chatbot?** Start with [Streaming](#streaming). It shows how a Go server renders a reply while the model writes it.

## Patterns

<div class="mt-6 grid gap-4 sm:grid-cols-2">

<LinkedCard href="/docs/ai-elements/chain-of-thought" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Chain of Thought</div>
<div class="leading-relaxed text-muted-foreground">A summary that expands into the steps an agent took.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/chat" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Chat</div>
<div class="leading-relaxed text-muted-foreground">The thread. Message Scroller keeps your place while the reply streams.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/checkpoint" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Checkpoint</div>
<div class="leading-relaxed text-muted-foreground">A point in the conversation you can return to.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/confirmation" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Confirmation</div>
<div class="leading-relaxed text-muted-foreground">A prompt to approve or deny a tool before it runs.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/context" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Context</div>
<div class="leading-relaxed text-muted-foreground">How much of the context window the conversation has used.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/file-tree" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">File Tree</div>
<div class="leading-relaxed text-muted-foreground">The files the agent changed, as a folder tree.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/inline-citation" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Inline Citation</div>
<div class="leading-relaxed text-muted-foreground">A source in the sentence that opens on hover.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/message" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Message</div>
<div class="leading-relaxed text-muted-foreground">One turn. The person's message, and the agent's reply with its actions.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/model-selector" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Model Selector</div>
<div class="leading-relaxed text-muted-foreground">Two menus. One picks the model the agent runs, the other picks how hard it thinks.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/plan" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Plan</div>
<div class="leading-relaxed text-muted-foreground">The steps the agent plans to take, and how far it has got.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/prompt-input" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Prompt Input</div>
<div class="leading-relaxed text-muted-foreground">A message field with attachments and a send button.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/queue" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Queue</div>
<div class="leading-relaxed text-muted-foreground">The agent's todo list, split into what is left and what is done.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/reasoning" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Reasoning</div>
<div class="leading-relaxed text-muted-foreground">The agent's thinking as it streams.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/sources" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Sources</div>
<div class="leading-relaxed text-muted-foreground">The links the agent used for a reply.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/stack-trace" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Stack Trace</div>
<div class="leading-relaxed text-muted-foreground">A failed tool call and its stack frames.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/subagent" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Subagent</div>
<div class="leading-relaxed text-muted-foreground">A subagent run, with its tool calls and result.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/suggestion" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Suggestion</div>
<div class="leading-relaxed text-muted-foreground">A short prompt you can send to the agent in one click.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/task" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Task</div>
<div class="leading-relaxed text-muted-foreground">The steps the agent takes, as it takes them.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/terminal" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Terminal</div>
<div class="leading-relaxed text-muted-foreground">A command the agent runs, with its output as it streams.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/test-results" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Test Results</div>
<div class="leading-relaxed text-muted-foreground">A test run by the agent, with its suites and failures.</div>
</LinkedCard>

<LinkedCard href="/docs/ai-elements/tool" className="items-start gap-1 p-6 text-sm md:p-6">
<div class="font-medium">Tool</div>
<div class="leading-relaxed text-muted-foreground">A tool call the agent makes, from input to output.</div>
</LinkedCard>

</div>

## Streaming

The replies in the examples are scripted. No model runs behind them. The server renders every state of the conversation, and a small script plays the states with the pauses of a real stream. That is what `ai.CreateChat` and `ai.Demo` do in an example's code. Both belong to this site, so leave them out when you copy a pattern. Copy the view, the function that renders the conversation, and call it with your own messages.

In your app, the model streams to your server. The server renders the same view and sends the HTML to the browser as [server-sent events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events).

### Parts

A reply is a list of parts, such as a thought, a tool call or a text. Name them as you like. The pages of this section use this type:

```go showLineNumbers title="part.go"
// Part is one piece of a reply, in the order the model writes them.
type Part struct {
	ID    string // unique on the page
	Type  string // "reasoning", "tool" or "text"
	State string // "running", "approval", "done", "failed" or "denied"
	Input string // what a tool was called with, such as a command
	Text  string // the thinking, the output of a tool or the reply
}
```

One component renders a part. Its root element has the ID of the part, for a row that opens as the `id` in its `Attributes`. `ReasoningLine` is on the [Reasoning](/docs/ai-elements/reasoning#on-the-server) page, `ToolLine` on the [Tool](/docs/ai-elements/tool#states) page and `ConfirmationItem` on the [Confirmation](/docs/ai-elements/confirmation#usage) page. `streaming` is false when you render a saved conversation.

```templ showLineNumbers title="part.templ"
templ PartView(part Part, streaming bool) {
	switch part.Type {
		case "reasoning":
			@ReasoningLine(part, streaming)
		case "tool":
			if part.State == "approval" {
				@ConfirmationItem(part)
			} else {
				@ToolLine(part, streaming)
			}
		case "text":
			<p id={ part.ID } class="whitespace-pre-wrap">{ part.Text }</p>
	}
}

// ReplyView is the empty reply. The steps arrive in the Trace, the text below it.
templ ReplyView() {
	@message.Message() {
		@message.Content(message.ContentProps{ID: "reply", Class: "gap-4"}) {
			@trace.Trace(trace.Props{Class: "empty:hidden"})
		}
	}
}
```

### Server

The handler keeps the response open. `Put` sends a part when it starts or changes its state. `Write` sends only the new words while a text grows. `runAgent` is your code: it calls the model and both methods.

```go showLineNumbers title="stream.go"
// Stream is the open connection to the browser.
type Stream struct {
	ctx context.Context
	w   http.ResponseWriter
}

// Put renders a part. The browser adds it or replaces it.
func (s Stream) Put(part Part) error {
	var html strings.Builder
	if err := PartView(part, true).Render(s.ctx, &html); err != nil {
		return err
	}
	return s.send("part", html.String())
}

// Write adds text to a part. The first text renders the part.
func (s Stream) Write(part *Part, text string) error {
	part.Text += text
	if part.Text == text {
		return s.Put(*part)
	}
	return s.send("text", map[string]string{"id": part.ID, "text": text})
}

func (s Stream) send(event string, data any) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", event, body); err != nil {
		return err
	}
	return http.NewResponseController(s.w).Flush()
}

func Chat(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	stream := Stream{r.Context(), w}
	if err := runAgent(r.Context(), r.FormValue("message"), stream); err != nil {
		log.Printf("chat: %v", err)
	}
	stream.send("done", nil)
}
```

A thought that streams into its line looks like this. `thoughts` stands for the events of your model's client:

```go showLineNumbers
part := Part{ID: "thought-1", Type: "reasoning", State: "running"}
stream.Put(part)
for text := range thoughts {
	stream.Write(&part, text)
}
part.State = "done"
stream.Put(part)
```

### Browser

A part that is already on the page keeps its collapsible and gets a new line and content. So the row closes with its transition when the thinking is done. If the person opened or closed the row, their choice wins.

```js showLineNumbers title="chat.js"
const content = "[data-slot=trace-collapsible-content-inner]"
const chosen = new WeakSet()

document.addEventListener("collapsible-open-change", (event) => {
  chosen.add(event.target)
})

function put(html) {
  const next = new DOMParser().parseFromString(html, "text/html").body.firstElementChild
  const part = document.getElementById(next.id)
  const row = "[data-slot=trace-collapsible]"
  const line = "[data-slot=trace-line]"
  if (part?.matches(row) && next.matches(row)) {
    for (const inner of [line, content]) {
      part.querySelector(inner).replaceWith(next.querySelector(inner))
    }
    if (!chosen.has(part)) {
      window.templ.collapsible.setOpen(part, next.hasAttribute("data-open"))
    }
    return
  }
  const reply = document.getElementById("reply")
  const steps = reply.querySelector("[data-slot=trace]")
  const parent = next.matches(`${row}, ${line}`) ? steps : reply
  if (part?.parentElement === parent) {
    part.replaceWith(next)
  } else {
    part?.remove()
    parent.append(next)
  }
}

function write({ id, text }) {
  const part = document.getElementById(id)
  const target =
    part.querySelector("[data-slot=code-block-code]") ??
    part.querySelector(content) ??
    part
  target.append(text)
}

function send(message) {
  const source = new EventSource(`/chat?message=${encodeURIComponent(message)}`)
  source.addEventListener("part", (event) => put(JSON.parse(event.data)))
  source.addEventListener("text", (event) => write(JSON.parse(event.data)))
  source.addEventListener("done", () => source.close())
  source.onerror = () => source.close()
}
```

The component scripts watch the page, so the parts work as soon as they arrive. The next reply needs its own IDs. Remove `id="reply"` from the last reply before you add a new `ReplyView`.

If your project uses htmx or Datastar, send the same HTML through their event streams instead of this script.

## Getting Started

<Steps>

<Step>Add the components</Step>

```bash
shadcn-templ add trace code-block
```

<Step>Copy a pattern</Step>

Open a pattern above and copy its code into your project. Each page lists any other components it needs.

Or ask your coding agent to do it:

```txt title="Prompt" prompt
Add the Reasoning pattern from https://shadcn-templ.com/docs/ai-elements/reasoning.md to my chat.
```

</Steps>

<Callout>

**Missing an element?** [Open an issue](https://github.com/axadrn/shadcn-templ/issues/new?template=feature_request.yml) and tell us what you need.

</Callout>
