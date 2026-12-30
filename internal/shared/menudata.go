package shared

import (
	"slices"
	"sort"
	"strings"

	"github.com/axadrn/shadcn-templ/v2/internal/registry"
)

// DocSlugs are the markdown-authored docs pages served under /docs/<slug>
// (and their raw markdown under /docs/<slug>.md). cmd/docs registers the
// routes from this list and cmd/sitemap generates the sitemap from it.
var DocSlugs = append([]string{
	"introduction", "installation", "components-json", "package-imports", "theming", "typeset", "dark-mode", "cli", "monorepo", "import-workflow",
	"utils/scroll-fade", "utils/shimmer",
	"registry", "registry/getting-started", "registry/registry-json", "registry/registry-item-json",
}, aiElementSlugs()...)

// aiElements is the page list of the AI Elements section in the order of
// shadcn's ai-elements/base/meta.json. The index page is named Introduction
// here only, the pager uses its title.
var aiElements = []SideLink{
	{Text: "Introduction", Href: "/docs/ai-elements"},
	{Text: "Chain of Thought", Href: "/docs/ai-elements/chain-of-thought"},
	{Text: "Chat", Href: "/docs/ai-elements/chat"},
	{Text: "Checkpoint", Href: "/docs/ai-elements/checkpoint"},
	{Text: "Confirmation", Href: "/docs/ai-elements/confirmation"},
	{Text: "Context", Href: "/docs/ai-elements/context"},
	{Text: "File Tree", Href: "/docs/ai-elements/file-tree"},
	{Text: "Inline Citation", Href: "/docs/ai-elements/inline-citation"},
	{Text: "Message", Href: "/docs/ai-elements/message"},
	{Text: "Model Selector", Href: "/docs/ai-elements/model-selector"},
	{Text: "Plan", Href: "/docs/ai-elements/plan"},
	{Text: "Prompt Input", Href: "/docs/ai-elements/prompt-input"},
	{Text: "Queue", Href: "/docs/ai-elements/queue"},
	{Text: "Reasoning", Href: "/docs/ai-elements/reasoning"},
	{Text: "Sources", Href: "/docs/ai-elements/sources"},
	{Text: "Stack Trace", Href: "/docs/ai-elements/stack-trace"},
	{Text: "Subagent", Href: "/docs/ai-elements/subagent"},
	{Text: "Suggestion", Href: "/docs/ai-elements/suggestion"},
	{Text: "Task", Href: "/docs/ai-elements/task"},
	{Text: "Terminal", Href: "/docs/ai-elements/terminal"},
	{Text: "Test Results", Href: "/docs/ai-elements/test-results"},
	{Text: "Tool", Href: "/docs/ai-elements/tool"},
}

func aiElementSlugs() []string {
	slugs := make([]string, len(aiElements))
	for i, link := range aiElements {
		slugs[i] = strings.TrimPrefix(link.Href, "/docs/")
	}
	return slugs
}

type SideLink struct {
	Text  string
	Href  string
	Icon  string
	Click string
}

// NavItems is the pendant of siteConfig.navItems in shadcn's lib/config.ts,
// reduced to the pages shadcn-templ has (no Directory).
var NavItems = []SideLink{
	{Text: "Home", Href: "/"},
	{Text: "Docs", Href: "/docs/installation"},
	{Text: "Components", Href: "/docs/components"},
	{Text: "Blocks", Href: "/blocks"},
	{Text: "Charts", Href: "/charts/area"},
	{Text: "Typeset", Href: "/typeset"},
	{Text: "Create", Href: "/create"},
}

// TopLevelSections is the 1:1 pendant of TOP_LEVEL_SECTIONS in shadcn's
// docs-sidebar.tsx (mobile-nav.tsx duplicates it verbatim; one Go slice
// serves both modules): same entries, same order, minus Skills, which has no
// shadcn-templ page yet. Their Introduction href is the /docs index page; ours
// lives at /docs/introduction.
var TopLevelSections = []SideLink{
	{Text: "Introduction", Href: "/docs/introduction"},
	{Text: "Components", Href: "/docs/components"},
	{Text: "AI Elements", Href: "/docs/ai-elements"},
	{Text: "Installation", Href: "/docs/installation"},
	{Text: "Theming", Href: "/docs/theming"},
	{Text: "CLI", Href: "/docs/cli"},
	{Text: "Typeset", Href: "/docs/typeset"},
	{Text: "Registry", Href: "/docs/registry"},
	{Text: "Changelog", Href: "/docs/changelog"},
}

// ExcludedSidebarSections is the EXCLUDED_SECTIONS pendant: doc tree folders
// the sidebar does not render as groups. shadcn lists installation,
// dark-mode, changelog and rtl there - all folders shadcn-templ does not have, so
// the map is empty until one of them grows a section.
var ExcludedSidebarSections = map[string]bool{}

// ExcludedSidebarPages is the EXCLUDED_PAGES pendant: pages that stay in the
// section data (the docs pager walks it) but are not rendered inside their
// group because the "Sections" list above already links them. Theirs excludes
// /docs (their Introduction) and /docs/changelog the same way.
var ExcludedSidebarPages = map[string]bool{
	"/docs/introduction": true,
	"/docs/changelog":    true,
}

// PagesNew is the PAGES_NEW pendant of shadcn's lib/docs.ts: docs URLs that
// render the blue "New" dot in the sidebar, the mobile nav and the components
// list. The same pages as the reference's, curated by hand like it.
var PagesNew = []string{
	"/docs/components/trace",
	"/docs/components/code-block",
}

// HasNewComponents reports whether a component page in the sidebar is in
// PagesNew: the components overview renders its New Components section only
// then, an empty one would be a heading over nothing.
func HasNewComponents() bool {
	for _, section := range Sections {
		if section.Title != "Components" {
			continue
		}
		for _, link := range section.Links {
			if PageIsNew(link.Href) {
				return true
			}
		}
	}
	return false
}

// PageIsNew reports whether a docs URL is in PagesNew.
func PageIsNew(href string) bool {
	return slices.Contains(PagesNew, href)
}

type Section struct {
	Title string
	Links []SideLink
}

// loadComponentsFromRegistry reads the registry and generates component links.
func loadComponentsFromRegistry() []SideLink {
	var links []SideLink
	for _, comp := range registry.Components() {
		links = append(links, SideLink{
			Text: comp.Title,
			Href: "/docs/components/" + comp.Name,
		})
	}

	// Sort alphabetically by title
	sort.Slice(links, func(i, j int) bool {
		return links[i].Text < links[j].Text
	})

	return links
}

var Sections = []Section{
	// Group order is the reference's root meta.json tree order: components
	// first, then AI Elements, the (root) Get Started folder, utils and registry
	// (react, helpers and forms have no shadcn-templ pages yet).
	{
		Title: "Components",
		Links: loadComponentsFromRegistry(),
	},
	{
		Title: "AI Elements",
		Links: aiElements,
	},
	// "Get Started" is their root folder title (content/docs/(root)/meta.json);
	// like the reference, the group repeats pages the Sections list also has
	// (Installation, Theming, Typeset, CLI) and hides Introduction and
	// Changelog via ExcludedSidebarPages.
	{
		Title: "Get Started",
		Links: []SideLink{
			{
				Text: "Introduction",
				Href: "/docs/introduction",
			},
			{
				Text: "Installation",
				Href: "/docs/installation",
			},
			// Order per shadcn's (root)/meta.json: components.json follows
			// Installation, CLI follows the Dark Mode link.
			{
				Text: "components.json",
				Href: "/docs/components-json",
			},
			{
				Text: "Package Imports",
				Href: "/docs/package-imports",
			},
			{
				Text: "Theming",
				Href: "/docs/theming",
			},
			{
				Text: "Typeset",
				Href: "/docs/typeset",
			},
			{
				Text: "Dark Mode",
				Href: "/docs/dark-mode",
			},
			{
				Text: "CLI",
				Href: "/docs/cli",
			},
			// Monorepo follows CLI, per shadcn's (root)/meta.json order.
			{
				Text: "Monorepo",
				Href: "/docs/monorepo",
			},
			// Changelog before llms.txt, per shadcn's (root)/meta.json order.
			{
				Text: "Changelog",
				Href: "/docs/changelog",
			},
			{
				Text: "llms.txt",
				Href: "/llms.txt",
			},
			// The archived templUI v1 docs, kept reachable like shadcn's
			// Legacy Docs entry in their Get Started group.
			{
				Text: "templUI v1 Docs",
				Href: "https://v1.shadcn-templ.com",
			},
		},
	},
	// Utilities before Registry, per shadcn's root meta.json section order
	// (utils, registry); the page lists mirror utils/meta.json and the
	// ported subset of registry/meta.json.
	{
		Title: "Utilities",
		Links: []SideLink{
			{
				Text: "scroll-fade",
				Href: "/docs/utils/scroll-fade",
			},
			{
				Text: "shimmer",
				Href: "/docs/utils/shimmer",
			},
		},
	},
	{
		Title: "Registry",
		Links: []SideLink{
			{
				Text: "Introduction",
				Href: "/docs/registry",
			},
			{
				Text: "Getting Started",
				Href: "/docs/registry/getting-started",
			},
			{
				Text: "registry.json",
				Href: "/docs/registry/registry-json",
			},
			{
				Text: "registry-item.json",
				Href: "/docs/registry/registry-item-json",
			},
		},
	},
	// shadcn-templ extra, deliberately its own section at the bottom: the import
	// workflow lives outside the shadcn-parity chapters.
	{
		Title: "Go Module",
		Links: []SideLink{
			{
				Text: "Import Workflow",
				Href: "/docs/import-workflow",
			},
		},
	},
}
