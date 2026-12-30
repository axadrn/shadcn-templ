---
title: Sources
description: Displays the links the agent used for a reply.
---

<ComponentPreview styleName="base-rhea" name="sources-demo" previewClassName="h-auto" />

Sources is a line that lists the links the agent used for a reply. It says how many there are, like "Used 3 sources", and opens into a link for each one.

Sources is built with `trace.Trace` with a `trace.Collapsible` for the list.

## Installation

Sources is built with the [Trace](/docs/components/trace) component.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add trace
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add collapsible
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="trace" title="components/trace/trace.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

```go showLineNumbers
import (
	"github.com/axadrn/shadcn-templ/v2/components/icon"
	"github.com/axadrn/shadcn-templ/v2/components/trace"
)
```

```templ showLineNumbers
@trace.Trace() {
	@trace.Collapsible() {
		@trace.CollapsibleTrigger() {
			@trace.Line() {
				@trace.Icon() {
					@icon.Globe()
				}
				@trace.Title() {
					Used { len(sources) } sources
				}
			}
		}
		@trace.CollapsibleContent() {
			@trace.Trace() {
				for _, source := range sources {
					<a href={ templ.SafeURL(source.URL) } target="_blank" rel="noreferrer">
						@trace.Line() {
							@trace.Icon() {
								@icon.Globe()
							}
							@trace.Title() {
								{ source.Label() }<span class="sr-only">{ " (opens in a new tab)" }</span>
							}
							@trace.Icon() {
								@icon.ArrowUpRight()
							}
						}
					</a>
				}
			}
		}
	}
}
```

## On the Server

Collect the sources of a reply and render them after the text. `Title` is optional, so `Label` falls back to the hostname of the URL.

```go showLineNumbers
// Source is a link the agent used.
type Source struct {
	URL   string
	Title string
}

func (s Source) Host() string {
	u, err := url.Parse(s.URL)
	if err != nil {
		return s.URL
	}
	return strings.TrimPrefix(u.Hostname(), "www.")
}

func (s Source) Label() string {
	if s.Title != "" {
		return s.Title
	}
	return s.Host()
}
```

The agent can cite the same page more than once, so add each URL only once.

```go showLineNumbers
if !slices.ContainsFunc(sources, func(s Source) bool { return s.URL == source.URL }) {
	sources = append(sources, source)
}
```

## Accessibility

Each source is a plain link inside the list.

- Links open in a new tab. Add `sr-only` text, like "(opens in a new tab)", so screen readers announce it.
- The arrow icon is decorative. The title is the name of the link.
- The count in the trigger, like "Used 3 sources", tells the person what opens before they open it.

## API Reference

See [Trace](/docs/components/trace#api-reference).
