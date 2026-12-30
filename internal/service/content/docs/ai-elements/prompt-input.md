---
title: Prompt Input
description: A message field with attachments and a send button.
---

<ComponentPreview styleName="base-rhea" name="prompt-input-demo" previewClassName="h-auto" />

Prompt Input is the field the person types into to message the agent. It is an [Input Group](/docs/components/input-group) with a textarea, an attach button, the [Model Selector](/docs/ai-elements/model-selector) menus and a send button. Attached files show as [Attachment](/docs/components/attachment) chips above the text.

## Installation

Prompt Input is built with the [Input Group](/docs/components/input-group), [Attachment](/docs/components/attachment) and [Dropdown Menu](/docs/components/dropdown-menu) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add input-group attachment dropdown-menu
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add input-group attachment dropdown-menu
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="input-group" title="components/inputgroup/inputgroup.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

```go showLineNumbers
import (
	"github.com/axadrn/shadcn-templ/v2/components/button"
	"github.com/axadrn/shadcn-templ/v2/components/icon"
	"github.com/axadrn/shadcn-templ/v2/components/inputgroup"
)
```

```templ showLineNumbers
<form id="chat" method="post" action="/chat" enctype="multipart/form-data">
	<input type="file" name="files" multiple hidden/>
	@inputgroup.InputGroup() {
		@inputgroup.Textarea(inputgroup.TextareaProps{
			Name:        "message",
			Placeholder: "Ask the agent to change your code...",
			Class:       "p-3",
			Attributes:  templ.Attributes{"required": true},
		})
		@inputgroup.Addon(inputgroup.AddonProps{Align: inputgroup.AlignBlockEnd}) {
			@inputgroup.Button(inputgroup.ButtonProps{
				Size:       inputgroup.ButtonSizeIconSm,
				Variant:    button.VariantOutline,
				Class:      "rounded-full",
				Attributes: templ.Attributes{"aria-label": "Attach files"},
			}) {
				@icon.Plus()
			}
			@inputgroup.Button(inputgroup.ButtonProps{
				Type:       button.TypeSubmit,
				Size:       inputgroup.ButtonSizeIconSm,
				Variant:    button.VariantDefault,
				Class:      "ml-auto rounded-full",
				Attributes: templ.Attributes{"aria-label": "Send"},
			}) {
				@icon.ArrowUp()
			}
		}
	}
</form>
```

## Attachments

The attach button opens a hidden file input. Show each file as an [Attachment](/docs/components/attachment) in an addon with `Align: inputgroup.AlignBlockStart`, with a button to remove it.

```js showLineNumbers
const form = document.getElementById("chat")

form.querySelector('[aria-label="Attach files"]').addEventListener("click", () => {
  form.elements.files.click()
})
```

## Model and Effort

Put the two [Model Selector](/docs/ai-elements/model-selector) menus in the `AlignBlockEnd` addon, between the attach and send buttons. Move `ml-auto` from the send button to the first menu trigger, so both menus sit next to the send button.

## Keyboard

Enter sends the message. Shift+Enter adds a new line.

```js showLineNumbers
form.elements.message.addEventListener("keydown", (event) => {
  if (event.key === "Enter" && !event.shiftKey && !event.isComposing) {
    event.preventDefault()
    form.requestSubmit()
  }
})
```

## On the Server

Read the text and the files from the form.

```go showLineNumbers
if err := r.ParseMultipartForm(32 << 20); err != nil {
	http.Error(w, err.Error(), http.StatusBadRequest)
	return
}
text := r.FormValue("message")
files := r.MultipartForm.File["files"]
```

Then stream the reply, as in [Streaming](/docs/ai-elements#streaming).
