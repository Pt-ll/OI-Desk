package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fixtureProvider struct{}

func (fixtureProvider) ID() string { return "fixture" }
func (fixtureProvider) Chat(_ context.Context, req Request) (Response, error) {
	return Response{Content: req.Messages[0].Content}, nil
}
func (fixtureProvider) ChatStream(ctx context.Context, req Request, handler func(StreamEvent) error) error {
	for i, chunk := range strings.Split(req.Messages[0].Content, " ") {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := handler(StreamEvent{Index: i, Delta: chunk}); err != nil {
			return err
		}
	}
	return handler(StreamEvent{Done: true})
}

type fixtureAuth struct{ allowed bool }

func (a fixtureAuth) Allow(context.Context, Request) error {
	if !a.allowed {
		return &GatewayError{Code: PermissionDenied, Message: "denied"}
	}
	return nil
}

func TestGatewayChatAndStream(t *testing.T) {
	gateway := NewGateway(fixtureAuth{allowed: true})
	if err := gateway.Register(fixtureProvider{}, true); err != nil {
		t.Fatal(err)
	}
	response, err := gateway.Chat(context.Background(), Request{ProviderID: "fixture", ModelID: "model", CallerType: "core", Messages: []Message{{Role: "user", Content: "hello"}}})
	if err != nil || response.Content != "hello" {
		t.Fatalf("response=%+v err=%v", response, err)
	}
	var chunks []string
	if err := gateway.ChatStream(context.Background(), Request{ProviderID: "fixture", ModelID: "model", CallerType: "plugin", Messages: []Message{{Role: "user", Content: "hello world"}}}, func(event StreamEvent) error { chunks = append(chunks, event.Delta); return nil }); err != nil {
		t.Fatal(err)
	}
	if strings.Join(chunks, "") != "helloworld" {
		t.Fatalf("chunks=%v", chunks)
	}
}
func TestGatewayRejectsPermissionAndProviderState(t *testing.T) {
	gateway := NewGateway(fixtureAuth{allowed: false})
	_ = gateway.Register(fixtureProvider{}, true)
	if _, err := gateway.Chat(context.Background(), Request{ProviderID: "fixture", ModelID: "model", CallerType: "plugin"}); err == nil {
		t.Fatal("permission accepted")
	} else if ge, ok := err.(*GatewayError); !ok || ge.Code != PermissionDenied {
		t.Fatalf("error=%v", err)
	}
	if _, err := gateway.Chat(context.Background(), Request{ProviderID: "missing", ModelID: "model", CallerType: "core"}); err == nil {
		t.Fatal("missing provider accepted")
	}
}
func TestGatewayTimeout(t *testing.T) {
	gateway := NewGateway(nil)
	_ = gateway.Register(slowProvider{}, true)
	_, err := gateway.Chat(context.Background(), Request{ProviderID: "slow", ModelID: "model", CallerType: "core", Timeout: time.Millisecond})
	var ge *GatewayError
	if !errors.As(err, &ge) || ge.Code != Timeout {
		t.Fatalf("timeout error=%v", err)
	}
}

type slowProvider struct{}

func (slowProvider) ID() string { return "slow" }
func (slowProvider) Chat(ctx context.Context, _ Request) (Response, error) {
	<-ctx.Done()
	return Response{}, ctx.Err()
}
func (slowProvider) ChatStream(context.Context, Request, func(StreamEvent) error) error { return nil }
