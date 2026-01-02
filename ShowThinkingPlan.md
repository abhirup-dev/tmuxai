# Thinking Traces in Chat Pane (OpenRouter) Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Show verbatim OpenRouter reasoning traces in the chat pane alongside the assistant response (no toggle), without affecting XML action parsing or the input prompt.

**Architecture:** Extend the OpenRouter chat-completions response model to capture `message.reasoning` and `message.reasoning_details`. Keep reasoning separate from the XML-tagged response text, then render it just before the assistant’s normal message output. Enable reasoning tokens by sending a `reasoning` payload on OpenRouter requests. Do not append reasoning to history or the XML parser to avoid accidental command execution if the trace contains tags.

**Tech Stack:** Go, OpenRouter Chat Completions API (reasoning tokens), tmuxai internal manager/CLI.

**Plan note:** Save this plan to `docs/plans/YYYY-MM-DD-thinking-traces.md` before implementation.

### Task 1: Capture reasoning from OpenRouter responses

**Files:**
- Modify: `internal/ai_client.go`
- Modify: `internal/ai_client_test.go`

**Step 1: Write the failing test**

```go
func TestChatCompletionReasoningExtraction(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok","reasoning":"thoughts"}}]}`))
	}))
	defer server.Close()

	cfg := &config.Config{
		OpenRouter: config.OpenRouterConfig{
			APIKey:  "test-key",
			BaseURL: server.URL,
		},
	}

	client := NewAiClient(cfg)
	msg := []Message{{Role: "user", Content: "hi"}}
	resp, err := client.ChatCompletion(context.Background(), msg, "model")
	if err != nil {
		t.Fatalf("ChatCompletion error: %v", err)
	}
	if resp.Content != "ok" {
		t.Fatalf("expected content 'ok', got %q", resp.Content)
	}
	if resp.Reasoning != "thoughts" {
		t.Fatalf("expected reasoning 'thoughts', got %q", resp.Reasoning)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal -run TestChatCompletionReasoningExtraction -v`
Expected: FAIL (signature/type mismatch or missing reasoning fields).

**Step 3: Write minimal implementation**

In `internal/ai_client.go`, add reasoning-aware types and return struct:

```go
type ReasoningConfig struct {
	Enabled   bool   `json:"enabled,omitempty"`
	Effort    string `json:"effort,omitempty"`
	MaxTokens int    `json:"max_tokens,omitempty"`
	Exclude   bool   `json:"exclude,omitempty"`
}

type ReasoningDetail struct {
	Type    string   `json:"type"`
	Text    string   `json:"text,omitempty"`
	Summary string   `json:"summary,omitempty"`
	Data    string   `json:"data,omitempty"`
	Index   int      `json:"index,omitempty"`
	Format  string   `json:"format,omitempty"`
	ID      string   `json:"id,omitempty"`
}

type AIModelResponse struct {
	Content          string
	Reasoning        string
	ReasoningDetails []ReasoningDetail
}

// Message represents a chat message
// (extend existing struct)
type Message struct {
	Role             string            `json:"role"`
	Content          string            `json:"content"`
	Reasoning        string            `json:"reasoning,omitempty"`
	ReasoningDetails []ReasoningDetail `json:"reasoning_details,omitempty"`
}

type ChatCompletionRequest struct {
	Model     string           `json:"model,omitempty"`
	Messages  []Message        `json:"messages"`
	Reasoning *ReasoningConfig `json:"reasoning,omitempty"`
}
```

Update `ChatCompletion` to return `AIModelResponse` and enable reasoning for OpenRouter:

```go
if provider == "openrouter" {
	reqBody.Reasoning = &ReasoningConfig{Enabled: true}
}
// ... unmarshal response
if len(completionResp.Choices) > 0 {
	msg := completionResp.Choices[0].Message
	return AIModelResponse{
		Content:          msg.Content,
		Reasoning:        msg.Reasoning,
		ReasoningDetails: msg.ReasoningDetails,
	}, nil
}
```

Update `Response` and `GetResponseFromChatMessages` signatures to return `AIModelResponse`, returning empty `Reasoning` if not present. Keep `Content` extraction unchanged.

**Step 4: Run test to verify it passes**

Run: `go test ./internal -run TestChatCompletionReasoningExtraction -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/ai_client.go internal/ai_client_test.go
git commit -m "feat: capture OpenRouter reasoning traces"
```

### Task 2: Render thinking trace in chat pane output

**Files:**
- Create: `internal/thinking.go`
- Create: `internal/thinking_test.go`
- Modify: `internal/process_message.go`

**Step 1: Write the failing test**

```go
func TestExtractThinkingText(t *testing.T) {
	resp := AIModelResponse{Reasoning: "raw reasoning"}
	if got := extractThinkingText(resp); got != "raw reasoning" {
		t.Fatalf("expected raw reasoning, got %q", got)
	}

	resp = AIModelResponse{ReasoningDetails: []ReasoningDetail{
		{Type: "reasoning.text", Text: "step 1"},
		{Type: "reasoning.text", Text: "step 2"},
	}}
	if got := extractThinkingText(resp); got != "step 1\nstep 2" {
		t.Fatalf("unexpected reasoning details output: %q", got)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal -run TestExtractThinkingText -v`
Expected: FAIL (missing helper).

**Step 3: Write minimal implementation**

In `internal/thinking.go`:

```go
package internal

import "strings"

func extractThinkingText(resp AIModelResponse) string {
	if strings.TrimSpace(resp.Reasoning) != "" {
		return resp.Reasoning
	}
	var parts []string
	for _, detail := range resp.ReasoningDetails {
		switch detail.Type {
		case "reasoning.text":
			if detail.Text != "" {
				parts = append(parts, detail.Text)
			}
		case "reasoning.summary":
			if detail.Summary != "" {
				parts = append(parts, detail.Summary)
			}
		case "reasoning.encrypted":
			if detail.Data != "" {
				parts = append(parts, detail.Data)
			}
		}
	}
	return strings.Join(parts, "\n")
}
```

Update `internal/process_message.go` to use the new response type and render the trace before the normal response (no prompt prefix, no cosmetics):

```go
aiResp, err := m.AiClient.GetResponseFromChatMessages(ctx, sending, m.GetModel())
// ... parse AI response as before using aiResp.Content
r, err := m.parseAIResponse(aiResp.Content)
// ... after guideline checks, before printing r.Message:
if thinking := extractThinkingText(aiResp); thinking != "" {
	fmt.Println("Thinking:")
	fmt.Println(thinking)
	fmt.Println()
}
if r.Message != "" {
	fmt.Println(system.Cosmetics(r.Message))
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal -run TestExtractThinkingText -v`
Expected: PASS.

**Step 5: Commit**

```bash
git add internal/thinking.go internal/thinking_test.go internal/process_message.go
git commit -m "feat: render reasoning traces in chat output"
```

### Task 3: Document reasoning traces behavior (optional but recommended)

**Files:**
- Modify: `README.md`

**Step 1: Update docs**
Add a short note in the Model Configuration section:
- OpenRouter reasoning traces (if returned) are shown in the chat pane.
- Reasoning tokens increase output token usage and some models return encrypted traces.

**Step 2: No tests required**

**Step 3: Commit**

```bash
git add README.md
git commit -m "docs: note OpenRouter reasoning traces in chat"
```

---

Plan complete and saved to `docs/plans/YYYY-MM-DD-thinking-traces.md`. Two execution options:

1. Subagent-Driven (this session) - I dispatch a fresh subagent per task, review between tasks, fast iteration
2. Parallel Session (separate) - Open new session with executing-plans, batch execution with checkpoints

Which approach?

---

## Beads Issues

### Issue 1: Capture OpenRouter reasoning fields

**Type:** feature

**Objective:** Extend OpenRouter chat-completions handling to request reasoning and to parse `message.reasoning` and `message.reasoning_details` into a dedicated response struct, without changing how the assistant message content is parsed or stored.

**Big picture:** This is the foundational plumbing that makes reasoning traces available to the UI layer so the chat pane can display them verbatim for OpenRouter-backed models.

**Scope/Notes:**
- Add reasoning config on OpenRouter requests (enable by default).
- Add new response struct to keep reasoning separate from message content.
- Preserve existing behavior for other providers.

**Acceptance:**
- OpenRouter responses expose reasoning in a structured way.
- Existing tests pass; new tests verify reasoning extraction.

**Files:**
- `internal/ai_client.go`
- `internal/ai_client_test.go`

### Issue 2: Render thinking trace in chat output

**Type:** feature

**Objective:** Render the verbatim reasoning trace in the chat pane before the assistant’s response, without a toggle and without touching the typing area or XML parsing logic.

**Big picture:** This delivers the actual user-visible “thinking” trace while keeping action tags safe and preserving current command/confirmation flow.

**Scope/Notes:**
- Extract raw reasoning text from either `reasoning` or `reasoning_details`.
- Print it before `system.Cosmetics(r.Message)` in the chat path.
- Do not append reasoning to message history or XML tag parsing.

**Acceptance:**
- When reasoning is present, it appears verbatim in chat output.
- XML parsing and action execution behavior remain unchanged.

**Files:**
- `internal/thinking.go`
- `internal/thinking_test.go`
- `internal/process_message.go`

### Issue 3: Document reasoning traces behavior

**Type:** task

**Objective:** Add a concise doc note describing that OpenRouter reasoning traces may appear in the chat pane and can affect token usage.

**Big picture:** Ensures users understand why extra content appears and what implications it has (token cost, encrypted traces).

**Scope/Notes:**
- Keep the note short and scoped to model configuration behavior.

**Acceptance:**
- README updated with a brief, accurate explanation.

**Files:**
- `README.md`
