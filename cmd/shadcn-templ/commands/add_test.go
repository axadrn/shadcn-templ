package commands

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// add --all takes only the ui components the project's style has.
func TestAllComponentNamesRespectsStyle(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /r/registry.json", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"items":[{"name":"button","type":"registry:ui"},{"name":"code-block","type":"registry:ui"}]}`))
	})
	mux.HandleFunc("GET /r/styles/base-vega/registry.json", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"items":[
			{"name":"index","type":"registry:style"},
			{"name":"utils","type":"registry:lib"},
			{"name":"sidebar-07","type":"registry:block"},
			{"name":"dialog","type":"registry:ui"},
			{"name":"button","type":"registry:ui"}
		]}`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	names, err := allComponentNames(server.URL, "base-vega")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"button", "dialog"}; !slices.Equal(names, want) {
		t.Fatalf("names %v, want %v", names, want)
	}
	if _, err := allComponentNames(server.URL, "base-nova"); err == nil {
		t.Fatal("a style without a catalog must fail")
	}
}
