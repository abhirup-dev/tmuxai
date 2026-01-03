package internal

import "testing"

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
			name: "reasoning details with text type",
			resp: AIModelResponse{
				Content:   "Hello!",
				Reasoning: "",
				ReasoningDetails: []ReasoningDetail{
					{Type: "reasoning.text", Text: "step 1"},
					{Type: "reasoning.text", Text: "step 2"},
				},
			},
			expected: "step 1\nstep 2",
		},
		{
			name: "reasoning details with summary type",
			resp: AIModelResponse{
				Content: "Hello!",
				ReasoningDetails: []ReasoningDetail{
					{Type: "reasoning.summary", Summary: "This is a summary"},
				},
			},
			expected: "This is a summary",
		},
		{
			name: "reasoning details with encrypted type",
			resp: AIModelResponse{
				Content: "Hello!",
				ReasoningDetails: []ReasoningDetail{
					{Type: "reasoning.encrypted", Data: "encrypted_data_here"},
				},
			},
			expected: "encrypted_data_here",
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
			name: "empty reasoning details slice",
			resp: AIModelResponse{
				Content:          "Hello!",
				Reasoning:        "",
				ReasoningDetails: []ReasoningDetail{},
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
