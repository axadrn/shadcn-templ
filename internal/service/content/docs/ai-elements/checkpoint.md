---
title: Checkpoint
description: Marks a point in the conversation you can return to.
---

<ComponentPreview styleName="base-rhea" name="checkpoint-demo" previewClassName="h-auto" />

Checkpoint is a point in the conversation you can return to. It is a [Marker](/docs/components/marker) after a turn, with a Restore button. Restore keeps that turn and drops every message after it.

## Installation

Checkpoint is built with the [Marker](/docs/components/marker) and [Button](/docs/components/button) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add marker button
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add marker button
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="marker" title="components/marker/marker.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

Render a marker after the turn, with a button that restores it.

```templ showLineNumbers
@marker.Marker(marker.Props{Variant: marker.VariantSeparator}) {
	@marker.Content(marker.ContentProps{Class: "inline-flex items-center gap-2"}) {
		{ label }
		<form method="post" action="/chat/restore" class="contents">
			<input type="hidden" name="message" value={ messageID }/>
			@button.Button(button.Props{Type: button.TypeSubmit, Size: button.SizeXs, Variant: button.VariantOutline}) {
				Restore
			}
		</form>
	}
}
```

See [Marker](/docs/components/marker#separator).

## On the Server

Restore replaces the thread with the messages up to and including that turn. Every later turn is removed. Send a new message to continue from there.

```go showLineNumbers
index := slices.IndexFunc(messages, func(m Message) bool {
	return m.ID == r.FormValue("message")
})
if index < 0 {
	http.NotFound(w, r)
	return
}
messages = messages[:index+1]
```

Save the shorter thread and redirect to the chat, or answer with the thread's new HTML.
