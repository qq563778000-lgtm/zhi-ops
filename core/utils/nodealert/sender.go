package nodealert

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	ChannelFeiShu   = "feishu"
	ChannelWeCom    = "wecom"
	ChannelDingTalk = "dingtalk"
	ChannelWebhook  = "webhook"
)

type ChannelConfig struct {
	Type     string
	Name     string
	Endpoint string
	Secret   string
}

type Message struct {
	Title     string            `json:"title"`
	Content   string            `json:"content"`
	Severity  string            `json:"severity"` // critical | warning | info
	EventType string            `json:"eventType"`
	NodeName  string            `json:"nodeName"`
	NodeAddr  string            `json:"nodeAddr,omitempty"`
	Status    string            `json:"status"` // firing | resolved | test
	FiredAt   string            `json:"firedAt"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

func IsSupportedChannelType(channelType string) bool {
	switch strings.ToLower(strings.TrimSpace(channelType)) {
	case ChannelFeiShu, ChannelWeCom, ChannelDingTalk, ChannelWebhook:
		return true
	default:
		return false
	}
}

func ValidateEndpoint(rawURL string) error {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return errors.New("webhook endpoint is required")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return fmt.Errorf("invalid endpoint url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("unsupported endpoint scheme: %s", u.Scheme)
	}
	if strings.TrimSpace(u.Host) == "" {
		return errors.New("endpoint host is required")
	}
	return nil
}

func NewDefaultHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
			DialContext: (&net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout:   5 * time.Second,
			ResponseHeaderTimeout: timeout,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("stopped after 5 redirects")
			}
			if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
				return errors.New("refusing HTTPS redirect to insecure HTTP")
			}
			return nil
		},
	}
}

func Send(ctx context.Context, client *http.Client, cfg ChannelConfig, msg Message) error {
	if err := ValidateEndpoint(cfg.Endpoint); err != nil {
		return err
	}
	if client == nil {
		client = NewDefaultHTTPClient(10 * time.Second)
	}
	if msg.FiredAt == "" {
		msg.FiredAt = time.Now().Format("2006-01-02 15:04:05")
	}

	targetURL := strings.TrimSpace(cfg.Endpoint)
	headers := map[string]string{
		"Content-Type": "application/json; charset=utf-8",
		"User-Agent":   "zhi-ops-alert/2.0",
	}

	var payload interface{}
	switch strings.ToLower(strings.TrimSpace(cfg.Type)) {
	case ChannelFeiShu:
		payload = buildFeiShuPayload(cfg.Secret, msg, time.Now().Unix())
	case ChannelWeCom:
		payload = buildWeComPayload(msg)
	case ChannelDingTalk:
		var err error
		targetURL, err = appendDingTalkSign(targetURL, cfg.Secret, time.Now().UnixMilli())
		if err != nil {
			return err
		}
		payload = buildDingTalkPayload(msg)
	case ChannelWebhook:
		payload = msg
		if secret := strings.TrimSpace(cfg.Secret); secret != "" {
			headers["Authorization"] = "Bearer " + secret
			headers["X-ZhiOps-Webhook-Token"] = secret
		}
	default:
		return fmt.Errorf("unsupported alert channel type: %s", cfg.Type)
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("channel %s returned HTTP %d: %s", cfg.Type, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return validatePlatformResponse(cfg.Type, body)
}

func validatePlatformResponse(channelType string, body []byte) error {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil
	}
	switch strings.ToLower(strings.TrimSpace(channelType)) {
	case ChannelFeiShu:
		var res struct {
			Code          int    `json:"code"`
			StatusCode    int    `json:"StatusCode"`
			Msg           string `json:"msg"`
			StatusMessage string `json:"StatusMessage"`
		}
		if err := json.Unmarshal(trimmed, &res); err == nil {
			if res.Code != 0 {
				return fmt.Errorf("feishu error %d: %s", res.Code, res.Msg)
			}
			if res.StatusCode != 0 {
				return fmt.Errorf("feishu error %d: %s", res.StatusCode, res.StatusMessage)
			}
		}
	case ChannelWeCom, ChannelDingTalk:
		var res struct {
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
		if err := json.Unmarshal(trimmed, &res); err == nil && res.ErrCode != 0 {
			return fmt.Errorf("%s error %d: %s", channelType, res.ErrCode, res.ErrMsg)
		}
	}
	return nil
}

func feishuSign(secret string, timestamp int64) string {
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, secret)
	mac := hmac.New(sha256.New, []byte(stringToSign))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func buildFeiShuPayload(secret string, msg Message, nowUnix int64) map[string]interface{} {
	template := "blue"
	switch strings.ToLower(msg.Severity) {
	case "critical":
		template = "red"
	case "warning":
		template = "orange"
	case "info":
		template = "green"
	}
	if msg.Status == "resolved" {
		template = "green"
	}

	markdown := formatMarkdownBody(msg)
	payload := map[string]interface{}{
		"msg_type": "interactive",
		"card": map[string]interface{}{
			"header": map[string]interface{}{
				"title": map[string]string{
					"tag":     "plain_text",
					"content": msg.Title,
				},
				"template": template,
			},
			"elements": []map[string]interface{}{
				{
					"tag":     "markdown",
					"content": markdown,
				},
			},
		},
	}
	if s := strings.TrimSpace(secret); s != "" {
		payload["timestamp"] = strconv.FormatInt(nowUnix, 10)
		payload["sign"] = feishuSign(s, nowUnix)
	}
	return payload
}

func buildWeComPayload(msg Message) map[string]interface{} {
	return map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": fmt.Sprintf("### %s\n%s", msg.Title, formatMarkdownBody(msg)),
		},
	}
}

func appendDingTalkSign(rawURL, secret string, nowMilli int64) (string, error) {
	s := strings.TrimSpace(secret)
	if s == "" {
		return rawURL, nil
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	ts := strconv.FormatInt(nowMilli, 10)
	stringToSign := ts + "\n" + s
	mac := hmac.New(sha256.New, []byte(s))
	mac.Write([]byte(stringToSign))
	sign := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	q := u.Query()
	q.Set("timestamp", ts)
	q.Set("sign", sign)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func buildDingTalkPayload(msg Message) map[string]interface{} {
	return map[string]interface{}{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": msg.Title,
			"text":  fmt.Sprintf("### %s\n\n%s", msg.Title, formatMarkdownBody(msg)),
		},
	}
}

func formatMarkdownBody(msg Message) string {
	var b strings.Builder
	if msg.NodeName != "" {
		nodeLabel := msg.NodeName
		if msg.NodeAddr != "" {
			nodeLabel = fmt.Sprintf("%s (%s)", msg.NodeName, msg.NodeAddr)
		}
		b.WriteString(fmt.Sprintf("- **节点**: %s\n", nodeLabel))
	}
	if msg.Severity != "" {
		b.WriteString(fmt.Sprintf("- **级别**: %s\n", strings.ToUpper(msg.Severity)))
	}
	if msg.Status != "" {
		b.WriteString(fmt.Sprintf("- **状态**: %s\n", msg.Status))
	}
	if msg.FiredAt != "" {
		b.WriteString(fmt.Sprintf("- **时间**: %s\n", msg.FiredAt))
	}
	if msg.Content != "" {
		b.WriteString(fmt.Sprintf("- **详情**: %s\n", msg.Content))
	}
	return strings.TrimSpace(b.String())
}
