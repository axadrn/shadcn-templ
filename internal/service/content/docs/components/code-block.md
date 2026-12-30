---
title: Code Block
description: Displays code, terminal output and diffs with an optional header, line numbers and a copy button.
---

<ComponentPreview styleName="base-rhea" name="code-block-demo" previewClassName="h-auto" />

`CodeBlock` displays code, terminal output, logs and diffs. It has a header with a title and actions, line numbers, wrapping, diff and highlighted lines, and a small size for tool output in a [Trace](/docs/components/trace).

It has no syntax highlighter, so a block that only shows plain output stays small. Bring your own, see [Syntax Highlighting](#syntax-highlighting).

## Installation

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add code-block
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add button
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="code-block" title="components/codeblock/codeblock.templ" />

<ComponentSource name="code-block" title="components/codeblock/codeblock.js" />

Component scripts are loaded through the shared script bundle, see [JavaScript](/docs/installation#javascript).

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

```go showLineNumbers
import "github.com/axadrn/shadcn-templ/v2/components/codeblock"
```

```templ showLineNumbers
@codeblock.CodeBlock() {
	@codeblock.Header() {
		@codeblock.Title() {
			Terminal
		}
		@codeblock.Actions() {
			@codeblock.CopyButton(codeblock.CopyButtonProps{Value: output})
		}
	}
	@codeblock.Content() {
		{ output }
	}
}
```

## Composition

```text
codeblock.CodeBlock
├── codeblock.Header
│   ├── codeblock.Title
│   └── codeblock.Actions
│       └── codeblock.CopyButton
├── codeblock.Actions (floating, when there is no header)
├── codeblock.Content
│   └── codeblock.Line
└── codeblock.Footer
```

`codeblock.Content` takes a text or a list of `codeblock.Line`. Use lines when you need line variants or highlighted tokens.

## Features

- **It streams cheaply.** A text child renders as one text node, so new output is appended to it and nothing else changes.
- **It copies cleanly.** Line numbers and diff markers are left out of a selection, and blank lines survive the copy.
- **It reads left to right.** The content is always `dir="ltr"`. The header follows the page direction.
- **It works with any highlighter.** Highlighting runs on your server and the block takes the HTML of each line, so nothing is added to the client bundle.
- **It fits where code shows up.** Use it in a message, a Markdown fence, a Trace line, Tabs, a Dialog or a `typeset` container.
- **It scrolls by keyboard.** The content is focusable, and floating actions show on focus as well as on hover.

## Basic

Pass a text to `codeblock.Content`. It renders as one text node, so it stays cheap while output streams.

<ComponentPreview styleName="base-rhea" name="code-block-basic" previewClassName="h-auto" />

## Header

`codeblock.Header` holds a `codeblock.Title` and `codeblock.Actions`. `codeblock.CopyButton` copies its `Value`.

<ComponentPreview styleName="base-rhea" name="code-block-header" previewClassName="h-auto" />

A long title truncates. To link the title to a file, wrap `codeblock.Title` in an anchor.

```templ showLineNumbers
@codeblock.Header() {
	<a href="/files/chat.go">
		@codeblock.Title() {
			internal/chat/chat.go
		}
	</a>
}
```

## Actions

`codeblock.Actions` holds any number of buttons. A wrap toggle sets `data-wrap` on the content, the attribute that `Wrap` renders.

<ComponentPreview styleName="base-rhea" name="code-block-actions" previewClassName="h-auto" />

```templ showLineNumbers
@codeblock.Actions() {
	@button.Button(button.Props{
		Variant:    button.VariantGhost,
		Size:       button.SizeIconXs,
		Attributes: templ.Attributes{"aria-label": "Wrap lines", "aria-pressed": "false", "data-wrap-toggle": ""},
	}) {
		@icon.TextWrap()
	}
	@codeblock.CopyButton(codeblock.CopyButtonProps{Value: output})
}
```

```js showLineNumbers
document.addEventListener("click", (event) => {
  const toggle = event.target.closest("[data-wrap-toggle]")
  if (!toggle) return
  const wrap = toggle.getAttribute("aria-pressed") !== "true"
  const content = toggle.closest("[data-slot=code-block]").querySelector("[data-slot=code-block-content]")
  toggle.setAttribute("aria-pressed", String(wrap))
  if (wrap) content.setAttribute("data-wrap", "true")
  else content.removeAttribute("data-wrap")
})
```

## Floating Actions

Without a header, put `codeblock.Actions` directly inside `codeblock.CodeBlock`. The actions float at the top end and stay hidden until the block is hovered or focused. They always show on touch screens.

<ComponentPreview styleName="base-rhea" name="code-block-floating-actions" previewClassName="h-auto" />

## Line Numbers

Add `LineNumbers` to `codeblock.Content`. A text child is split into lines, and the numbers are not copied with a selection.

<ComponentPreview styleName="base-rhea" name="code-block-line-numbers" previewClassName="h-auto" />

## Start Line

Set `StartLine` to number lines from a given line, for a snippet from the middle of a file. The gutter grows to fit the widest number.

<ComponentPreview styleName="base-rhea" name="code-block-start-line" previewClassName="h-auto" />

## Wrap

Long lines scroll by default. Add `Wrap` to wrap them, which suits tool output and error messages. To let the reader toggle it, see [Actions](#actions).

<ComponentPreview styleName="base-rhea" name="code-block-wrap" previewClassName="h-auto" />

## Highlighted Lines

Render each line as a `codeblock.Line` and set `Variant: codeblock.LineVariantHighlighted` on the lines to call out.

<ComponentPreview styleName="base-rhea" name="code-block-highlighted-lines" previewClassName="h-auto" />

## Diff

Set `Variant` to `codeblock.LineVariantAdded` or `codeblock.LineVariantRemoved` on a `codeblock.Line`. Each one adds a `+` or `−` marker.

<ComponentPreview styleName="base-rhea" name="code-block-diff" previewClassName="h-auto" />

## Height

Cap the height with a `max-h-*` class on `codeblock.Content`. The content scrolls inside the block.

<ComponentPreview styleName="base-rhea" name="code-block-height" previewClassName="h-auto" />

`codeblock.Content` fades its edges with [`scroll-fade`](/docs/utils/scroll-fade) as it scrolls: left and right by default, top and bottom when it wraps. Add `scroll-fade-y` to a capped block that does not wrap.

## Show More

`codeblock.Footer` is a slot below the content. For Show More, cap the content while it is collapsed and put a ghost `SizeXs` `Button` in the footer.

<ComponentPreview styleName="base-rhea" name="code-block-show-more" previewClassName="h-auto" />

```templ showLineNumbers
@codeblock.Content(codeblock.ContentProps{ID: "source", Class: "max-h-64 overflow-y-hidden scroll-fade-y"}) {
	{ code }
}
@codeblock.Footer(codeblock.FooterProps{Class: "justify-center"}) {
	@button.Button(button.Props{
		Variant:    button.VariantGhost,
		Size:       button.SizeXs,
		Attributes: templ.Attributes{"aria-expanded": "false", "aria-controls": "source", "data-show-more": ""},
	}) {
		Show more
	}
}
```

```js showLineNumbers
document.addEventListener("click", (event) => {
  const button = event.target.closest("[data-show-more]")
  if (!button) return
  const expanded = button.getAttribute("aria-expanded") !== "true"
  const content = document.getElementById(button.getAttribute("aria-controls"))
  for (const name of ["max-h-64", "overflow-y-hidden", "scroll-fade-y"]) {
    content.classList.toggle(name, !expanded)
  }
  button.setAttribute("aria-expanded", String(expanded))
  button.textContent = expanded ? "Show less" : "Show more"
})
```

### Max Height

To keep a long block from taking over the page, raise the cap instead of removing it. The expanded content scrolls, and the edges fade as you scroll.

<ComponentPreview styleName="base-rhea" name="code-block-show-more-scroll" previewClassName="h-auto" />

## Size

Use `Size: codeblock.SizeSm` for tool and [Trace](#trace) output. It has tighter padding and `text-xs` text.

<ComponentPreview styleName="base-rhea" name="code-block-size" previewClassName="h-auto" />

## Destructive

Use `Variant: codeblock.VariantDestructive` for errors and failed output.

<ComponentPreview styleName="base-rhea" name="code-block-destructive" previewClassName="h-auto" />

## Trace

Put a `CodeBlock` with `Size: codeblock.SizeSm` in `trace.CollapsibleContent` for tool and terminal output. Add `Wrap` and a `max-h-64` class to `codeblock.Content` so long output wraps and scrolls inside the trace. The block sets its own text color, so `trace.CollapsibleContent` does not mute it.

<ComponentPreview styleName="base-rhea" name="code-block-trace" previewClassName="h-auto" />

## Tabs

Show several files with [Tabs](/docs/components/tabs), one `CodeBlock` in each `tabs.Content`.

<ComponentPreview styleName="base-rhea" name="code-block-tabs" previewClassName="h-auto" />

## Message

Put a `CodeBlock` between paragraphs inside a [Message](/docs/components/message).

<ComponentPreview styleName="base-rhea" name="code-block-chat" previewClassName="h-auto" />

## Typeset

A `CodeBlock` inside a [`typeset`](/docs/typeset) container keeps its own styles and gets the same space above as a paragraph.

<ComponentPreview styleName="base-rhea" name="code-block-typeset" previewClassName="h-auto" />

## RTL

To enable RTL support, see the [Direction](/docs/components/direction) component. Code always reads left to right. The header follows the page direction.

<ComponentPreview styleName="base-nova" name="code-block-rtl" direction="rtl" />

## Syntax Highlighting

`code-block` has no highlighter. Use any highlighter that returns HTML, on your server: render one `codeblock.Line` per line of code and write its HTML with `templ.Raw`. The previews on this site are colored with [Shiki](https://shiki.style) in the same way.

<ComponentPreview styleName="base-rhea" name="code-block-highlighting" previewClassName="h-auto" />

This example uses [chroma](https://github.com/alecthomas/chroma), a highlighter written in Go:

```bash
go get github.com/alecthomas/chroma/v2
```

```go showLineNumbers title="highlight/highlight.go"
package highlight

import (
	"fmt"
	"html"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

var (
	light = styles.Get("github")
	dark  = styles.Get("github-dark")
)

// Lines returns the HTML of every line of code.
func Lines(code, language string) ([]string, error) {
	lexer := lexers.Get(language)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	tokens, err := lexer.Tokenise(nil, strings.TrimSuffix(code, "\n"))
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range chroma.SplitTokensIntoLines(tokens.Tokens()) {
		var b strings.Builder
		for _, token := range line {
			text := html.EscapeString(strings.TrimSuffix(token.Value, "\n"))
			l, d := light.Get(token.Type).Colour, dark.Get(token.Type).Colour
			if strings.TrimSpace(text) == "" || !l.IsSet() || !d.IsSet() {
				b.WriteString(text)
				continue
			}
			fmt.Fprintf(&b, `<span class="text-(--light) dark:text-(--dark)" style="--light:%s;--dark:%s">%s</span>`, l, d, text)
		}
		lines = append(lines, b.String())
	}
	return lines, nil
}
```

```templ showLineNumbers
templ Highlighted(code, language string) {
	{{ lines, err := highlight.Lines(code, language) }}
	@codeblock.CodeBlock() {
		@codeblock.Content(codeblock.ContentProps{LineNumbers: true}) {
			if err != nil {
				{ code }
			} else {
				for _, line := range lines {
					@codeblock.Line() {
						@templ.Raw(line)
					}
				}
			}
		}
	}
}
```

Highlighting the same code gives the same lines, so cache them if a page shows a lot of code.

### Languages

The languages are those of your highlighter. For a language it does not know, render the lines as plain text, as chroma's fallback does.

<ComponentPreview styleName="base-rhea" name="code-block-languages" previewClassName="h-auto" />

### Terminal Output

Terminal output carries its colors as ANSI escape codes, which show as text. Turn them into `<span>` elements before you render the lines. Shiki does it with the language `ansi`. chroma has no lexer for them, so use a package that converts ANSI to HTML.

<ComponentPreview styleName="base-rhea" name="code-block-ansi" previewClassName="h-auto" />

### Streaming

While the code streams, highlight what has arrived so far and compare the lines with the ones you sent before. Usually only the last line changes, so send that one and the new ones. See [Streaming](/docs/ai-elements#streaming) for sending HTML to the browser.

<ComponentPreview styleName="base-rhea" name="code-block-streaming" previewClassName="h-auto" />

```go showLineNumbers
// Changed returns the index of the first line that differs from the lines
// already sent. Everything before it can stay on the page.
func Changed(sent, lines []string) int {
	for i, line := range lines {
		if i == len(sent) || line != sent[i] {
			return i
		}
	}
	return len(lines)
}
```

### Markdown

Render the message with [goldmark](https://github.com/yuin/goldmark) and give fenced code to a component of your own. Inline code is another kind of node, so it stays inline.

<ComponentPreview styleName="base-rhea" name="code-block-markdown" previewClassName="h-auto" />

```go showLineNumbers title="markdown.go"
type codeRenderer struct{}

func (codeRenderer) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(ast.KindFencedCodeBlock, func(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		block := node.(*ast.FencedCodeBlock)
		code := string(block.Lines().Value(source))
		language := string(block.Language(source))
		return ast.WalkContinue, MarkdownCode(code, language).Render(context.Background(), w)
	})
}

var md = goldmark.New(goldmark.WithRendererOptions(
	renderer.WithNodeRenderers(util.Prioritized(codeRenderer{}, 100)),
))

// Markdown renders a message.
func Markdown(text string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return md.Convert([]byte(text), w)
	})
}
```

`MarkdownCode` is a component of yours that renders a `CodeBlock`, like `Highlighted` above. goldmark ends an open fence at the end of the text, so a message renders while it still streams. Set `Disabled` on the copy button until the closing fence has arrived.

## Accessibility

- `codeblock.Content` is a `pre` with a `code` element and always sets `dir="ltr"`, so code reads left to right on an RTL page.
- `codeblock.Content` has `tabindex="0"`, so keyboard users can focus it and scroll it. Set `"tabindex": "-1"` in its `Attributes` to remove the tab stop.
- Floating actions show when focus is inside the block, not only on hover, so keyboard users can reach them.
- Line numbers are hidden from screen readers.
- Diff lines carry a `+` or `−` marker as well as a tint, so the change does not rely on color.
- `codeblock.CopyButton` is labelled "Copy", and a polite live region announces "Copied" after a successful copy.
- Give a wrap toggle `aria-pressed` so its state is announced.
- Give a Show More button `aria-expanded` and point `aria-controls` at the `ID` of `codeblock.Content`.

## API Reference

Every part also takes `ID` and `Attributes`.

### CodeBlock

The surface that holds the header, the content and the footer.

| Prop      | Type                                   | Default          | Description                                                     |
| --------- | -------------------------------------- | ---------------- | --------------------------------------------------------------- |
| `Variant` | `VariantDefault \| VariantDestructive` | `VariantDefault` | The tone of the block.                                          |
| `Size`    | `SizeDefault \| SizeSm`                | `SizeDefault`    | `SizeSm` has tighter padding and `text-xs` code, for tool output. |
| `Class`   | `string`                               | -                | Additional classes to apply to the block.                       |

### Header

A row above the content for a title and actions.

| Prop    | Type     | Default | Description                                |
| ------- | -------- | ------- | ------------------------------------------ |
| `Class` | `string` | -       | Additional classes to apply to the header. |

### Title

A filename or a label, with an optional icon. It truncates.

| Prop    | Type     | Default | Description                               |
| ------- | -------- | ------- | ----------------------------------------- |
| `Class` | `string` | -       | Additional classes to apply to the title. |

### Actions

Holds buttons at the end of the header. As a direct child of `CodeBlock`, it floats.

| Prop    | Type     | Default | Description                                 |
| ------- | -------- | ------- | ------------------------------------------- |
| `Class` | `string` | -       | Additional classes to apply to the actions. |

### CopyButton

A ghost icon button that copies `Value` to the clipboard. `Variant`, `Size` and `Disabled` are the props of [`Button`](/docs/components/button).

| Prop       | Type             | Default               | Description                                |
| ---------- | ---------------- | --------------------- | ------------------------------------------ |
| `Value`    | `string`         | -                     | Required. The text to copy.                |
| `Variant`  | `button.Variant` | `button.VariantGhost` | The look of the button.                    |
| `Size`     | `button.Size`    | `button.SizeIconXs`   | The size of the button.                    |
| `Disabled` | `bool`           | `false`               | Whether the button ignores clicks.         |
| `Class`    | `string`         | -                     | Additional classes to apply to the button. |

### Content

The `pre` that scrolls or wraps. Its children are a text, or a list of `codeblock.Line`.

| Prop          | Type     | Default | Description                                                     |
| ------------- | -------- | ------- | --------------------------------------------------------------- |
| `Wrap`        | `bool`   | `false` | Wrap long lines instead of scrolling.                           |
| `LineNumbers` | `bool`   | `false` | Number each line. A text child is split into lines.             |
| `StartLine`   | `int`    | `1`     | The number of the first line, when `LineNumbers` is set.        |
| `Class`       | `string` | -       | Additional classes to apply to the content, such as `max-h-72`. |

### Line

One line of code.

| Prop      | Type                                                                                      | Default              | Description                              |
| --------- | ----------------------------------------------------------------------------------------- | -------------------- | ---------------------------------------- |
| `Variant` | `LineVariantDefault \| LineVariantAdded \| LineVariantRemoved \| LineVariantHighlighted` | `LineVariantDefault` | The state of the line.                   |
| `Class`   | `string`                                                                                  | -                    | Additional classes to apply to the line. |

### Footer

A row below the content, such as for a Show More button.

| Prop    | Type     | Default | Description                                |
| ------- | -------- | ------- | ------------------------------------------ |
| `Class` | `string` | -       | Additional classes to apply to the footer. |
