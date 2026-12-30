---
title: Chat
description: The thread. Message Scroller keeps your place while the reply streams.
---

<ComponentPreview styleName="base-rhea" name="chat-demo" className="rounded-[34px] sm:rounded-4xl" previewClassName="h-auto theme-blue p-4 min-[480px]:p-8 min-[560px]:p-10 sm:px-10 sm:pt-16 sm:pb-8" />

Chat is the thread of a conversation with the agent. Each turn is a [Message](/docs/ai-elements/message) inside [Message Scroller](/docs/components/message-scroller). The person's message is the scroll anchor, so a new question settles near the top and the reply streams in under it. The field is a [Prompt Input](/docs/ai-elements/prompt-input).

## Installation

Chat is built with the [Message Scroller](/docs/components/message-scroller), [Message](/docs/components/message), [Bubble](/docs/components/bubble), and [Input Group](/docs/components/input-group) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add message-scroller message bubble input-group
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add message-scroller message bubble input-group
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="message-scroller" title="components/messagescroller/messagescroller.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

```templ showLineNumbers
@messagescroller.Provider(messagescroller.ProviderProps{AutoScroll: true}) {
	@messagescroller.MessageScroller() {
		@messagescroller.Viewport() {
			@messagescroller.Content() {
				@messagescroller.Item(messagescroller.ItemProps{MessageID: id, ScrollAnchor: true}) {
					@message.Message(message.Props{Align: message.AlignEnd}) {
						@message.Content() {
							@bubble.Bubble(bubble.Props{Align: bubble.AlignEnd, Variant: bubble.VariantMuted}) {
								@bubble.Content() {
									{ text }
								}
							}
						}
					}
				}
			}
		}
		@messagescroller.Button()
	}
}
```

`ScrollAnchor` goes on the person's turn. `AutoScroll` follows the reply while the person stays at the live edge.

See [Message Scroller](/docs/components/message-scroller).

## On the Server

Render the saved turns with the page. To add a turn, append an `Item` for the person's message and one for the reply to the scroller's content, then stream the reply into the second one. See [Streaming](/docs/ai-elements#streaming) for the handler and the script.
