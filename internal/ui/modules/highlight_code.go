package modules

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"strings"
)

// highlightedCode is the /lines answer of the highlighter: one HTML string
// per line, and per cut the line being written there. Its spans carry
// text-(--shiki-light) dark:text-(--shiki-dark).
type highlightedCode struct {
	Lines []string `json:"lines"`
	Tails []string `json:"tails"`
}

// HighlightCode is shadcn's highlightCode for the code-block examples: one
// HTML string per line of code. It runs on the server, and the production
// image has the result baked in like the docs' code. Without a highlighter
// the lines are plain text.
func HighlightCode(ctx context.Context, code, language string) []string {
	return highlightCode(ctx, code, language, nil).Lines
}

// HighlightStream is useHighlightedCode for code that streams: steps are the
// lengths of the code so far, and the result holds the lines at each step.
func HighlightStream(ctx context.Context, code, language string, steps []int) [][]string {
	result := highlightCode(ctx, code, language, steps)
	out := make([][]string, len(steps))
	for i, step := range steps {
		done := strings.Count(strings.TrimSuffix(code[:step], "\n"), "\n")
		tail := ""
		if i < len(result.Tails) {
			tail = result.Tails[i]
		}
		out[i] = append(append([]string{}, result.Lines[:done]...), tail)
	}
	return out
}

func highlightCode(ctx context.Context, code, language string, steps []int) highlightedCode {
	code = strings.TrimSuffix(code, "\n")
	// The highlighter counts UTF-16 units and never sees a trailing newline.
	cuts := make([]int, len(steps))
	for i, step := range steps {
		text := strings.TrimSuffix(code[:min(step, len(code))], "\n")
		for _, r := range text {
			cuts[i]++
			if r > 0xFFFF {
				cuts[i]++
			}
		}
	}
	key := fmt.Sprintf("lines|%s|%v|%s", language, cuts, code)
	decode := func(raw string) (out highlightedCode, ok bool) {
		return out, json.Unmarshal([]byte(raw), &out) == nil
	}
	cacheMutex.RLock()
	raw, ok := cache[key]
	cacheMutex.RUnlock()
	if !ok {
		loadBakedCache()
		raw, ok = bakedCache[hashCacheKey(key)]
	}
	if ok {
		if out, ok := decode(raw); ok {
			return out
		}
	}
	if language == "text" {
		// Not a language of the highlighter: plain lines, like shadcn's.
	} else if os.Getenv("GO_ENV") != "production" || os.Getenv("SHIKI_URL") != "" {
		raw, err := requestLines(ctx, code, language, cuts)
		if err == nil {
			if out, ok := decode(raw); ok {
				cacheMutex.Lock()
				cache[key] = raw
				cacheMutex.Unlock()
				return out
			}
		}
		log.Printf("WARN: highlighting %s lines: %v. Returning plain code.", language, err)
	} else {
		log.Printf("WARN: highlight cache miss for %s lines (%d bytes), serving plain code", language, len(code))
	}
	plain := highlightedCode{}
	for _, line := range strings.Split(code, "\n") {
		plain.Lines = append(plain.Lines, html.EscapeString(line))
	}
	for _, step := range steps {
		text := strings.TrimSuffix(code[:min(step, len(code))], "\n")
		plain.Tails = append(plain.Tails, html.EscapeString(text[strings.LastIndex(text, "\n")+1:]))
	}
	return plain
}

func requestLines(ctx context.Context, code, language string, cuts []int) (string, error) {
	body, err := json.Marshal(map[string]any{"code": code, "lang": language, "cuts": cuts})
	if err != nil {
		return "", err
	}
	url := strings.TrimSuffix(shikiServiceURL, "/highlight") + "/lines"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var b bytes.Buffer
	if _, err := b.ReadFrom(resp.Body); err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, b.String())
	}
	return b.String(), nil
}
