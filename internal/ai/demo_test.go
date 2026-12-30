package ai

import (
	"regexp"
	"slices"
	"testing"
)

// ai-demo.js splits the same markup with this regexp, the records count its
// tokens.
func TestTokens(t *testing.T) {
	script := regexp.MustCompile(`<(?:"[^"]*"|[^">])*>|[^<]+`)
	for _, html := range []string{
		"",
		"text",
		`<p>a > b</p>`,
		`<div class="has-[>svg]:p-2" data-x='a'><br/> x</div>` + "\n tail",
		`<span title="1 < 2 > 0"></span><!-- note --><b></b>`,
	} {
		if got, want := tokens(html), script.FindAllString(html, -1); !slices.Equal(got, want) {
			t.Errorf("tokens(%q) = %q, want %q", html, got, want)
		}
	}
}
