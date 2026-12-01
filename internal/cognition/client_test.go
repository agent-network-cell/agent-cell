package cognition

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCompatibleHTTPS(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-only" {
			t.Error("unexpected request")
		}
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Model != DefaultModel || req.Stream || len(req.Messages) != 2 || req.Messages[1].Content != "你好" {
			t.Error("invalid payload", err)
		}
		fmt.Fprint(w, `{"choices":[{"message":{"content":"你好，Cell"}}]}`)
	}))
	defer s.Close()
	c, err := newClient(Config{BaseURL: s.URL + "/v1", APIKey: "test-only"}, s.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	got, err := c.Think(context.Background(), "你好")
	if err != nil || got != "你好，Cell" {
		t.Fatal(got, err)
	}
}
func TestRejectInvalidAndRedirect(t *testing.T) {
	for _, base := range []string{"http://example.test", "https://user:pass@example.test", "https://example.test?x=y"} {
		if _, err := New(Config{BaseURL: base, APIKey: "test-only"}); err == nil {
			t.Fatal("accepted invalid URL")
		}
	}
	if _, err := New(Config{}); err == nil {
		t.Fatal("missing key accepted")
	}
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("redirect followed") }))
	defer target.Close()
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 307) }))
	defer s.Close()
	c, err := newClient(Config{BaseURL: s.URL, APIKey: "test-only"}, s.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err = c.Think(context.Background(), "hello"); err == nil {
		t.Fatal("redirect accepted")
	}
}
func TestResponseLimits(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{{401, "test-only"}, {200, strings.Repeat("x", maxBody+1)}, {200, `{"choices":[{"message":{"content":"test-only"}}]}`}, {200, `{"choices":[{"message":{"content":"hello","tool_calls":[{}]}}]}`}, {200, `{"choices":[]}`}} {
		s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); fmt.Fprint(w, tc.body) }))
		c, err := newClient(Config{BaseURL: s.URL, APIKey: "test-only"}, s.Client().Transport)
		if err != nil {
			t.Fatal(err)
		}
		got, err := c.Think(context.Background(), "hello")
		if err == nil || got != "" || strings.Contains(err.Error(), "test-only") {
			t.Fatal("unsafe response", err)
		}
		c.Close()
		s.Close()
	}
}
func TestCanceledAndOversize(t *testing.T) {
	c, err := New(Config{APIKey: "test-only"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err = c.Think(context.Background(), strings.Repeat("x", maxInput+1)); err == nil {
		t.Fatal("accepted oversized input")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = c.Think(ctx, "hello"); err == nil {
		t.Fatal("cancellation ignored")
	}
}
