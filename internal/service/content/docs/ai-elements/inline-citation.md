---
title: Inline Citation
description: A source in the sentence that opens on hover.
---

<ComponentPreview styleName="base-rhea" name="inline-citation-demo" previewClassName="h-auto" />

Inline Citation is a source that sits in the sentence it supports. It is a [Hover Card](/docs/components/hover-card) on a [Button](/docs/components/button).

To show a list of sources after the reply, use [Sources](/docs/ai-elements/sources).

## Installation

Inline Citation is built with the [Hover Card](/docs/components/hover-card) and [Button](/docs/components/button) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add hover-card button
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add hover-card button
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
		Variant:    button.VariantSecondary,
		Size:       button.SizeXs,
		Attributes: hovercard.Trigger(ctx),
	}) {
		{ source.Host() }
	}
	@hovercard.Content(hovercard.ContentProps{Class: "flex w-64 flex-col gap-1"}) {
		<div class="font-medium">{ source.Label() }</div>
		<a href={ templ.SafeURL(source.URL) } target="_blank" rel="noreferrer">
			{ source.Host() }<span class="sr-only">{ " (opens in a new tab)" }</span>
		</a>
	}
}
```

A `<p>` cannot hold the card, because the card is a `<div>`. Inside a paragraph, render only the trigger and put the content after the paragraph, in a second `HoverCard` with the same `ID`. The example above does that.

## On the Server

A `Source` is the citation. The [Sources](/docs/ai-elements/sources#on-the-server) page has the type with its `Host` and `Label` methods.

```go showLineNumbers
source := Source{URL: "https://templ.guide", Title: "templ guide"}
```

`Title` is optional. `Label` falls back to the URL's hostname.
