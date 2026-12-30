package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/axadrn/shadcn-templ/v2/internal/shared"
)

// Registry mirrors the repo-root registry.json (shadcn's registry.json
// schema).
type Registry struct {
	Schema   string `json:"$schema"`
	Name     string `json:"name"`
	Homepage string `json:"homepage"`
	Items    []Item `json:"items"`
}

// Item is a registry item in shadcn's registry-item.json schema (the fields
// this generator uses).
type Item struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Categories  []string `json:"categories"`
}

// Category mappings for organizing components
var categoryNames = map[string]string{
	"form-input":        "Form & Input",
	"layout-navigation": "Layout & Navigation",
	"overlays-dialogs":  "Overlays & Dialogs",
	"feedback-status":   "Feedback & Status",
	"display-media":     "Display & Media",
	"misc":              "Misc",
}

// Category order for consistent output
var categoryOrder = []string{
	"form-input",
	"layout-navigation",
	"overlays-dialogs",
	"feedback-status",
	"display-media",
	"misc",
}

// aiElements returns the lines of the AI Elements pages, with the description
// from the head of each page.
func aiElements() (string, error) {
	var out strings.Builder
	for _, slug := range shared.DocSlugs {
		if !strings.HasPrefix(slug, "ai-elements/") {
			continue
		}
		source, err := os.ReadFile("internal/service/content/docs/" + slug + ".md")
		if err != nil {
			return "", err
		}
		var title, description string
		for line := range strings.Lines(string(source)) {
			if v, ok := strings.CutPrefix(line, "title: "); ok {
				title = strings.TrimSpace(v)
			}
			if v, ok := strings.CutPrefix(line, "description: "); ok {
				description = strings.TrimSpace(v)
				break
			}
		}
		fmt.Fprintf(&out, "- [%s](https://shadcn-templ.com/docs/%s): %s\n", title, slug, description)
	}
	return out.String(), nil
}

func main() {
	registryPath := "registry.json"
	outputPath := "static/llms.txt"

	// Read registry.json
	data, err := os.ReadFile(registryPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading registry.json: %v\n", err)
		os.Exit(1)
	}

	var registry Registry
	err = json.Unmarshal(data, &registry)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing registry.json: %v\n", err)
		os.Exit(1)
	}

	// Components are the registry:ui items.
	var components []Item
	for _, item := range registry.Items {
		if item.Type == "registry:ui" {
			components = append(components, item)
		}
	}

	// Group components by category
	componentsByCategory := make(map[string][]Item)
	for _, comp := range components {
		if len(comp.Categories) == 0 {
			// Fallback to "misc" if no category
			componentsByCategory["misc"] = append(componentsByCategory["misc"], comp)
		} else {
			// Add to first category (primary category)
			category := comp.Categories[0]
			if _, known := categoryNames[category]; !known {
				fmt.Fprintf(os.Stderr, "Error: component %q has unknown category %q (known: %s)\n", comp.Name, category, strings.Join(categoryOrder, ", "))
				os.Exit(1)
			}
			componentsByCategory[category] = append(componentsByCategory[category], comp)
		}
	}

	// Sort components within each category alphabetically
	for category := range componentsByCategory {
		sort.Slice(componentsByCategory[category], func(i, j int) bool {
			return componentsByCategory[category][i].Name < componentsByCategory[category][j].Name
		})
	}

	// Generate llms.txt content
	var output strings.Builder

	// Header
	output.WriteString(`# shadcn-templ

> shadcn-templ is a collection of beautifully-designed, accessible components and a code distribution platform for Go. It is built with Go, templ, Tailwind CSS, and vanilla JavaScript ports of Base UI behavior. It works with any Go web stack and pairs with htmx or plain server-side rendering. Open Source. Open Code. AI-Ready. It also comes with a command-line tool to install and manage components and a registry system to publish and distribute code.

## Overview

- [Introduction](https://shadcn-templ.com/docs/introduction): Core principles and getting started guide.
- [CLI](https://shadcn-templ.com/docs/cli): Command-line tool for installing and managing components.
- [Installation](https://shadcn-templ.com/docs/installation): Installation and setup guide.
- [Components](https://shadcn-templ.com/docs/components): Component overview and catalog.
- [AI Elements](https://shadcn-templ.com/docs/ai-elements): Patterns for agentic interfaces, built from shadcn-templ components.
- [GitHub](https://github.com/axadrn/shadcn-templ): Source code and issue tracker.

`)

	// Components by category
	for _, category := range categoryOrder {
		items, exists := componentsByCategory[category]
		if !exists || len(items) == 0 {
			continue
		}

		categoryName := categoryNames[category]
		output.WriteString(fmt.Sprintf("## %s\n\n", categoryName))

		for _, comp := range items {
			docURL := fmt.Sprintf("https://shadcn-templ.com/docs/components/%s", comp.Name)
			output.WriteString(fmt.Sprintf("- [%s](%s): %s\n", comp.Title, docURL, comp.Description))
		}
		output.WriteString("\n")
	}

	elements, err := aiElements()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading the AI Elements pages: %v\n", err)
		os.Exit(1)
	}
	output.WriteString("## AI Elements\n\n" + elements)

	// Write to file
	err = os.WriteFile(outputPath, []byte(output.String()), 0644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing llms.txt: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Generated %s successfully!\n", outputPath)
	fmt.Printf("   Components: %d\n", len(components))
	fmt.Printf("   Categories: %d\n", len(componentsByCategory))
}
