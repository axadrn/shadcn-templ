---
title: Context
description: How much of the context window the conversation has used.
---

<ComponentPreview styleName="base-rhea" name="context-demo" previewClassName="h-auto" />

Context shows how much of the model's context window the conversation has used. It is a [Hover Card](/docs/components/hover-card) with a [Progress](/docs/components/progress) bar.

## Installation

Context is built with the [Hover Card](/docs/components/hover-card) and [Progress](/docs/components/progress) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add hover-card progress
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add hover-card progress
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="hover-card" title="components/hovercard/hovercard.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

```templ showLineNumbers
@hovercard.HoverCard(hovercard.Props{Delay: 10, CloseDelay: 100}) {
	@button.Button(button.Props{
		Variant:    button.VariantOutline,
		Size:       button.SizeSm,
		Attributes: hovercard.Trigger(ctx),
	}) {
		{ percent }% context
	}
	@hovercard.Content(hovercard.ContentProps{Class: "flex w-64 flex-col gap-3"}) {
		<div class="flex items-center justify-between gap-3 text-sm">
			<span class="font-medium">Context</span>
			<span class="text-muted-foreground">{ used } / { limit }</span>
		</div>
		@progress.Progress(progress.Props{
			Value:      percent,
			Attributes: templ.Attributes{"aria-label": "Context used"},
		})
	}
}
```

## On the Server

Model APIs report the tokens of a reply, usually when its stream ends. Save them with the message, and count the last reply: its input is the whole conversation so far.

```go showLineNumbers
used := last.InputTokens + last.OutputTokens
percent := int(math.Round(float64(used) / float64(limit) * 100))
```

`limit` is the model's context window. Set it from the model you use.
