---
title: Test Results
description: Displays a test run by the agent, with its suites and failures.
---

<ComponentPreview styleName="base-rhea" name="test-results-demo" previewClassName="h-auto" />

Test Results is a test run by the agent. The summary line counts what passed and failed. Open it to see each suite, its tests, and the error for each failure.

Test Results is built with `trace.Trace` with a `trace.Collapsible` for the run and for each suite.

## Installation

Test Results is built with the [Trace](/docs/components/trace) and [Code Block](/docs/components/code-block) components.

<CodeTabs>

<TabsList>
  <TabsTrigger value="cli">Command</TabsTrigger>
  <TabsTrigger value="manual">Manual</TabsTrigger>
</TabsList>
<TabsContent value="cli">

```bash
shadcn-templ add trace code-block
```

</TabsContent>

<TabsContent value="manual">

<Steps className="mb-0 pt-2">

<Step>Install the required shadcn-templ dependencies:</Step>

```bash
shadcn-templ add collapsible code-block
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
	"github.com/axadrn/shadcn-templ/v2/components/codeblock"
	"github.com/axadrn/shadcn-templ/v2/components/icon"
	"github.com/axadrn/shadcn-templ/v2/components/trace"
)
```

```templ showLineNumbers
@trace.Trace() {
	@trace.Collapsible() {
		@trace.CollapsibleTrigger() {
			@trace.Line(trace.LineProps{Status: trace.StatusError}) {
				@trace.Icon() {
					@icon.FlaskConical()
				}
				@trace.Title() {
					Ran 2 tests, 1 failed
				}
			}
		}
		@trace.CollapsibleContent() {
			@trace.Trace() {
				@trace.Line() {
					@trace.Icon() {
						@icon.Check()
					}
					@trace.Title() {
						creates a user
					}
				}
				@trace.Collapsible() {
					@trace.CollapsibleTrigger() {
						@trace.Line(trace.LineProps{Status: trace.StatusError}) {
							@trace.Icon() {
								@icon.X()
							}
							@trace.Title() {
								updates a user profile
							}
						}
					}
					@trace.CollapsibleContent() {
						@codeblock.CodeBlock(codeblock.Props{Size: codeblock.SizeSm}) {
							@codeblock.Content(codeblock.ContentProps{Wrap: true, Class: "max-h-64"}) {
								Expected status 200, received 500
							}
						}
					}
				}
			}
		}
	}
}
```

## Suites

Group tests by file. Each suite is a collapsible line with a `Trace` of its tests. Open the suites that have a failure.

<ComponentPreview styleName="base-rhea" name="test-results-suites" previewClassName="h-auto" />

```templ showLineNumbers
@trace.Collapsible(trace.CollapsibleProps{DefaultOpen: failed > 0}) {
	@trace.CollapsibleTrigger() {
		@trace.Line(trace.LineProps{Status: utils.IfElse(failed > 0, trace.StatusError, "")}) {
			@trace.Icon() {
				@icon.FileCode()
			}
			@trace.Title() {
				user-api.test.ts, 14 tests, 2 failed
			}
		}
	}
	@trace.CollapsibleContent() {
		@trace.Trace() {
			// one line per test
		}
	}
}
```

## On the Server

Run the tests as a tool and render its output. For Go tests, `go test -json ./...` prints one JSON object per event, with the package, the test and whether it passed, so there a suite is a package. The tool states map the same way as in [Tool](/docs/ai-elements/tool#states).

```go showLineNumbers
// Test is one test of a run.
type Test struct {
	Package string
	Name    string
	Output  string
	Failed  bool
}
```

```templ showLineNumbers
templ TestResultsLine(id string, tests []Test) {
	{{ failed := 0 }}
	for _, test := range tests {
		if test.Failed {
			{{ failed++ }}
		}
	}
	@trace.Collapsible(trace.CollapsibleProps{Attributes: templ.Attributes{"id": id}, DefaultOpen: failed > 0}) {
		@trace.CollapsibleTrigger() {
			@trace.Line(trace.LineProps{Status: utils.IfElse(failed > 0, trace.StatusError, "")}) {
				@trace.Icon() {
					@icon.FlaskConical()
				}
				@trace.Title() {
					if failed > 0 {
						Ran { len(tests) } tests, { failed } failed
					} else {
						Ran { len(tests) } tests
					}
				}
			}
		}
		@trace.CollapsibleContent() {
			// the suites
		}
	}
}
```

## API Reference

See [Trace](/docs/components/trace#api-reference).
