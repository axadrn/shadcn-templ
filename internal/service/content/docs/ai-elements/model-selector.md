---
title: Model Selector
description: Two menus. One picks the model the agent runs, the other picks how hard it thinks.
---

<ComponentPreview styleName="base-rhea" name="model-selector-demo" previewClassName="h-auto" />

## Installation

Model Selector is built with the [Dropdown Menu](/docs/components/dropdown-menu) and [Input Group](/docs/components/input-group) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add dropdown-menu input-group
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add dropdown-menu input-group
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="dropdown-menu" title="components/dropdownmenu/dropdownmenu.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

```go showLineNumbers
import (
	"github.com/axadrn/shadcn-templ/v2/components/button"
	"github.com/axadrn/shadcn-templ/v2/components/dropdownmenu"
	"github.com/axadrn/shadcn-templ/v2/components/icon"
	"github.com/axadrn/shadcn-templ/v2/components/inputgroup"
)
```

```templ showLineNumbers
<form id="chat" method="post" action="/chat">
	<input type="hidden" name="model" value="gpt-5"/>
	<input type="hidden" name="effort" value="medium"/>
	@inputgroup.InputGroup() {
		@inputgroup.Textarea(inputgroup.TextareaProps{Name: "message", Placeholder: "Ask the agent to change your code..."})
		@inputgroup.Addon(inputgroup.AddonProps{Align: inputgroup.AlignBlockEnd}) {
			@dropdownmenu.DropdownMenu() {
				@inputgroup.Button(inputgroup.ButtonProps{Size: inputgroup.ButtonSizeSm, Attributes: dropdownmenu.Trigger(ctx)}) {
					<span data-label="model">GPT-5</span>
					@icon.ChevronDown()
				}
				@dropdownmenu.Content(dropdownmenu.ContentProps{Align: dropdownmenu.AlignStart}) {
					@dropdownmenu.RadioGroup(dropdownmenu.RadioGroupProps{ID: "model", DefaultValue: "gpt-5"}) {
						@dropdownmenu.Group() {
							@dropdownmenu.Label() {
								OpenAI
							}
							@dropdownmenu.RadioItem(dropdownmenu.RadioItemProps{Value: "gpt-5", CloseOnClick: true}) {
								GPT-5
							}
							@dropdownmenu.RadioItem(dropdownmenu.RadioItemProps{Value: "gpt-5-mini", CloseOnClick: true}) {
								GPT-5 mini
							}
						}
					}
				}
			}
			@dropdownmenu.DropdownMenu() {
				@inputgroup.Button(inputgroup.ButtonProps{Size: inputgroup.ButtonSizeSm, Attributes: dropdownmenu.Trigger(ctx)}) {
					<span data-label="effort">Medium</span>
					@icon.ChevronDown()
				}
				@dropdownmenu.Content(dropdownmenu.ContentProps{Align: dropdownmenu.AlignStart}) {
					@dropdownmenu.RadioGroup(dropdownmenu.RadioGroupProps{ID: "effort", DefaultValue: "medium"}) {
						@dropdownmenu.RadioItem(dropdownmenu.RadioItemProps{Value: "low", CloseOnClick: true}) {
							Low
						}
						@dropdownmenu.RadioItem(dropdownmenu.RadioItemProps{Value: "medium", CloseOnClick: true}) {
							Medium
						}
						@dropdownmenu.RadioItem(dropdownmenu.RadioItemProps{Value: "high", CloseOnClick: true}) {
							High
						}
					}
				}
			}
			@inputgroup.Button(inputgroup.ButtonProps{
				Type:       button.TypeSubmit,
				Variant:    button.VariantDefault,
				Class:      "ml-auto",
				Attributes: templ.Attributes{"aria-label": "Send"},
			}) {
				@icon.ArrowUp()
			}
		}
	}
</form>
```

A menu is not a form field. Write the choice into the hidden input and the button's label:

```js showLineNumbers
const form = document.getElementById("chat")

document.addEventListener("dropdownmenu-value-change", (event) => {
  const name = event.target.id
  const value = event.detail.value
  const item = event.target.querySelector(`[data-templ-value="${value}"]`)
  form.elements[name].value = value
  form.querySelector(`[data-label="${name}"]`).textContent = item.textContent.trim()
})
```

## On the Server

The model and the effort arrive with the message. Map them to a model in the handler, and accept only the ones you offer.

```go showLineNumbers
var models = []string{"gpt-5", "gpt-5-mini", "claude-sonnet-4-5", "claude-haiku-4-5"}
var efforts = []string{"low", "medium", "high"}

// choice returns the form value if it is in the list, else the fallback.
func choice(r *http.Request, name string, options []string, fallback string) string {
	if value := r.FormValue(name); slices.Contains(options, value) {
		return value
	}
	return fallback
}
```

```go showLineNumbers
model := choice(r, "model", models, "gpt-5")
effort := choice(r, "effort", efforts, "medium")
```

Each provider has its own name for the effort. Set it where you build the request for that provider.
