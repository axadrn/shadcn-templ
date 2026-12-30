package pages

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/axadrn/shadcn-templ/v2/internal/registryapi"
)

func readCreateInteractionSource(t *testing.T, path string) string {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(source)
}

func TestCreateCodeTabsUseControlledToggleGroupContract(t *testing.T) {
	templateSource := readCreateInteractionSource(t, "create.templ")
	clientSource := readCreateInteractionSource(t, "../../../assets/js/create.js")

	if !regexp.MustCompile(`Value:\s+\[\]string\{"new-project"\}`).MatchString(templateSource) {
		t.Fatal("Get Code tabs must render as a controlled ToggleGroup")
	}
	if !strings.Contains(templateSource, "data-pressed:bg-neutral-700/70") {
		t.Fatal("Get Code tabs must use Base UI's data-pressed state")
	}
	for _, want := range []string{
		`document.addEventListener("toggle-group-value-change"`,
		`activeTab = e.detail.value[0] || "new-project"`,
		`toggle.toggleAttribute("data-pressed", on)`,
	} {
		if !strings.Contains(clientSource, want) {
			t.Fatalf("Get Code tab behavior is missing %q", want)
		}
	}
	if strings.Contains(clientSource, `data-state`) {
		t.Fatal("create client still uses Radix data-state semantics for Base UI toggles")
	}
}

func TestCreateCopyModeUsesControlledToggleGroupContract(t *testing.T) {
	templateSource := readCreateInteractionSource(t, "create.templ")
	clientSource := readCreateInteractionSource(t, "../../../assets/js/create.js")

	if !regexp.MustCompile(`Value:\s+\[\]string\{"prompt"\}`).MatchString(templateSource) {
		t.Fatal("the copy mode must render as a controlled ToggleGroup")
	}
	for _, want := range []string{
		`copyMode = e.detail.value[0] || copyMode`,
		`renderToggleGroup("[data-templ-create-copy-mode]", copyMode)`,
	} {
		if !strings.Contains(clientSource, want) {
			t.Fatalf("copy mode behavior is missing %q", want)
		}
	}
}

// /create starts with rhea: the server's default and the client's are one.
func TestCreateStartsWithRhea(t *testing.T) {
	if registryapi.DefaultConfig.Style != "rhea" {
		t.Fatalf("server default style %q", registryapi.DefaultConfig.Style)
	}
	configSource := readCreateInteractionSource(t, "../../../assets/js/create-config.js")
	if !regexp.MustCompile(`DEFAULT_CONFIG = \{\s+base: "base",\s+style: "rhea"`).MatchString(configSource) {
		t.Fatal("client default style is not rhea")
	}
	if source := readCreateInteractionSource(t, "create.templ"); strings.Contains(source, "--preset b0") {
		t.Fatal("create.templ still shows the codec default preset")
	}
}

func TestCreatePreviewCardsUseControlledToggleGroupContract(t *testing.T) {
	source := readCreateInteractionSource(t, "create_preview_cards.templ")

	for _, value := range []string{"cooking", "half"} {
		pattern := regexp.MustCompile(`Value:\s+\[\]string\{"` + value + `"\}`)
		if !pattern.MatchString(source) {
			t.Fatalf("preview ToggleGroup %q must be controlled", value)
		}
	}
	if strings.Count(source, `document.addEventListener("toggle-group-value-change"`) < 2 {
		t.Fatal("controlled preview ToggleGroups must consume group value changes")
	}
	if strings.Contains(source, `setAttribute("data-state"`) {
		t.Fatal("create preview cards still write Radix data-state semantics")
	}
}

func TestCreateMonorepoSwitch(t *testing.T) {
	source := readCreateInteractionSource(t, "create.templ")
	for _, want := range []string{`For: "monorepo"`, `switchcomp.Switch(switchcomp.Props{ID: "monorepo"})`} {
		if !strings.Contains(source, want) {
			t.Errorf("create.templ misses %q", want)
		}
	}
	script := readCreateInteractionSource(t, "../../../assets/js/create.js")
	for _, want := range []string{`MONOREPO_TEMPLATE = "templ-monorepo"`, `" --monorepo"`, `template: DEFAULT_TEMPLATE`} {
		if !strings.Contains(script, want) {
			t.Errorf("create.js misses %q", want)
		}
	}
}
