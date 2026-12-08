package service

import (
	"context"
	"testing"

	"github.com/qq563778000-lgtm/zhi-ops/agent/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/model"
	"github.com/qq563778000-lgtm/zhi-ops/agent/app/provider"
)

func TestBuildModelChatRequestCustomEndpointsAndHeaders(t *testing.T) {
	ctx := context.Background()
	messages := []dto.ModelChatMessage{{Role: "user", Content: "ping"}}

	t.Run("custom openai-completions without v1 and without apiKey", func(t *testing.T) {
		account := &model.AgentAccount{
			Provider: "custom",
			APIType:  "openai-completions",
			BaseURL:  "http://127.0.0.1:8080",
			APIKey:   "",
		}
		req, err := buildModelChatRequest(ctx, account, dto.AgentAccountModel{ID: "qwen2.5:7b"}, messages)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if req.URL.String() != "http://127.0.0.1:8080/v1/chat/completions" {
			t.Fatalf("URL = %q, want /v1/chat/completions", req.URL.String())
		}
		if req.Header.Get("Authorization") != "" {
			t.Fatalf("expected no Authorization header, got %q", req.Header.Get("Authorization"))
		}
	})

	t.Run("custom anthropic-messages with /v1 baseURL avoids double v1", func(t *testing.T) {
		account := &model.AgentAccount{
			Provider: "custom",
			APIType:  "anthropic-messages",
			AuthMode: provider.AuthModeXAPIKey,
			BaseURL:  "https://relay.example.com/v1",
			APIKey:   "sk-ant",
		}
		req, err := buildModelChatRequest(ctx, account, dto.AgentAccountModel{ID: "claude-sonnet-4-5"}, messages)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if req.URL.String() != "https://relay.example.com/v1/messages" {
			t.Fatalf("URL = %q, want https://relay.example.com/v1/messages", req.URL.String())
		}
		if req.Header.Get("x-api-key") != "sk-ant" {
			t.Fatalf("expected x-api-key header, got %q", req.Header.Get("x-api-key"))
		}
	})

	t.Run("custom anthropic-messages empty apiKey omits x-api-key", func(t *testing.T) {
		account := &model.AgentAccount{
			Provider: "custom",
			APIType:  "anthropic-messages",
			AuthMode: provider.AuthModeXAPIKey,
			BaseURL:  "http://127.0.0.1:8080",
			APIKey:   "",
		}
		req, err := buildModelChatRequest(ctx, account, dto.AgentAccountModel{ID: "local-claude"}, messages)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if _, exists := req.Header["X-Api-Key"]; exists {
			t.Fatalf("expected no X-Api-Key header when apiKey is empty")
		}
	})
}

func TestResolveHermesProviderAndEnvCustomAnthropic(t *testing.T) {
	if got := resolveHermesProvider("custom", "anthropic-messages"); got != "anthropic" {
		t.Fatalf("resolveHermesProvider(custom, anthropic-messages) = %q, want anthropic", got)
	}
	if got := resolveHermesProvider("vllm", "anthropic-messages"); got != "anthropic" {
		t.Fatalf("resolveHermesProvider(vllm, anthropic-messages) = %q, want anthropic", got)
	}
	if got := resolveHermesProvider("custom", "openai-completions"); got != "custom" {
		t.Fatalf("resolveHermesProvider(custom, openai-completions) = %q, want custom", got)
	}

	entries := resolveHermesEnvEntries(&model.AgentAccount{
		Provider: "custom",
		APIType:  "anthropic-messages",
		BaseURL:  "https://anthropic-proxy.example.com",
		APIKey:   "sk-proxy",
	})
	envMap := make(map[string]string, len(entries))
	for _, entry := range entries {
		envMap[entry.Key] = entry.Value
	}
	if envMap["ANTHROPIC_API_KEY"] != "sk-proxy" || envMap["ANTHROPIC_BASE_URL"] != "https://anthropic-proxy.example.com" {
		t.Fatalf("unexpected Hermes env entries for custom anthropic-messages: %v", envMap)
	}
}
