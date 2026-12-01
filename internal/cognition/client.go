// Package cognition provides an optional, text-only OpenAI-compatible client.
package cognition

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
	"unicode"
)

const DefaultBase = "https://apihub.agnes-ai.com/v1"
const DefaultModel = "agnes-3.0-flash"
const maxInput = 8192
const maxBody = 1 << 20
const systemPrompt = "You are an Agent Cell cognition assistant. Reply to the user's request or suggest a native skill (echo, text.upper, text.sha256) in plain text if useful. You cannot execute skills, change permissions, or delegate tasks. Never claim an action has been executed."

type Config struct{ BaseURL, Model, APIKey string }
type Client struct {
	endpoint, model, key string
	http                 *http.Client
}
type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}
type request struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
	Stream   bool      `json:"stream"`
}

func New(cfg Config) (*Client, error) {
	tr := &http.Transport{TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 25 * time.Second, IdleConnTimeout: 30 * time.Second, MaxIdleConns: 2}
	return newClient(cfg, tr)
}

// A transport injection is private and used only by local HTTPS tests.
func newClient(cfg Config, tr http.RoundTripper) (*Client, error) {
	if cfg.BaseURL == "" {
		cfg.BaseURL = DefaultBase
	}
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" || u.RawPath != "" {
		return nil, errors.New("API base must be an explicit HTTPS URL without credentials, query or fragment")
	}
	if strings.TrimSpace(cfg.APIKey) == "" || strings.ContainsAny(cfg.APIKey, "\r\n") || strings.TrimSpace(cfg.APIKey) != cfg.APIKey {
		return nil, errors.New("valid AGENTCELL_API_KEY required")
	}
	if len(cfg.Model) > 128 || strings.TrimSpace(cfg.Model) == "" {
		return nil, errors.New("invalid model")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/chat/completions"
	h := &http.Client{Transport: tr, Timeout: 35 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirect blocked") }}
	return &Client{endpoint: u.String(), model: cfg.Model, key: cfg.APIKey, http: h}, nil
}

func (c *Client) Close() { c.http.CloseIdleConnections() }

// Think performs one request; it never invokes a skill or retries a request.
func (c *Client) Think(ctx context.Context, input string) (string, error) {
	if err := c.validateInput(input); err != nil {
		return "", err
	}
	return c.complete(ctx, []message{{"system", systemPrompt}, {"user", input}})
}

func (c *Client) validateInput(input string) error {
	if strings.TrimSpace(input) == "" || len(input) > maxInput || !utf8.ValidString(input) {
		return errors.New("input must be 1–8192 UTF-8 bytes")
	}
	if strings.Contains(input, c.key) {
		return errors.New("input contains API credential; not sent")
	}
	return nil
}

// complete receives only locally constructed messages from Think or Session.
func (c *Client) complete(ctx context.Context, messages []message) (string, error) {
	payload, err := json.Marshal(request{Model: c.model, Messages: messages, Stream: false})
	if err != nil {
		return "", errors.New("encode model request failed")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
	if err != nil {
		return "", errors.New("create model request failed")
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errors.New("model request failed (check network, TLS or timeout)")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("model API returned HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil || len(b) > maxBody {
		return "", errors.New("model response unreadable or too large")
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content   string          `json:"content"`
				ToolCalls json.RawMessage `json:"tool_calls"`
			} `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(b, &out) != nil || len(out.Choices) == 0 {
		return "", errors.New("invalid model response")
	}
	m := out.Choices[0].Message
	if len(m.ToolCalls) > 0 && string(m.ToolCalls) != "null" && string(m.ToolCalls) != "[]" {
		return "", errors.New("model tool calls are not supported")
	}
	if strings.TrimSpace(m.Content) == "" || len(m.Content) > maxInput || !utf8.ValidString(m.Content) {
		return "", errors.New("invalid or oversized model text")
	}
	// Do not display a credential echoed by an upstream provider.
	if strings.Contains(m.Content, c.key) {
		return "", errors.New("model response contained credential; suppressed")
	}
	for _, r := range m.Content {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return "", errors.New("model response contained terminal control characters")
		}
	}
	return m.Content, nil
}
