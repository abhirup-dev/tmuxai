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
