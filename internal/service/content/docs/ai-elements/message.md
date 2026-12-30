---
title: Message
description: One turn. The person's message, and the agent's reply with its actions.
---

<ComponentPreview styleName="base-rhea" name="message-pattern" previewClassName="h-auto" />

Use Message for one turn in a thread. The person's text is a [Bubble](/docs/components/bubble) on a [Message](/docs/components/message) with `Align: message.AlignEnd`. The agent's reply is markdown on a Message, with actions under it. A thread of these turns is [Chat](/docs/ai-elements/chat).

## Installation

Message is built with the [Message](/docs/components/message), [Bubble](/docs/components/bubble), and [Tooltip](/docs/components/tooltip) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add message bubble tooltip
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add message bubble tooltip
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="message" title="components/message/message.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

```go showLineNumbers
import (
	"github.com/axadrn/shadcn-templ/v2/components/bubble"
	"github.com/axadrn/shadcn-templ/v2/components/button"
	"github.com/axadrn/shadcn-templ/v2/components/icon"
	"github.com/axadrn/shadcn-templ/v2/components/message"
)
```

```templ showLineNumbers
@message.Message(message.Props{Align: message.AlignEnd}) {
	@message.Content() {
		@bubble.Bubble(bubble.Props{Align: bubble.AlignEnd, Variant: bubble.VariantMuted}) {
			@bubble.Content() {
				How do I add a settings dialog?
			}
		}
	}
}
@message.Message() {
	@message.Content(message.ContentProps{Class: "gap-2"}) {
		<p>Install Dialog, then open it from the gear button.</p>
		@message.Footer() {
			@button.Button(button.Props{
				Variant:    button.VariantGhost,
				Size:       button.SizeIconSm,
				Attributes: templ.Attributes{"aria-label": "Copy"},
			}) {
				@icon.Copy()
			}
		}
	}
}
```

See [Message](/docs/components/message).

## Actions

Put actions in `message.Footer`. It follows the message alignment, so on the person's turn the actions sit on the right. Use ghost icon buttons with a tooltip for each.

- **Copy** writes the reply to the clipboard and swaps to a check for two seconds.
- **Good response** and **Bad response** are toggles. Set `aria-pressed` so screen readers announce the state.
- **Retry** runs the turn again.
- **Edit** on the person's turn puts the text back in the field.

## Markdown

The reply streams as markdown. Render it with [goldmark](https://github.com/yuin/goldmark) and route fenced code to a [Code Block](/docs/components/code-block#markdown), so code in the reply gets line numbers and a copy button.

## On the Server

Branch on the message role. The person's turn is the bubble. The agent's turn is the reply, and a form with the message's ID runs it again.

```templ showLineNumbers
templ MessageView(m Message) {
	if m.Role == "user" {
		@message.Message(message.Props{Align: message.AlignEnd}) {
			@message.Content() {
				@bubble.Bubble(bubble.Props{Align: bubble.AlignEnd, Variant: bubble.VariantMuted}) {
					@bubble.Content() {
						{ m.Text }
					}
				}
			}
		}
	} else {
		@message.Message() {
			@message.Content(message.ContentProps{Class: "gap-2"}) {
				@Markdown(m.Text)
				@message.Footer() {
					<form method="post" action="/chat/retry" class="contents">
						<input type="hidden" name="message" value={ m.ID }/>
						@button.Button(button.Props{
							Type:       button.TypeSubmit,
							Variant:    button.VariantGhost,
							Size:       button.SizeIconSm,
							Attributes: templ.Attributes{"aria-label": "Retry"},
						}) {
							@icon.RefreshCcw()
						}
					</form>
				}
			}
		}
	}
}
```
