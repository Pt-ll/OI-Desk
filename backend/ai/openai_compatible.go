package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type OpenAICompatible struct {
	id, baseURL, credentialService, credentialAccount string
	credentials                                       CredentialStore
	client                                            *http.Client
}

func NewOpenAICompatible(id, baseURL, service, account string, credentials CredentialStore, client *http.Client) (*OpenAICompatible, error) {
	if id == "" || baseURL == "" || credentials == nil {
		return nil, errors.New("provider configuration is incomplete")
	}
	if client == nil {
		client = &http.Client{}
	}
	return &OpenAICompatible{id: id, baseURL: strings.TrimRight(baseURL, "/"), credentialService: service, credentialAccount: account, credentials: credentials, client: client}, nil
}
func (p *OpenAICompatible) ID() string { return p.id }
func (p *OpenAICompatible) TestConnection(ctx context.Context, modelID string) error {
	_, err := p.Chat(ctx, Request{ProviderID: p.id, ModelID: modelID, CallerType: "core", Messages: []Message{{Role: "user", Content: "ping"}}, MaxTokens: 1})
	return err
}
func (p *OpenAICompatible) request(ctx context.Context, req Request, stream bool) (*http.Response, error) {
	key, err := p.credentials.Get(p.credentialService, p.credentialAccount)
	if err != nil {
		return nil, &GatewayError{Code: CredentialMissing, Message: "provider credential unavailable"}
	}
	body := struct {
		Model     string    `json:"model"`
		Messages  []Message `json:"messages"`
		MaxTokens int       `json:"max_tokens,omitempty"`
		Stream    bool      `json:"stream"`
	}{req.ModelID, req.Messages, req.MaxTokens, stream}
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+key)
	if stream {
		httpReq.Header.Set("Accept", "stream")
	}
	response, err := p.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	if response.StatusCode == http.StatusTooManyRequests {
		response.Body.Close()
		return nil, &GatewayError{Code: RateLimited, Message: "provider rate limited", Retryable: true}
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		response.Body.Close()
		return nil, &GatewayError{Code: ProviderError, Message: fmt.Sprintf("provider returned HTTP %d", response.StatusCode)}
	}
	return response, nil
}
func (p *OpenAICompatible) Chat(ctx context.Context, req Request) (Response, error) {
	response, err := p.request(ctx, req, false)
	if err != nil {
		return Response{}, err
	}
	defer response.Body.Close()
	var payload struct {
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return Response{}, err
	}
	if len(payload.Choices) == 0 {
		return Response{}, errors.New("provider returned no choices")
	}
	return Response{Content: payload.Choices[0].Message.Content, InputTokens: payload.Usage.PromptTokens, OutputTokens: payload.Usage.CompletionTokens}, nil
}
func (p *OpenAICompatible) ChatStream(ctx context.Context, req Request, handler func(StreamEvent) error) error {
	response, err := p.request(ctx, req, true)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	scanner := bufio.NewScanner(response.Body)
	index := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return handler(StreamEvent{Index: index, Done: true})
		}
		var payload struct {
			Choices []struct {
				Delta Message `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &payload); err != nil {
			return err
		}
		if len(payload.Choices) > 0 && payload.Choices[0].Delta.Content != "" {
			if err := handler(StreamEvent{Index: index, Delta: payload.Choices[0].Delta.Content}); err != nil {
				return err
			}
			index++
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

func NewMemoryCredentialStore() *MemoryCredentialStore {
	return &MemoryCredentialStore{values: map[string]string{}}
}

type MemoryCredentialStore struct{ values map[string]string }

func (m *MemoryCredentialStore) Set(service, account, secret string) error {
	m.values[service+"/"+account] = secret
	return nil
}
func (m *MemoryCredentialStore) Get(service, account string) (string, error) {
	value, ok := m.values[service+"/"+account]
	if !ok {
		return "", errors.New("credential not found")
	}
	return value, nil
}
func (m *MemoryCredentialStore) Delete(service, account string) error {
	delete(m.values, service+"/"+account)
	return nil
}
