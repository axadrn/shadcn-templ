package modules

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// A prompt with more than 12 lines starts collapsed, other code never does.
func TestCodeFigureCollapsesLongPrompts(t *testing.T) {
	t.Setenv("SHIKI_URL", "http://127.0.0.1:1")
	render := func(p CodeFigureProps) string {
		var out bytes.Buffer
		if err := CodeFigure(p).Render(context.Background(), &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	lines := func(n int) string { return strings.TrimSuffix(strings.Repeat("a line of the prompt\n", n), "\n") }
	const marker = "data-templ-docs-collapsible-toggle"

	long := render(CodeFigureProps{Language: "txt", Title: "Prompt", Prompt: true, Code: lines(13)})
	if strings.Count(long, marker) != 2 || !strings.Contains(long, `aria-expanded="false"`) {
		t.Error("a prompt of 13 lines must start collapsed")
	}
	if strings.Contains(render(CodeFigureProps{Language: "txt", Prompt: true, Code: lines(12) + "\n"}), marker) {
		t.Error("a prompt of 12 lines must not collapse")
	}
	if strings.Contains(render(CodeFigureProps{Language: "txt", Code: lines(13)}), marker) {
		t.Error("code that is no prompt must not collapse")
	}
}
