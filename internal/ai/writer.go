package ai

// Writer scripts a reply part by part, in order.
type Writer struct {
	chat   *Chat
	events *[]event
}

func (w *Writer) push(e event) { *w.events = append(*w.events, e) }

// TextOptions are the streaming options of a text or reasoning part.
type TextOptions struct {
	// Delay is the pause in milliseconds between two words, the chat's when
	// it is nil.
	Delay *int
	// Instant writes the text at once.
	Instant bool
}

func (w *Writer) textPart(kind, text string, options []TextOptions) *Writer {
	e := event{kind: kind, id: w.chat.nextID(kind), text: text}
	if len(options) > 0 {
		e.partDelay, e.instant = options[0].Delay, options[0].Instant
	}
	w.push(e)
	return w
}

// Text streams text word by word.
func (w *Writer) Text(text string, options ...TextOptions) *Writer {
	return w.textPart("text", text, options)
}

// Reasoning streams the agent's thinking word by word.
func (w *Writer) Reasoning(text string, options ...TextOptions) *Writer {
	return w.textPart("reasoning", text, options)
}

// Sleep pauses the stream.
func (w *Writer) Sleep(ms int) *Writer {
	w.push(event{kind: "sleep", delay: ms})
	return w
}

// Error ends the stream with an error.
func (w *Writer) Error(text string) *Writer {
	w.push(event{kind: "error", errorText: text})
	return w
}

// SourceURL adds a link the reply is based on.
func (w *Writer) SourceURL(url, title string) *Writer {
	w.push(event{kind: "source-url", part: Part{Type: "source-url", SourceID: w.chat.nextID("source"), URL: url, Title: title}})
	return w
}

// DataOptions are the options of a data part. A part with the ID of an
// earlier one replaces its data.
type DataOptions struct {
	ID        string
	Transient bool
}

// Data adds a "data-<name>" part.
func (w *Writer) Data(name string, data any, options ...DataOptions) *Writer {
	e := event{kind: "data", part: Part{Type: "data-" + name, Data: data}}
	if len(options) > 0 {
		e.id, e.transient = options[0].ID, options[0].Transient
		e.part.ID = options[0].ID
	}
	w.push(e)
	return w
}

// ToolOptions are the options of a tool call. With NeedsApproval the call
// waits for the person, and Output or ErrorText is what follows a yes.
type ToolOptions struct {
	Input         any
	Output        any
	ErrorText     string
	NeedsApproval bool
}

// ToolHandle scripts what a tool call does after its input.
type ToolHandle struct {
	w  *Writer
	id string
}

// Tool adds a "tool-<name>" part.
func (w *Writer) Tool(name string, options ToolOptions) *ToolHandle {
	h := &ToolHandle{w: w, id: w.chat.nextID("call")}
	w.push(event{kind: "tool-input", id: h.id, name: name, part: Part{
		Type: "tool-" + name, ToolCallID: h.id, State: StateInputAvailable, Input: options.Input,
	}})
	if options.NeedsApproval {
		w.push(event{kind: "approval", id: h.id, name: w.chat.nextID("approval"), output: options.Output, errorText: options.ErrorText})
		return h
	}
	if options.Output != nil {
		h.Output(options.Output)
	}
	if options.ErrorText != "" {
		h.Error(options.ErrorText)
	}
	return h
}

func (h *ToolHandle) Sleep(ms int) *ToolHandle {
	h.w.Sleep(ms)
	return h
}

func (h *ToolHandle) Output(output any) *ToolHandle {
	h.w.push(event{kind: "tool-output", id: h.id, output: output, hasOutput: true})
	return h
}

// Preliminary streams an output that a later one replaces.
func (h *ToolHandle) Preliminary(output any) *ToolHandle {
	h.w.push(event{kind: "tool-output", id: h.id, output: output, hasOutput: true, prelim: true})
	return h
}

func (h *ToolHandle) Error(text string) *ToolHandle {
	h.w.push(event{kind: "tool-error", id: h.id, errorText: text})
	return h
}
