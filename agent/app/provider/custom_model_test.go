package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBuildOpenClawProviderPatchCustomAndVLLM(t *testing.T) {
	cases := []struct {
		name           string
		provider       string
		apiType        string
		authMode       string
		apiKey         string
		model          string
		wantPrimary    string
		wantModelID    string
		wantKey        string
		wantAuthHeader bool
	}{
		{
			name:           "custom slash model id",
			provider:       "custom",
			apiType:        "openai-completions",
			apiKey:         "sk-test",
			model:          "Qwen/Qwen2.5-72B-Instruct",
			wantPrimary:    "custom/Qwen/Qwen2.5-72B-Instruct",
			wantModelID:    "Qwen/Qwen2.5-72B-Instruct",
			wantKey:        "sk-test",
			wantAuthHeader: false,
		},
		{
			name:           "custom legacy prefix normalized without double prefix",
			provider:       "custom",
			apiType:        "openai-completions",
			apiKey:         "",
			model:          "custom/my-local-model",
			wantPrimary:    "custom/my-local-model",
			wantModelID:    "my-local-model",
			wantKey:        "custom",
			wantAuthHeader: false,
		},
		{
			name:           "custom anthropic x-api-key",
			provider:       "custom",
			apiType:        "anthropic-messages",
			authMode:       "x-api-key",
			apiKey:         "ak-test",
			model:          "claude-sonnet-4-5",
			wantPrimary:    "custom/claude-sonnet-4-5",
			wantModelID:    "claude-sonnet-4-5",
			wantKey:        "ak-test",
			wantAuthHeader: false,
		},
		{
			name:           "custom anthropic bearer enables authHeader",
			provider:       "custom",
			apiType:        "anthropic-messages",
			authMode:       "bearer",
			apiKey:         "bk-test",
			model:          "claude-sonnet-4-5",
			wantPrimary:    "custom/claude-sonnet-4-5",
			wantModelID:    "claude-sonnet-4-5",
			wantKey:        "bk-test",
			wantAuthHeader: true,
		},
		{
			name:           "vllm empty key uses placeholder",
			provider:       "vllm",
			apiType:        "openai-completions",
			apiKey:         "",
			model:          "meta-llama/Llama-3.3-70B",
			wantPrimary:    "vllm/meta-llama/Llama-3.3-70B",
			wantModelID:    "meta-llama/Llama-3.3-70B",
			wantKey:        "vllm",
			wantAuthHeader: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			patch, err := BuildOpenClawProviderPatch(tc.provider, tc.model, tc.apiType, tc.authMode, "http://127.0.0.1:8000/v1", tc.apiKey)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if patch.PrimaryModel != tc.wantPrimary {
				t.Fatalf("PrimaryModel = %q, want %q", patch.PrimaryModel, tc.wantPrimary)
			}
			if patch.ModelID != tc.wantModelID {
				t.Fatalf("ModelID = %q, want %q", patch.ModelID, tc.wantModelID)
			}
			if patch.APIKey != tc.wantKey {
				t.Fatalf("APIKey = %q, want %q", patch.APIKey, tc.wantKey)
			}
			if patch.AuthHeader != tc.wantAuthHeader {
				t.Fatalf("AuthHeader = %v, want %v", patch.AuthHeader, tc.wantAuthHeader)
			}
		})
	}
}

func TestBuildTextStreamRequestURL(t *testing.T) {
	cases := []struct {
		apiType string
		baseURL string
		model   string
		want    string
	}{
		{"openai-completions", "http://127.0.0.1:8000", "qwen", "http://127.0.0.1:8000/v1/chat/completions"},
		{"openai-completions", "https://proxy.example.com/v1/", "qwen", "https://proxy.example.com/v1/chat/completions"},
		{"openai-completions", "https://proxy.example.com/v4", "glm", "https://proxy.example.com/v4/chat/completions"},
		{"openai-responses", "https://proxy.example.com/v1", "gpt-5", "https://proxy.example.com/v1/responses"},
		{"anthropic-messages", "https://proxy.example.com", "claude-sonnet-4-5", "https://proxy.example.com/v1/messages"},
		{"anthropic-messages", "https://proxy.example.com/v1", "claude-sonnet-4-5", "https://proxy.example.com/v1/messages"},
		{"gemini-generate-content", "https://generativelanguage.googleapis.com", "gemini-2.5-flash", "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:streamGenerateContent?alt=sse"},
		{"gemini-generate-content", "https://proxy.example.com/v1beta", "gemini-2.5-pro", "https://proxy.example.com/v1beta/models/gemini-2.5-pro:streamGenerateContent?alt=sse"},
	}
	for _, tc := range cases {
		got := BuildTextStreamRequestURL(tc.apiType, tc.baseURL, tc.model)
		if got != tc.want {
			t.Errorf("BuildTextStreamRequestURL(%q, %q, %q) = %q, want %q", tc.apiType, tc.baseURL, tc.model, got, tc.want)
		}
	}
}

func TestVerifyAccountCustomEmptyKeyAndMaxCompletionTokensRetry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if auth := r.Header.Get("Authorization"); auth != "" {
			t.Errorf("expected empty Authorization header for unauthenticated custom endpoint, got %q", auth)
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		var body map[string]interface{}
		if err := json.Unmarshal(raw, &body); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		if attempts == 1 {
			if _, ok := body["max_tokens"]; !ok {
				t.Fatalf("expected initial request to use max_tokens, got %v", body)
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"message":"Unsupported parameter: 'max_tokens' is not supported with this model. Use 'max_completion_tokens' instead."}}`))
			return
		}
		if _, hasOld := body["max_tokens"]; hasOld {
			t.Fatalf("retried request should omit max_tokens: %v", body)
		}
		if _, hasNew := body["max_completion_tokens"]; !hasNew {
			t.Fatalf("retried request should include max_completion_tokens: %v", body)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"ok"}`))
	}))
	defer server.Close()

	if err := VerifyAccount("custom", "openai-completions", "", server.URL+"/v1", "", "o3-mini"); err != nil {
		t.Fatalf("VerifyAccount failed: %v", err)
	}
	if attempts != 2 {
		t.Fatalf("expected 2 attempts (initial + retry), got %d", attempts)
	}
}

func TestDiscoverProtocolModelsCustomAnthropicAuthFallbackAndURL(t *testing.T) {
	var paths []string
	var authHeaders []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		auth := r.Header.Get("Authorization")
		xKey := r.Header.Get("x-api-key")
		authHeaders = append(authHeaders, auth+"|"+xKey)
		if auth != "Bearer sk-relay" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"missing bearer token"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":[{"id":"claude-sonnet-4-5"},{"id":"gpt-4o"}]}`))
	}))
	defer server.Close()

	cfg, ok := FindAPIConfig("custom", "anthropic-messages")
	if !ok {
		t.Fatal("missing custom anthropic-messages config")
	}
	models, err := DiscoverProtocolModels("custom", cfg, server.URL+"/v1", "sk-relay", AuthModeXAPIKey)
	if err != nil {
		t.Fatalf("DiscoverProtocolModels failed: %v", err)
	}
	if len(models) != 2 || models[0] != "claude-sonnet-4-5" {
		t.Fatalf("unexpected discovered models: %v", models)
	}
	if len(paths) != 2 || paths[0] != "/v1/models" || strings.Contains(paths[0], "/v1/v1/") {
		t.Fatalf("unexpected discovery paths: %v", paths)
	}
	if len(authHeaders) != 2 || authHeaders[0] != "|sk-relay" || authHeaders[1] != "Bearer sk-relay|" {
		t.Fatalf("expected x-api-key then Bearer retry, got %v", authHeaders)
	}
}
