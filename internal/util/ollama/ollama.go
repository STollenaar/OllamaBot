// Package ollama is a small client for an OpenAI-compatible API, such as a LiteLLM proxy.
package ollama

import (
	"bytes"
	"context"
	b64 "encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/stollenaar/ollamabot/internal/util"
)

var httpClient = &http.Client{Timeout: 5 * time.Minute}

// Chat sends the conversation to the chat completions endpoint and returns the assistant's reply.
// If model is empty, OLLAMA_MODEL is used.
func Chat(ctx context.Context, model string, messages []Message) (Message, error) {
	if model == "" {
		model = util.ConfigFile.OLLAMA_MODEL
	}
	body, err := json.Marshal(ChatRequest{Model: model, Messages: messages})
	if err != nil {
		return Message{}, err
	}

	data, err := do(ctx, http.MethodPost, "/chat/completions", body)
	if err != nil {
		return Message{}, err
	}

	var r ChatResponse
	if err := json.Unmarshal(data, &r); err != nil {
		return Message{}, fmt.Errorf("decoding chat response: %w", err)
	}
	if len(r.Choices) == 0 {
		return Message{}, errors.New("chat response contained no choices")
	}
	return r.Choices[0].Message, nil
}

// ListModels returns the models the proxy exposes.
func ListModels(ctx context.Context) ([]Model, error) {
	data, err := do(ctx, http.MethodGet, "/models", nil)
	if err != nil {
		return nil, err
	}
	var r ModelsResponse
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("decoding models response: %w", err)
	}
	return r.Data, nil
}

// baseURL turns OLLAMA_URL into the API base. It accepts either the base
// ("llm.example.com" or "https://llm.example.com/v1") or the full chat
// completions URL ("llm.example.com/chat/completions"). Defaults to https.
func baseURL() string {
	u := strings.TrimRight(strings.TrimSpace(util.ConfigFile.OLLAMA_URL), "/")
	if !strings.Contains(u, "://") {
		u = "https://" + u
	}
	return strings.TrimSuffix(u, "/chat/completions")
}

func do(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, baseURL()+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	switch util.ConfigFile.OLLAMA_AUTH_TYPE {
	case "basic":
		username, err := util.GetOllamaUsername()
		if err != nil {
			return nil, err
		}
		password, err := util.GetOllamaPassword()
		if err != nil {
			return nil, err
		}
		token := b64.StdEncoding.EncodeToString(fmt.Appendf(nil, "%s:%s", username, password))
		req.Header.Set("Authorization", "Basic "+token)
	case "api_key":
		token, err := util.GetOllamaAPIKey()
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s %s: %s: %s", method, path, resp.Status, data)
	}
	return data, nil
}

// MaxHistory caps how many past messages are kept per conversation.
const MaxHistory = 40

// TrimHistory keeps only the most recent MaxHistory messages.
func TrimHistory(messages []Message) []Message {
	if len(messages) > MaxHistory {
		return messages[len(messages)-MaxHistory:]
	}
	return messages
}
