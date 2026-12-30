// Package ai scripts the AI Elements examples: the pendant of shadcn's
// @shadcn/helpers/ai-sdk (createChat) with the message states of the AI SDK's
// useChat. A chat is scripted once, Send and Respond return every state the
// client passes through and the pause before it, and Demo plays them in the
// browser. Nothing here talks to a model.
package ai

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Status is useChat's status.
type Status string

const (
	StatusReady     Status = "ready"
	StatusSubmitted Status = "submitted"
	StatusStreaming Status = "streaming"
	StatusError     Status = "error"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// PartState is the state of a text, reasoning or tool part.
type PartState string

const (
	StateStreaming         PartState = "streaming"
	StateDone              PartState = "done"
	StateInputAvailable    PartState = "input-available"
	StateApprovalRequested PartState = "approval-requested"
	StateApprovalResponded PartState = "approval-responded"
	StateOutputAvailable   PartState = "output-available"
	StateOutputError       PartState = "output-error"
	StateOutputDenied      PartState = "output-denied"
)

// Message is the AI SDK's UIMessage.
type Message struct {
	ID    string `json:"id"`
	Role  Role   `json:"role"`
	Parts []Part `json:"parts"`
}

// Part is one part of a message. Type is the AI SDK's: "text", "reasoning",
// "tool-<name>", "data-<name>", "source-url", "step-start".
type Part struct {
	Type  string    `json:"type"`
	Text  string    `json:"text,omitempty"`
	State PartState `json:"state,omitempty"`

	ToolCallID  string    `json:"toolCallId,omitempty"`
	Input       any       `json:"input,omitempty"`
	Output      any       `json:"output,omitempty"`
	Preliminary bool      `json:"preliminary,omitempty"`
	ErrorText   string    `json:"errorText,omitempty"`
	Approval    *Approval `json:"approval,omitempty"`

	SourceID string `json:"sourceId,omitempty"`
	URL      string `json:"url,omitempty"`
	Title    string `json:"title,omitempty"`

	ID   string `json:"id,omitempty"`
	Data any    `json:"data,omitempty"`

	// key is the stream's part id, which the message does not carry.
	key string
}

type Approval struct {
	ID       string `json:"id"`
	Approved *bool  `json:"approved,omitempty"`
}

// MessageText is getMessageText: the text parts of a message.
func MessageText(m Message) string {
	var b strings.Builder
	for _, part := range m.Parts {
		if part.Type == "text" {
			b.WriteString(part.Text)
		}
	}
	return b.String()
}

// State is what useChat returns.
type State struct {
	Messages []Message `json:"messages"`
	Status   Status    `json:"status"`
	Error    string    `json:"error,omitempty"`
}

// Busy reports whether a reply is on its way.
func (s State) Busy() bool {
	return s.Status == StatusSubmitted || s.Status == StatusStreaming
}

// Step is a state and the pause in milliseconds before it.
type Step[S any] struct {
	Delay int `json:"delay"`
	State S   `json:"state"`
}

type event struct {
	kind      string
	delay     int
	id        string
	text      string
	instant   bool
	partDelay *int
	part      Part
	name      string
	errorText string
	output    any
	hasOutput bool
	prelim    bool
	transient bool
}

type turn struct {
	role         Role
	id           string
	events       []event
	message      Message
	resolve      func(*Writer, ToolCall)
	continuation bool
	lastEvents   []event
}

// Chat is a scripted conversation, createChat's result.
type Chat struct {
	turns   []*turn
	pending []event
	ids     map[string]int
}

func CreateChat() *Chat {
	return &Chat{ids: map[string]int{}}
}

func (c *Chat) nextID(prefix string) string {
	c.ids[prefix]++
	return fmt.Sprintf("%s-%d", prefix, c.ids[prefix])
}

func (c *Chat) takePending() []event {
	events := c.pending
	c.pending = nil
	return events
}

// User scripts a message of the person.
func (c *Chat) User(text string) *Chat {
	t := &turn{role: RoleUser, id: c.nextID("msg")}
	t.events = append(c.takePending(), event{kind: "text", id: "text-1", text: text, instant: true})
	t.message = Message{ID: t.id, Role: RoleUser, Parts: []Part{{Type: "text", Text: text}}}
	c.turns = append(c.turns, t)
	return c
}

// Sleep delays the next turn.
func (c *Chat) Sleep(ms int) *Chat {
	c.pending = append(c.pending, event{kind: "sleep-before", delay: ms})
	return c
}

// Assistant scripts a reply.
func (c *Chat) Assistant(script func(w *Writer)) *Chat {
	t := &turn{role: RoleAssistant, events: c.takePending()}
	t.continuation = c.paused()
	if t.continuation {
		t.events = append(t.events, event{kind: "step-start"})
	}
	script(&Writer{chat: c, events: &t.events})
	t.id = c.nextID("msg")
	t.message = Message{ID: t.id, Role: RoleAssistant, Parts: materialize(t.events)}
	c.turns = append(c.turns, t)
	return c
}

// Continue scripts the reply after a tool call that waited for the person:
// call holds the decision.
func (c *Chat) Continue(script func(w *Writer, call ToolCall)) *Chat {
	if !c.paused() {
		panic("ai: Continue needs a turn before it that waits for an approval")
	}
	c.turns = append(c.turns, &turn{
		role: RoleAssistant, id: c.nextID("msg"), events: c.takePending(), resolve: script, continuation: true,
	})
	return c
}

func (c *Chat) paused() bool {
	if len(c.turns) == 0 {
		return false
	}
	last := c.turns[len(c.turns)-1]
	return last.role == RoleAssistant && (last.resolve != nil || len(pendingCalls(last.events)) > 0)
}

// Get returns the first count messages, all of them without an argument.
func (c *Chat) Get(count ...int) []Message {
	limit := len(c.turns)
	if i := slices.IndexFunc(c.turns, func(t *turn) bool { return t.resolve != nil }); i >= 0 {
		limit = i
	}
	if len(count) > 0 {
		if count[0] > limit {
			panic("ai: Get cannot return a turn that waits for a decision")
		}
		limit = count[0]
	}
	messages := []Message{}
	for _, t := range c.turns[:limit] {
		messages = append(messages, t.message)
	}
	return messages
}

// Next returns the scripted message of the person after messages, nil when
// none is left.
func (c *Chat) Next(messages []Message) *Message {
	for _, t := range c.turns[c.latest(messages)+1:] {
		if t.role == RoleUser {
			m := t.message
			return &m
		}
	}
	return nil
}

func (c *Chat) latest(messages []Message) int {
	latest := -1
	for i, t := range c.turns {
		if slices.ContainsFunc(messages, func(m Message) bool { return m.ID == t.id }) {
			latest = i
		}
	}
	if latest == -1 && len(messages) > 0 {
		last := messages[len(messages)-1]
		latest = slices.IndexFunc(c.turns, func(t *turn) bool {
			return t.resolve == nil && t.role == last.Role && MessageText(t.message) == MessageText(last)
		})
	}
	return latest
}

// ToolCall is the call a Continue turn answers.
type ToolCall struct {
	ID       string
	Name     string
	Input    any
	Output   any
	Approved bool
	Denied   bool
}

type pendingCall struct {
	input    event
	approval *event
}

func pendingCalls(events []event) []pendingCall {
	var calls []pendingCall
	for _, e := range events {
		if e.kind != "tool-input" {
			continue
		}
		resolved := slices.ContainsFunc(events, func(o event) bool {
			return o.id == e.id && ((o.kind == "tool-output" && !o.prelim) || o.kind == "tool-error" || o.kind == "tool-denied")
		})
		if resolved {
			continue
		}
		call := pendingCall{input: e}
		if i := slices.IndexFunc(events, func(o event) bool { return o.kind == "approval" && o.id == e.id }); i >= 0 {
			call.approval = &events[i]
		}
		calls = append(calls, call)
	}
	return calls
}

// continuationEvents is materializeDeferredTurn: a step boundary, the result
// of the decision, then what the script adds.
func (c *Chat) continuationEvents(index int, messages []Message) []event {
	t := c.turns[index]
	events := append(slices.Clone(t.events), event{kind: "step-start"})
	previous := index - 1
	for previous >= 0 && c.turns[previous].role != RoleAssistant {
		previous--
	}
	var call ToolCall
	if previous >= 0 {
		from := c.turns[previous].events
		if c.turns[previous].resolve != nil {
			from = c.turns[previous].lastEvents
		}
		for _, p := range pendingCalls(from) {
			call = ToolCall{ID: p.input.id, Name: p.input.name, Input: p.input.part.Input}
			if p.approval == nil {
				continue
			}
			decided := findApproval(messages, p.input.id)
			if decided == nil || decided.Approved == nil {
				continue
			}
			call.Approved, call.Denied = *decided.Approved, !*decided.Approved
			switch {
			case call.Denied:
				events = append(events, event{kind: "tool-denied", id: p.input.id})
			case p.approval.errorText != "":
				events = append(events, event{kind: "tool-error", id: p.input.id, errorText: p.approval.errorText})
			default:
				call.Output = p.approval.output
				events = append(events, event{kind: "tool-output", id: p.input.id, output: p.approval.output, hasOutput: true})
			}
		}
	}
	t.resolve(&Writer{chat: c, events: &events}, call)
	t.lastEvents = events
	return events
}

func findApproval(messages []Message, toolCallID string) *Approval {
	for _, m := range messages {
		for _, p := range m.Parts {
			if p.ToolCallID == toolCallID && p.Approval != nil {
				return p.Approval
			}
		}
	}
	return nil
}

// Send is useChat's sendMessage: message joins the state's messages and the
// scripted reply streams, delay milliseconds between two words.
func (c *Chat) Send(state State, message Message, delay int) []Step[State] {
	state.Messages = append(slices.Clone(state.Messages), message)
	return c.request(state, delay)
}

// Respond is addToolApprovalResponse with an automatic send: the decision
// joins the tool call and the scripted continuation streams.
func (c *Chat) Respond(state State, approvalID string, approved bool, delay int) []Step[State] {
	state.Messages = slices.Clone(state.Messages)
	for i, m := range state.Messages {
		for j, p := range m.Parts {
			if p.Approval != nil && p.Approval.ID == approvalID {
				m.Parts = slices.Clone(m.Parts)
				m.Parts[j].State = StateApprovalResponded
				m.Parts[j].Approval = &Approval{ID: approvalID, Approved: &approved}
				state.Messages[i] = m
			}
		}
	}
	return c.request(state, delay)
}

var wordRe = regexp.MustCompile(`\S+\s*`)

// client is the AI SDK's side of a stream: the state and the steps so far.
type client struct {
	state   State
	steps   []Step[State]
	delay   int
	message Message
	// mounted says that the last step added a tool call.
	mounted bool
	// index is the reply's place in the messages, -1 until it is written.
	index int
}

// record appends the current state. States without a pause between them are
// one state, the browser never paints the ones before the last. The submitted
// state and a new tool call stay states of their own: React commits them, so a
// replayed reply mounts anew and a row mounts before its output opens it.
func (cl *client) record() {
	s := cl.state
	s.Messages = slices.Clone(s.Messages)
	if n := len(cl.steps); n > 1 && cl.delay == 0 && !cl.mounted {
		cl.steps[n-1].State = s
		return
	}
	cl.steps = append(cl.steps, Step[State]{Delay: cl.delay, State: s})
	cl.delay, cl.mounted = 0, false
}

// write is processUIMessageStream's write: the reply is visible.
func (cl *client) write() {
	m := cl.message
	m.Parts = append([]Part{}, m.Parts...)
	cl.state.Messages = slices.Clone(cl.state.Messages)
	if cl.index < 0 {
		cl.index = len(cl.state.Messages)
		cl.state.Messages = append(cl.state.Messages, m)
	} else {
		cl.state.Messages[cl.index] = m
	}
	cl.state.Status = StatusStreaming
	cl.record()
}

func (cl *client) part(match func(Part) bool) *Part {
	for i := len(cl.message.Parts) - 1; i >= 0; i-- {
		if match(cl.message.Parts[i]) {
			return &cl.message.Parts[i]
		}
	}
	return nil
}

func (c *Chat) request(state State, delay int) []Step[State] {
	next := c.latest(state.Messages) + 1
	for next < len(c.turns) && c.turns[next].role != RoleAssistant {
		next++
	}
	if next >= len(c.turns) {
		panic("ai: no assistant response found for this transcript")
	}
	t := c.turns[next]
	events := t.events
	if t.resolve != nil {
		events = c.continuationEvents(next, state.Messages)
	}

	cl := &client{index: -1, message: Message{Role: RoleAssistant, Parts: []Part{}}}
	cl.state = state
	cl.state.Status, cl.state.Error = StatusSubmitted, ""
	cl.steps = []Step[State]{{State: cl.state}}
	// A reply after a decision goes on in the last message.
	if last := len(state.Messages) - 1; state.Messages[last].Role == RoleAssistant {
		cl.index, cl.message = last, state.Messages[last]
		cl.message.Parts = slices.Clone(cl.message.Parts)
	}

	started := false
	start := func() {
		if started {
			return
		}
		started = true
		if !t.continuation {
			cl.message.ID = t.id
			cl.write()
		}
	}
	for _, e := range events {
		if e.kind == "sleep-before" {
			cl.delay += e.delay
			continue
		}
		start()
		switch e.kind {
		case "sleep":
			cl.delay += e.delay
		case "text", "reasoning":
			cl.message.Parts = append(cl.message.Parts, Part{Type: e.kind, State: StateStreaming, key: e.id})
			cl.write()
			deltas := wordRe.FindAllString(e.text, -1)
			if e.instant || deltas == nil {
				deltas = []string{e.text}
			}
			pause := delay
			if e.partDelay != nil {
				pause = *e.partDelay
			}
			for _, delta := range deltas {
				cl.delay += pause
				cl.message.Parts[len(cl.message.Parts)-1].Text += delta
				cl.write()
			}
			cl.message.Parts[len(cl.message.Parts)-1].State = StateDone
			cl.write()
		case "step-start":
			cl.message.Parts = append(cl.message.Parts, Part{Type: "step-start"})
		case "error":
			cl.state.Status, cl.state.Error = StatusError, e.errorText
			cl.record()
			return cl.steps
		default:
			if applyEvent(cl, e) {
				cl.write()
				cl.mounted = e.kind == "tool-input"
			}
		}
	}
	start()
	cl.state.Status = StatusReady
	cl.record()
	return cl.steps
}

// applyEvent applies an event that is one chunk and reports whether the
// message changed.
func applyEvent(cl *client, e event) bool {
	call := func(p Part) bool { return p.ToolCallID == e.id }
	switch e.kind {
	case "tool-input", "source-url":
		cl.message.Parts = append(cl.message.Parts, e.part)
	case "approval":
		p := cl.part(call)
		p.State, p.Approval = StateApprovalRequested, &Approval{ID: e.name}
	case "tool-output":
		p := cl.part(call)
		p.State, p.Output, p.Preliminary = StateOutputAvailable, e.output, e.prelim
	case "tool-error":
		p := cl.part(call)
		p.State, p.ErrorText = StateOutputError, e.errorText
	case "tool-denied":
		cl.part(call).State = StateOutputDenied
	case "data":
		if e.transient {
			return false
		}
		if e.id != "" {
			if p := cl.part(func(p Part) bool { return p.Type == e.part.Type && p.ID == e.id }); p != nil {
				p.Data = e.part.Data
				return true
			}
		}
		cl.message.Parts = append(cl.message.Parts, e.part)
	}
	return true
}

// materialize returns the parts of a finished turn.
func materialize(events []event) []Part {
	cl := &client{index: -1, message: Message{Parts: []Part{}}}
	for _, e := range events {
		switch e.kind {
		case "sleep", "sleep-before", "error":
		case "text", "reasoning":
			cl.message.Parts = append(cl.message.Parts, Part{Type: e.kind, Text: e.text, State: StateDone, key: e.id})
		case "step-start":
			cl.message.Parts = append(cl.message.Parts, Part{Type: "step-start"})
		default:
			applyEvent(cl, e)
		}
	}
	return cl.message.Parts
}
