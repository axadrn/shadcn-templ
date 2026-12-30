---
title: Suggestion
description: A short prompt you can send to the agent in one click.
---

<ComponentPreview styleName="base-rhea" name="suggestion-demo" previewClassName="h-auto" />

Suggestion is a prompt you send without typing. Each one is a [Button](/docs/components/button) with the prompt as its label. Put a row of them above the [Prompt Input](/docs/ai-elements/prompt-input).

## Installation

Suggestion is built with the [Button](/docs/components/button) component.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add button
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add button
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="button" title="components/button/button.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

```go showLineNumbers
import "github.com/axadrn/shadcn-templ/v2/components/button"
```

```templ showLineNumbers
<form method="post" action="/chat" class="scrollbar-none flex scroll-fade-x gap-2 overflow-x-auto overscroll-x-contain">
	for _, suggestion := range suggestions {
		@button.Button(button.Props{
			Type:       button.TypeSubmit,
			Variant:    button.VariantOutline,
			Size:       button.SizeSm,
			Class:      "shrink-0",
			Attributes: templ.Attributes{"name": "message", "value": suggestion},
		}) {
			{ suggestion }
		}
	}
</form>
```

## Scrolling

The row scrolls sideways when the suggestions do not fit. [`scroll-fade-x`](/docs/utils/scroll-fade) fades the edge that has more to show, and `shrink-0` keeps each label on one line.

## On the Server

The label is the message. The form sends it like the text of a [Prompt Input](/docs/ai-elements/prompt-input#on-the-server).

```go showLineNumbers
text := r.FormValue("message")
```
