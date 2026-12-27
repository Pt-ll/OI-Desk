package ai

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type ErrorCode string

const (
	ProviderNotFound  ErrorCode = "AI_PROVIDER_NOT_FOUND"
	ProviderDisabled  ErrorCode = "AI_PROVIDER_DISABLED"
	ModelNotFound     ErrorCode = "AI_MODEL_NOT_FOUND"
	PermissionDenied  ErrorCode = "AI_PERMISSION_DENIED"
	CredentialMissing ErrorCode = "AI_CREDENTIAL_MISSING"
	RateLimited       ErrorCode = "AI_RATE_LIMITED"
	Timeout           ErrorCode = "AI_TIMEOUT"
	RequestCancelled  ErrorCode = "AI_REQUEST_CANCELLED"
	ProviderError     ErrorCode = "AI_PROVIDER_ERROR"
)

type GatewayError struct {
	Code      ErrorCode
	Message   string
	Retryable bool
}

func (e *GatewayError) Error() string { return string(e.Code) + ": " + e.Message }

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type Request struct {
	ProviderID, ModelID, CallerType, CallerID string
	Messages                                  []Message
	MaxTokens                                 int
	Timeout                                   time.Duration
}
type Response struct {
	Content                   string
	InputTokens, OutputTokens int
}
type StreamEvent struct {
	Index int
	Delta string
	Done  bool
	Error error
}

type Provider interface {
	ID() string
	Chat(context.Context, Request) (Response, error)
	ChatStream(context.Context, Request, func(StreamEvent) error) error
}
type Authorizer interface {
	Allow(context.Context, Request) error
}

type Gateway struct {
	mu         sync.RWMutex
	providers  map[string]Provider
	enabled    map[string]bool
	authorizer Authorizer
}

func NewGateway(authorizer Authorizer) *Gateway {
	return &Gateway{providers: map[string]Provider{}, enabled: map[string]bool{}, authorizer: authorizer}
}
func (g *Gateway) Register(provider Provider, enabled bool) error {
	if provider == nil || provider.ID() == "" {
		return errors.New("invalid AI provider")
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.providers[provider.ID()] = provider
	g.enabled[provider.ID()] = enabled
	return nil
}
func (g *Gateway) validate(ctx context.Context, req Request) (Provider, error) {
	g.mu.RLock()
	provider, ok := g.providers[req.ProviderID]
	enabled := g.enabled[req.ProviderID]
	g.mu.RUnlock()
	if !ok {
		return nil, &GatewayError{Code: ProviderNotFound, Message: "provider is not registered"}
	}
	if !enabled {
		return nil, &GatewayError{Code: ProviderDisabled, Message: "provider is disabled"}
	}
	if req.ModelID == "" {
		return nil, &GatewayError{Code: ModelNotFound, Message: "model is required"}
	}
	if req.CallerType == "" {
		return nil, &GatewayError{Code: PermissionDenied, Message: "caller is required"}
	}
	if g.authorizer != nil {
		if err := g.authorizer.Allow(ctx, req); err != nil {
			return nil, err
		}
	}
	return provider, nil
}
func (g *Gateway) Chat(ctx context.Context, req Request) (Response, error) {
	provider, err := g.validate(ctx, req)
	if err != nil {
		return Response{}, err
	}
	if req.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout)
		defer cancel()
	}
	response, err := provider.Chat(ctx, req)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return Response{}, &GatewayError{Code: Timeout, Message: "AI request timed out", Retryable: true}
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return Response{}, &GatewayError{Code: RequestCancelled, Message: "AI request cancelled"}
	}
	if err != nil {
		return Response{}, fmt.Errorf("%s: %w", ProviderError, err)
	}
	return response, nil
}
func (g *Gateway) ChatStream(ctx context.Context, req Request, handler func(StreamEvent) error) error {
	provider, err := g.validate(ctx, req)
	if err != nil {
		return err
	}
	if req.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout)
		defer cancel()
	}
	err = provider.ChatStream(ctx, req, handler)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return &GatewayError{Code: Timeout, Message: "AI stream timed out", Retryable: true}
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return &GatewayError{Code: RequestCancelled, Message: "AI stream cancelled"}
	}
	return err
}
