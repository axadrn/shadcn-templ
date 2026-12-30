package ai

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
)

type obj = map[string]any

// testdata/usechat.json holds the states the AI SDK's Chat passes through for
// the same scripts, played with @shadcn/helpers/ai-sdk at the pin.
func TestStatesMatchUseChat(t *testing.T) {
	raw, err := os.ReadFile("testdata/usechat.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string][]Step[State]
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}

	play := func(messages []Message, run func(State) []Step[State]) []Step[State] {
		initial := State{Messages: messages, Status: StatusReady}
		steps := []Step[State]{{State: initial}}
		if run != nil {
			steps = append(steps, run(initial)...)
		}
		return steps
	}
	send := func(c *Chat, delay int) func(State) []Step[State] {
		return func(s State) []Step[State] { return c.Send(s, *c.Next(s.Messages), delay) }
	}
	forty := 40

	tools := CreateChat().User("Which one?").Assistant(func(w *Writer) {
		w.Reasoning("Let me look at it.", TextOptions{Delay: &forty}).Sleep(300)
		w.Tool("run", ToolOptions{Input: obj{"command": "node"}}).Sleep(900).Preliminary(obj{"stdout": ""}).Sleep(100).Output(obj{"stdout": "v24"})
		w.Tool("run", ToolOptions{Input: obj{"command": "pnpm"}}).Sleep(900).Error("command not found")
		w.SourceURL("https://go.dev", "Go").Data("plan", obj{"n": 1}, DataOptions{ID: "p"}).Sleep(50).Data("plan", obj{"n": 2}, DataOptions{ID: "p"})
		w.Text("Node 24 is  installed.\n\nNot pnpm.")
	})
	approval := func(approved bool) []Step[State] {
		c := CreateChat().User("Clean up.").Sleep(600).Assistant(func(w *Writer) {
			w.Reasoning("I should ask.").Sleep(400)
			w.Tool("run", ToolOptions{Input: obj{"command": "rm"}, NeedsApproval: true, Output: obj{"stdout": "ok"}})
		}).Continue(func(w *Writer, call ToolCall) {
			w.Sleep(600)
			if call.Approved {
				w.Text("Removed it.")
			} else {
				w.Text("Left it.")
			}
		})
		return play([]Message{}, func(s State) []Step[State] {
			steps := send(c, 20)(s)
			return append(steps, c.Respond(steps[len(steps)-1].State, "approval-1", approved, 20)...)
		})
	}
	turns := CreateChat().User("One").Assistant(func(w *Writer) { w.Text("First reply") }).
		User("Two").Sleep(200).Assistant(func(w *Writer) { w.Sleep(100).Text("Second") })
	failing := CreateChat().User("One").Assistant(func(w *Writer) { w.Text("Half a").Error("Lost it") })
	transcript := CreateChat().User("One").Assistant(func(w *Writer) {
		w.Reasoning("R").Text("T")
		w.Tool("run", ToolOptions{Input: obj{"a": 1}}).Sleep(5).Output(obj{"b": 1})
		w.Tool("run", ToolOptions{Input: obj{"a": 2}}).Error("no")
	})

	got := map[string][]Step[State]{
		"tools":      play([]Message{}, send(tools, 20)),
		"approved":   approval(true),
		"denied":     approval(false),
		"turns":      play(turns.Get(2), send(turns, 30)),
		"error":      play([]Message{}, send(failing, 30)),
		"transcript": play(transcript.Get(), nil),
	}
	for name, steps := range got {
		// The recording has no submitted state and no new tool call that was
		// replaced at once.
		for i := 1; i < len(steps); i++ {
			if steps[i].Delay == 0 && replacedAtOnce(steps[i-1].State) {
				steps[i].Delay = steps[i-1].Delay
				steps = slices.Delete(steps, i-1, i)
				i--
			}
		}
		if len(steps) != len(want[name]) {
			t.Errorf("%s: %d states, the AI SDK has %d", name, len(steps), len(want[name]))
		}
		for i := range min(len(steps), len(want[name])) {
			g, w := normalize(t, steps[i]), normalize(t, want[name][i])
			if !reflect.DeepEqual(g, w) {
				gj, _ := json.Marshal(g)
				wj, _ := json.Marshal(w)
				t.Errorf("%s state %d:\n got %s\nwant %s", name, i, gj, wj)
				break
			}
		}
	}
}

func replacedAtOnce(s State) bool {
	if s.Status == StatusSubmitted {
		return true
	}
	if len(s.Messages) == 0 {
		return false
	}
	parts := s.Messages[len(s.Messages)-1].Parts
	return len(parts) > 0 && parts[len(parts)-1].State == StateInputAvailable
}

func normalize(t *testing.T, step Step[State]) any {
	t.Helper()
	raw, err := json.Marshal(step)
	if err != nil {
		t.Fatal(err)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatal(err)
	}
	return v
}
