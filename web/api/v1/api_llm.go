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

package v1

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/prometheus/prometheus/llm"
)

// LLMManager provides access to LLM functionality.
type LLMManager interface {
	Chat(ctx context.Context, conversationID string, message string) (*llm.ChatResponse, error)
	GetConversation(conversationID string) (*llm.Conversation, bool)
	ClearConversation(conversationID string)
}

// chatRequest represents the request body for the chat endpoint.
type chatRequest struct {
	ConversationID string `json:"conversation_id,omitempty"`
	Message        string `json:"message"`
}

// chatResponse represents the response for the chat endpoint.
type chatResponse struct {
	ConversationID string            `json:"conversation_id"`
	Response       *llm.ChatResponse `json:"response"`
	History        []llm.Message     `json:"history,omitempty"`
}

// chat handles chat requests to the LLM.
func (api *API) chat(r *http.Request) apiFuncResult {
	llmManager := api.getLLMManager()
	if llmManager == nil {
		return apiFuncResult{nil, &apiError{errorUnavailable, fmt.Errorf("LLM support is not enabled")}, nil, nil}
	}

	// Parse request body
	var req chatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return invalidParamError(err, "request body")
	}

	if req.Message == "" {
		return invalidParamError(fmt.Errorf("message is required"), "message")
	}

	// Generate conversation ID if not provided
	conversationID := req.ConversationID
	if conversationID == "" {
		conversationID = generateConversationID()
	}

	// Send chat request
	resp, err := llmManager.Chat(r.Context(), conversationID, req.Message)
	if err != nil {
		return apiFuncResult{nil, &apiError{errorExec, err}, nil, nil}
	}

	// Get conversation history
	var history []llm.Message
	if conv, ok := llmManager.GetConversation(conversationID); ok {
		history = conv.Messages
	}

	return apiFuncResult{
		data: &chatResponse{
			ConversationID: conversationID,
			Response:       resp,
			History:        history,
		},
	}
}

// chatHistory retrieves the conversation history.
func (api *API) chatHistory(r *http.Request) apiFuncResult {
	llmManager := api.getLLMManager()
	if llmManager == nil {
		return apiFuncResult{nil, &apiError{errorUnavailable, fmt.Errorf("LLM support is not enabled")}, nil, nil}
	}

	conversationID := r.URL.Query().Get("conversation_id")
	if conversationID == "" {
		return invalidParamError(fmt.Errorf("conversation_id is required"), "conversation_id")
	}

	conv, ok := llmManager.GetConversation(conversationID)
	if !ok {
		return apiFuncResult{nil, &apiError{errorNotFound, fmt.Errorf("conversation not found")}, nil, nil}
	}

	return apiFuncResult{data: conv}
}

// chatClear clears a conversation history.
func (api *API) chatClear(r *http.Request) apiFuncResult {
	llmManager := api.getLLMManager()
	if llmManager == nil {
		return apiFuncResult{nil, &apiError{errorUnavailable, fmt.Errorf("LLM support is not enabled")}, nil, nil}
	}

	conversationID := r.URL.Query().Get("conversation_id")
	if conversationID == "" {
		return invalidParamError(fmt.Errorf("conversation_id is required"), "conversation_id")
	}

	llmManager.ClearConversation(conversationID)

	return apiFuncResult{data: map[string]string{"status": "cleared"}}
}

// validatePromQL validates a PromQL query.
func (api *API) validatePromQL(r *http.Request) apiFuncResult {
	query := r.FormValue("query")
	if query == "" {
		return invalidParamError(fmt.Errorf("query is required"), "query")
	}

	_, err := api.QueryEngine.NewInstantQuery(r.Context(), api.Queryable, nil, query, api.now())
	if err != nil {
		return apiFuncResult{
			data: map[string]interface{}{
				"valid": false,
				"error": err.Error(),
			},
		}
	}

	return apiFuncResult{
		data: map[string]interface{}{
			"valid": true,
		},
	}
}

// generateConversationID generates a unique conversation ID.
func generateConversationID() string {
	return fmt.Sprintf("conv_%d", time.Now().UnixNano())
}
