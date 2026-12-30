---
title: File Tree
description: The files the agent changed, as a folder tree.
---

<ComponentPreview styleName="base-rhea" name="file-tree-demo" previewClassName="h-auto" />

File Tree is the files the agent changed, shown as folders you can open. A folder is a [Collapsible](/docs/components/collapsible). A file is a [Button](/docs/components/button). For a single file the agent read or edited, use a [Tool](/docs/ai-elements/tool) line instead.

## Installation

File Tree is built with the [Collapsible](/docs/components/collapsible) and [Button](/docs/components/button) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add collapsible button
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add collapsible button
```

<Step>Copy and paste the following code into your project.</Step>

<ComponentSource name="collapsible" title="components/collapsible/collapsible.templ" />

<Step>Update the import paths to match your project setup.</Step>

</Steps>

</TabsContent>

</CodeTabs>

## Usage

Render nodes recursively. Nest each folder's children in its `collapsible.Content`.

```go showLineNumbers
// Node is a folder when it has children, otherwise a file.
type Node struct {
	Name     string
	Path     string
	Children []Node
}
```

```templ showLineNumbers
templ FileTreeNode(node Node) {
	if len(node.Children) > 0 {
		@collapsible.Collapsible(collapsible.Props{DefaultOpen: true}) {
			@button.Button(button.Props{
				Variant:    button.VariantGhost,
				Size:       button.SizeSm,
				Class:      "w-full justify-start",
				Attributes: collapsible.Trigger(ctx),
			}) {
				@icon.ChevronRight(icon.Props{Class: "transition-transform group-data-panel-open/button:rotate-90"})
				@icon.Folder()
				{ node.Name }
			}
			@collapsible.Content() {
				<div class="ml-4 flex flex-col">
					for _, child := range node.Children {
						@FileTreeNode(child)
					}
				</div>
			}
		}
	} else {
		@button.Button(button.Props{
			Variant: button.VariantGhost,
			Size:    button.SizeSm,
			Class:   "w-full justify-start",
			Href:    "/files/" + node.Path,
		}) {
			@icon.File()
			{ node.Name }
		}
	}
}
```

See [Collapsible](/docs/components/collapsible#file-tree).
