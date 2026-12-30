---
title: "December 2026 - Trace, Code Block and AI Elements"
description: "Two new components for the steps an agent takes and the code it writes, and AI Elements, patterns for agentic interfaces built from shadcn-templ components."
date: 2026-12-29
---

shadcn-templ has two new components, [**Trace**](/docs/components/trace) and [**Code Block**](/docs/components/code-block), and [**AI Elements**](/docs/ai-elements), a set of patterns for agentic interfaces built from shadcn-templ components.

Trace and Code Block are available in all eight styles.

## Trace

`Trace` is a list of lines for the steps an agent takes.

<ComponentPreview styleName="base-rhea" name="trace-demo" previewClassName="h-auto" />

Reasoning, tool calls, sources, plans and subagent runs all have the same shape: something the agent did, and what happened. In Trace, each one is a line with an icon, a title, and an optional description and status. A line can expand to show more detail, link to a page, or open a dialog or sheet, so every step looks and behaves the same in your interface.

- `running`, `error` and `pending` states, with a shimmer while a step runs.
- Lines that expand, link out, or open a dialog, sheet, drawer or popover.
- Nested lines, so a summary expands into steps and a step into its output.
- Rendered on the server, so it works with the output of any model.
- Keyboard and screen reader support from the trigger that wraps each line.

```bash
shadcn-templ add trace
```

## Code Block

`CodeBlock` displays code, terminal output, logs and diffs. It has a header with a title and actions, line numbers, wrapping, diff and highlighted lines, and a small size for tool output in a Trace.

<ComponentPreview styleName="base-rhea" name="code-block-demo" previewClassName="h-auto" />

```bash
shadcn-templ add code-block
```

## Building agentic interfaces

Trace and Code Block join the components for chat interfaces. Together, they cover every part of an agentic interface:

- [Message Scroller](/docs/components/message-scroller) holds the thread. It anchors each turn, follows the reply while it streams and loads history without jumping.
- [Message](/docs/components/message) is one turn, with an avatar, a header and a footer for actions.
- [Bubble](/docs/components/bubble) holds what the person sends.
- [Trace](/docs/components/trace) shows the steps the agent takes inside a turn.
- [Code Block](/docs/components/code-block) shows the code, commands and output those steps produce.
- [Marker](/docs/components/marker) adds notes and dividers between turns.
- [Attachment](/docs/components/attachment) shows the files that come with a message.
- [Questionnaire](/docs/components/questionnaire) asks the person to clarify before the agent continues.

## AI Elements

[AI Elements](/docs/ai-elements) are patterns for agentic interfaces built from these components. There is no package to install. Each pattern is a composition you copy into your project, and the code is yours.

<ComponentPreview styleName="base-rhea" name="chat-demo" className="rounded-[34px] sm:rounded-4xl" previewClassName="h-auto theme-blue p-4 min-[480px]:p-8 min-[560px]:p-10 sm:px-10 sm:pt-16 sm:pb-8" />

There are 21 patterns, from [Chat](/docs/ai-elements/chat) and [Prompt Input](/docs/ai-elements/prompt-input) to [Reasoning](/docs/ai-elements/reasoning), [Tool](/docs/ai-elements/tool), [Plan](/docs/ai-elements/plan) and [Subagent](/docs/ai-elements/subagent). [Streaming](/docs/ai-elements#streaming) shows how a Go server renders them while a model writes its reply.

Every page is also available as Markdown, so you can point your coding agent at it:

```txt title="Prompt" prompt
Add the Reasoning pattern from https://shadcn-templ.com/docs/ai-elements/reasoning.md to my chat.
```

See [AI Elements](/docs/ai-elements).
