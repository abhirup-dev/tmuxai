//go:build integration
// +build integration

package internal

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/alvinunreal/tmuxai/config"
)

// TestIntegrationThinkingModel tests against a real AI model using the user's config.
// Run with: go test ./internal -tags=integration -run TestIntegrationThinkingModel -v
func TestIntegrationThinkingModel(t *testing.T) {
	// Skip if running in CI or if config doesn't exist
	if os.Getenv("CI") != "" {
		t.Skip("Skipping integration test in CI environment")
	}

	// Load the real config
	cfg, err := config.Load()
	if err != nil {
		t.Skipf("Skipping: could not load config: %v", err)
	}

	// Check if we have any usable configuration
	hasOpenRouter := cfg.OpenRouter.APIKey != "" || len(cfg.Models) > 0
	hasOpenAI := cfg.OpenAI.APIKey != ""
	hasAzure := cfg.AzureOpenAI.APIKey != ""

	if !hasOpenRouter && !hasOpenAI && !hasAzure {
		t.Skip("Skipping: no AI provider configured")
	}

	// Create the manager to get the model
	manager := &Manager{
		Config:           cfg,
		SessionOverrides: make(map[string]interface{}),
		LoadedKBs:        make(map[string]string),
	}

	model := manager.GetModel()
	if model == "" {
		t.Skip("Skipping: no model configured")
	}

	t.Logf("Using model: %s", model)

	// Create AI client
	client := NewAiClient(cfg)
	client.SetConfigManager(manager)

	// Send a simple message
	messages := []Message{
		{Role: "user", Content: "What is 2+2? Reply with just the number."},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp, err := client.ChatCompletion(ctx, messages, model)
	if err != nil {
		t.Fatalf("ChatCompletion failed: %v", err)
	}

	// Verify we got a response
	if resp.Content == "" {
		t.Error("Expected non-empty content in response")
	}

	t.Logf("Response content: %s", resp.Content)
	t.Logf("Response reasoning: %s", resp.Reasoning)
	t.Logf("Response reasoning details count: %d", len(resp.ReasoningDetails))

	// If reasoning is present, verify thinking extraction works
	if resp.Reasoning != "" || len(resp.ReasoningDetails) > 0 {
		thinking := extractThinkingText(resp)
		t.Logf("Extracted thinking text: %s", thinking)
		if thinking == "" {
			t.Error("Expected extractThinkingText to return non-empty string when reasoning is present")
		}
	}
}

// TestIntegrationGetResponseFromChatMessages tests the full chat message flow.
// Run with: go test ./internal -tags=integration -run TestIntegrationGetResponseFromChatMessages -v
func TestIntegrationGetResponseFromChatMessages(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Skipping integration test in CI environment")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Skipf("Skipping: could not load config: %v", err)
	}

	manager := &Manager{
		Config:           cfg,
		SessionOverrides: make(map[string]interface{}),
		LoadedKBs:        make(map[string]string),
	}

	model := manager.GetModel()
	if model == "" {
		t.Skip("Skipping: no model configured")
	}

	client := NewAiClient(cfg)
	client.SetConfigManager(manager)

	// Create chat messages in the format used by the application
	chatMessages := []ChatMessage{
		{Content: "You are a helpful assistant.", FromUser: false, Timestamp: time.Now()},
		{Content: "Say 'hello' and nothing else.", FromUser: true, Timestamp: time.Now()},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp, err := client.GetResponseFromChatMessages(ctx, chatMessages, model)
	if err != nil {
		t.Fatalf("GetResponseFromChatMessages failed: %v", err)
	}

	if resp.Content == "" {
		t.Error("Expected non-empty content in response")
	}

	t.Logf("Response: %s", resp.Content)
}

// TestIntegrationGemini3ProThinking tests the Gemini 3 Pro model which supports thinking/reasoning.
// This model should return reasoning traces in its response.
// Run with: go test ./internal -tags=integration -run TestIntegrationGemini3ProThinking -v
func TestIntegrationGemini3ProThinking(t *testing.T) {
	if os.Getenv("CI") != "" {
		t.Skip("Skipping integration test in CI environment")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Skipf("Skipping: could not load config: %v", err)
	}

	// Look for gemini-3-pro model in config
	modelName := "gemini-3-pro-preview"
	var modelConfig config.ModelConfig
	var found bool

	// Check various possible names for gemini 3 pro
	possibleNames := []string{"gemini-3-pro-preview", "gemini-3-pro", "gemini3-pro"}
	for _, name := range possibleNames {
		if mc, exists := cfg.Models[name]; exists {
			modelConfig = mc
			modelName = name
			found = true
			break
		}
	}

	if !found {
		t.Skip("Skipping: gemini-3-pro model not configured in ~/.config/tmuxai/config.yaml")
	}

	t.Logf("Found model config: %s -> provider=%s, model=%s", modelName, modelConfig.Provider, modelConfig.Model)

	// Create manager with explicit model override
	manager := &Manager{
		Config:           cfg,
		SessionOverrides: make(map[string]interface{}),
		LoadedKBs:        make(map[string]string),
	}

	// Override the default model to use gemini-3-pro
	manager.SessionOverrides["default_model"] = modelName

	client := NewAiClient(cfg)
	client.SetConfigManager(manager)

	// Get the actual model string to send
	actualModel := modelConfig.Model
	if actualModel == "" {
		actualModel = modelName
	}

	t.Logf("Sending request to model: %s", actualModel)

	messages := []Message{
		{Role: "user", Content: "What is 15 * 17? Think through it step by step, then give the final answer."},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	resp, err := client.ChatCompletion(ctx, messages, actualModel)
	if err != nil {
		t.Fatalf("ChatCompletion failed: %v", err)
	}

	// Verify we got a response
	if resp.Content == "" {
		t.Error("Expected non-empty content in response")
	}

	t.Logf("Response content: %s", resp.Content)
	t.Logf("Response reasoning (raw): %q", resp.Reasoning)
	t.Logf("Response reasoning details count: %d", len(resp.ReasoningDetails))

	// Log each reasoning detail
	for i, detail := range resp.ReasoningDetails {
		t.Logf("ReasoningDetail[%d]: Type=%q, Text=%q, Summary=%q, Data=%q",
			i, detail.Type, detail.Text, detail.Summary, detail.Data)
	}

	// Test the extractThinkingText function
	thinking := extractThinkingText(resp)
	t.Logf("Extracted thinking text: %q", thinking)

	// For a thinking model, we expect either Reasoning or ReasoningDetails to be populated
	if resp.Reasoning == "" && len(resp.ReasoningDetails) == 0 {
		t.Log("WARNING: No reasoning traces returned. This could mean:")
		t.Log("  1. The model doesn't support reasoning traces")
		t.Log("  2. The API/proxy doesn't pass through reasoning fields")
		t.Log("  3. The reasoning feature needs to be enabled differently")
	}
}
