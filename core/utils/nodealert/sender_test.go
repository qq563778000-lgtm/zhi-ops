package nodealert

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendFeiShuWithSign(t *testing.T) {
	var gotBody map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok"}`))
	}))
	defer srv.Close()

	err := Send(context.Background(), srv.Client(), ChannelConfig{
		Type:     ChannelFeiShu,
		Endpoint: srv.URL,
		Secret:   "my-feishu-secret",
	}, Message{
		Title:    "Node Offline",
		Content:  "node-1 unreachable",
		Severity: "critical",
		NodeName: "node-1",
		Status:   "firing",
	})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if gotBody["msg_type"] != "interactive" {
		t.Fatalf("unexpected msg_type: %v", gotBody["msg_type"])
	}
	if gotBody["sign"] == "" || gotBody["timestamp"] == "" {
		t.Fatalf("expected feishu signature fields, got %+v", gotBody)
	}
}

func TestSendDingTalkSignAndErrorHandling(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"errcode":310000,"errmsg":"sign not match"}`))
	}))
	defer srv.Close()

	err := Send(context.Background(), srv.Client(), ChannelConfig{
		Type:     ChannelDingTalk,
		Endpoint: srv.URL + "?access_token=abc",
		Secret:   "SECtest",
	}, Message{
		Title:    "CPU High",
		Content:  "cpu 95%",
		Severity: "warning",
		NodeName: "node-2",
		Status:   "firing",
	})
	if err == nil || !strings.Contains(err.Error(), "310000") {
		t.Fatalf("expected dingtalk errcode failure, got %v", err)
	}
	if !strings.Contains(gotQuery, "timestamp=") || !strings.Contains(gotQuery, "sign=") {
		t.Fatalf("expected signed query params, got %q", gotQuery)
	}
}

func TestSendWeComAndWebhookHeaders(t *testing.T) {
	var gotAuth string
	var gotToken string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotToken = r.Header.Get("X-ZhiOps-Webhook-Token")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer srv.Close()

	if err := Send(context.Background(), srv.Client(), ChannelConfig{
		Type:     ChannelWeCom,
		Endpoint: srv.URL,
	}, Message{Title: "Recovered", NodeName: "node-1", Status: "resolved"}); err != nil {
		t.Fatalf("wecom send failed: %v", err)
	}

	if err := Send(context.Background(), srv.Client(), ChannelConfig{
		Type:     ChannelWebhook,
		Endpoint: srv.URL,
		Secret:   "tok-123",
	}, Message{Title: "Custom", NodeName: "node-1", Status: "firing"}); err != nil {
		t.Fatalf("webhook send failed: %v", err)
	}
	if gotAuth != "Bearer tok-123" || gotToken != "tok-123" {
		t.Fatalf("unexpected webhook auth headers: auth=%q token=%q", gotAuth, gotToken)
	}
}

func TestValidateEndpointRejectsInvalidScheme(t *testing.T) {
	if err := ValidateEndpoint("ftp://example.com/hook"); err == nil {
		t.Fatalf("expected invalid scheme error")
	}
	if err := ValidateEndpoint("https://hooks.example.com/alert"); err != nil {
		t.Fatalf("expected valid https url, got %v", err)
	}
}
