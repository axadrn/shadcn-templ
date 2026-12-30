---
title: Confirmation
description: Asks for approval before a tool runs.
---

<ComponentPreview styleName="base-rhea" name="confirmation-demo" previewClassName="h-auto" />

Confirmation asks the person for a yes or no before a tool runs. The question is an [Item](/docs/components/item) with Deny and Approve buttons. Once the person answers, the call becomes a [Tool](/docs/ai-elements/tool) line.

## Installation

Confirmation is built with the [Item](/docs/components/item) and [Button](/docs/components/button) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add item button
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add item button
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="item" title="components/item/item.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

```templ showLineNumbers
templ ConfirmationItem(part Part) {
	@item.Item(item.Props{ID: part.ID, Variant: item.VariantOutline, Size: item.SizeSm}) {
		@item.Media(item.MediaProps{Variant: item.MediaVariantIcon}) {
			@icon.Terminal()
		}
		@item.Content() {
			@item.Title() {
				Run { part.Input }?
			}
			@item.Description() {
				The command runs in this project.
			}
		}
		@item.Actions() {
			<form method="post" action={ templ.SafeURL("/approvals/" + part.ID) } class="contents">
				@button.Button(button.Props{
					Type:       button.TypeSubmit,
					Size:       button.SizeSm,
					Variant:    button.VariantOutline,
					Attributes: templ.Attributes{"name": "approved", "value": "false"},
				}) {
					Deny
				}
				@button.Button(button.Props{
					Type:       button.TypeSubmit,
					Size:       button.SizeSm,
					Attributes: templ.Attributes{"name": "approved", "value": "true"},
				}) {
					Approve
				}
			</form>
		}
	}
}
```

## On the Server

The tool sends its part with the state `"approval"` and waits. `PartView` renders a part in that state as a `ConfirmationItem`. `Stream` and `Part` are the types from [Streaming](/docs/ai-elements#streaming).

```go showLineNumbers
// approvals holds a channel for every tool that waits for an answer.
var approvals sync.Map

func askApproval(ctx context.Context, stream Stream, part *Part) error {
	answer := make(chan bool, 1)
	approvals.Store(part.ID, answer)
	defer approvals.Delete(part.ID)

	part.State = "approval"
	if err := stream.Put(*part); err != nil {
		return err
	}
	select {
	case approved := <-answer:
		part.State = "denied"
		if approved {
			part.State = "running"
		}
		return stream.Put(*part)
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

The form answers it. The status 204 keeps the browser on the page.

```go showLineNumbers
mux.HandleFunc("POST /approvals/{id}", func(w http.ResponseWriter, r *http.Request) {
	if answer, ok := approvals.LoadAndDelete(r.PathValue("id")); ok {
		answer.(chan bool) <- r.FormValue("approved") == "true"
	}
	w.WriteHeader(http.StatusNoContent)
})
```

Check that the conversation belongs to the person before you accept the answer. Either way, the part becomes a Tool line. Run the tool only when its state is `"running"`.

See [Tool](/docs/ai-elements/tool#approval).
