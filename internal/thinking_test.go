package internal

import (
	"testing"
)

func TestExtractThinkingText(t *testing.T) {
	tests := []struct {
		name     string
		resp     AIModelResponse
		expected string
	}{
		{
			name: "plain reasoning field",
			resp: AIModelResponse{
				Content:   "Hello!",
				Reasoning: "I thought about it",
			},
			expected: "I thought about it",
		},
		{
			name: "reasoning details with domain only",
			resp: AIModelResponse{
				Content:   "Hello!",
				Reasoning: "",
				ReasoningDetails: &ReasoningDetail{
					Domain: "greeting",
				},
			},
			expected: "Domain: greeting",
		},
		{
			name: "reasoning details with summary only",
			resp: AIModelResponse{
				Content:   "Hello!",
				Reasoning: "",
				ReasoningDetails: &ReasoningDetail{
					HighLevelSummary: "Friendly greeting",
				},
			},
			expected: "Summary: Friendly greeting",
		},
		{
			name: "reasoning details with both fields",
			resp: AIModelResponse{
				Content:   "Hello!",
				Reasoning: "",
				ReasoningDetails: &ReasoningDetail{
					Domain:           "greeting",
					HighLevelSummary: "Friendly greeting",
				},
			},
			expected: "Domain: greeting\nSummary: Friendly greeting",
		},
		{
			name: "no reasoning or details",
			resp: AIModelResponse{
				Content:          "Hello!",
				Reasoning:        "",
				ReasoningDetails: nil,
			},
			expected: "",
		},
		{
			name: "empty reasoning details",
			resp: AIModelResponse{
				Content:          "Hello!",
				Reasoning:        "",
				ReasoningDetails: &ReasoningDetail{},
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractThinkingText(tt.resp)
			if result != tt.expected {
				t.Errorf("extractThinkingText() = %q, want %q", result, tt.expected)
			}
		})
	}
}
