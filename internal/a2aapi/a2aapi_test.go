package a2aapi

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient"
	"github.com/a2aproject/a2a-go/v2/a2aclient/agentcard"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	s := httptest.NewUnstartedServer(mux)
	// httptest listens on loopback; explicitly check for that assumption.
	if !s.Listener.Addr().(*net.TCPAddr).IP.IsLoopback() {
		t.Fatal("test server is not loopback")
	}
	Register(mux, "http://"+s.Listener.Addr().String(), "test-cell", "0.1.0-dev")
	s.Start()
	t.Cleanup(s.Close)
	return s
}

func TestSDKRoundTrip(t *testing.T) {
	s := testServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, msg := range []string{"hello", "你好，Agent Cell！"} {
		got, err := Send(ctx, s.URL, msg)
		if err != nil || got != msg {
			t.Fatalf("got %q, err=%v; want %q", got, err, msg)
		}
	}
}

func TestOfficialClientAndCard(t *testing.T) {
	s := testServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	card, err := agentcard.DefaultResolver.Resolve(ctx, s.URL)
	if err != nil { t.Fatal(err) }
	if card.Name != "test-cell" || len(card.Skills) != 3 || card.Skills[0].ID != "echo" || len(card.SupportedInterfaces) != 1 || card.SupportedInterfaces[0].ProtocolVersion != a2a.Version {
		t.Fatalf("unexpected card: %+v", card)
	}
	c, err := a2aclient.NewFromCard(ctx, card)
	if err != nil { t.Fatal(err) }
	defer c.Destroy()
	result, err := c.SendMessage(ctx, &a2a.SendMessageRequest{Message: a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart("direct SDK"))})
	if err != nil { t.Fatal(err) }
	m, ok := result.(*a2a.Message)
	if !ok || len(m.Parts) != 1 || m.Parts[0].Text() != "direct SDK" { t.Fatalf("unexpected result: %+v", result) }
	_, err = c.SendMessage(ctx, &a2a.SendMessageRequest{Message: a2a.NewMessage(a2a.MessageRoleUser, a2a.NewDataPart(map[string]any{"unexpected": true}))})
	if err == nil { t.Fatal("accepted non-text part") }
}

func TestLocalOnly(t *testing.T) {
	for _, raw := range []string{"http://192.168.1.2:8080", "http://localhost:8080", "file:///tmp/x", "http://127.0.0.1", "http://u:p@127.0.0.1:8080"} {
		if _, err := Send(context.Background(), raw, "hi"); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
	s := testServer(t)
	if _, err := Send(context.Background(), s.URL, strings.Repeat("x", maxText+1)); err == nil {
		t.Fatal("accepted oversized message")
	}
	req, err := http.NewRequest("POST", s.URL+"/a2a", strings.NewReader("{}"))
	if err != nil {t.Fatal(err)}
	req.Header.Set("Origin", "https://example.invalid")
	resp, err := s.Client().Do(req)
	if err != nil {t.Fatal(err)}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {t.Fatalf("status %d", resp.StatusCode)}
}

func TestRejectCardRedirection(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://192.0.2.1:80/", http.StatusFound)
	}))
	defer s.Close()
	if _, err := Send(context.Background(), s.URL, "hi"); err == nil {
		t.Fatal("followed redirect")
	}
}
