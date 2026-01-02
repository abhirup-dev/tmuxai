package internal

import (
	"fmt"
	"strings"
)

func extractThinkingText(resp AIModelResponse) string {
	if resp.Reasoning != "" {
		return resp.Reasoning
	}

	if resp.ReasoningDetails != nil {
		var parts []string
		if resp.ReasoningDetails.Domain != "" {
			parts = append(parts, fmt.Sprintf("Domain: %s", resp.ReasoningDetails.Domain))
		}
		if resp.ReasoningDetails.HighLevelSummary != "" {
			parts = append(parts, fmt.Sprintf("Summary: %s", resp.ReasoningDetails.HighLevelSummary))
		}
		if len(parts) > 0 {
			return strings.Join(parts, "\n")
		}
	}

	return ""
}
