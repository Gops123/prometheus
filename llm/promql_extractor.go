// Copyright The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package llm

import (
	"regexp"
	"strings"
)

var (
	// Regex to extract PromQL queries from markdown code blocks
	promqlCodeBlockRegex = regexp.MustCompile("(?s)```promql\\s*\\n(.+?)\\n```")

	// Regex to extract any code blocks
	codeBlockRegex = regexp.MustCompile("(?s)```[^`]*\\n(.+?)\\n```")
)

// extractPromQL attempts to extract a PromQL query and explanation from LLM response.
func extractPromQL(content string) (query string, explanation string) {
	// Try to extract from promql code block first
	matches := promqlCodeBlockRegex.FindStringSubmatch(content)
	if len(matches) > 1 {
		query = strings.TrimSpace(matches[1])
		// Get the text before and after the code block as explanation
		explanation = buildExplanation(content, matches[0])
		return query, explanation
	}

	// Try generic code blocks
	matches = codeBlockRegex.FindStringSubmatch(content)
	if len(matches) > 1 {
		potentialQuery := strings.TrimSpace(matches[1])
		// Check if it looks like PromQL
		if looksLikePromQL(potentialQuery) {
			query = potentialQuery
			explanation = buildExplanation(content, matches[0])
			return query, explanation
		}
	}

	// No query found, return full content as explanation
	return "", content
}

// buildExplanation extracts explanation text from content, excluding the code block.
func buildExplanation(content, codeBlock string) string {
	parts := strings.Split(content, codeBlock)

	var explanationParts []string
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			explanationParts = append(explanationParts, trimmed)
		}
	}

	return strings.Join(explanationParts, "\n\n")
}

// looksLikePromQL performs basic heuristic to check if text looks like PromQL.
func looksLikePromQL(text string) bool {
	// Check for common PromQL patterns
	promqlPatterns := []string{
		"rate(",
		"increase(",
		"sum(",
		"avg(",
		"count(",
		"histogram_quantile(",
		"by (",
		"without (",
		"[", // Time range selector
		"{", // Label selector
	}

	for _, pattern := range promqlPatterns {
		if strings.Contains(text, pattern) {
			return true
		}
	}

	return false
}

// ExtractQueryFromText tries to extract a PromQL query from arbitrary text.
// This is useful for parsing user input that might contain queries.
func ExtractQueryFromText(text string) string {
	// First try code blocks
	query, _ := extractPromQL(text)
	if query != "" {
		return query
	}

	// Look for lines that look like PromQL
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if looksLikePromQL(trimmed) && !strings.HasPrefix(trimmed, "//") && !strings.HasPrefix(trimmed, "#") {
			return trimmed
		}
	}

	return ""
}
