// Package a2aapi adapts the official A2A SDK to the Cell's bounded Echo skill.
package a2aapi

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient"
	"github.com/a2aproject/a2a-go/v2/a2aclient/agentcard"
	"github.com/a2aproject/a2a-go/v2/a2asrv"
)

const maxText = 8192
const maxRequest = 64 << 10

// Register mounts an A2A 1.0 JSON-RPC endpoint and public Agent Card.
// The caller MUST bind the HTTP listener to loopback.
func Register(mux *http.ServeMux, baseURL, name, version string) {
	register(mux, baseURL, name, version, false)
}

// secure registration is private: only SecureHandler may expose it.
func register(mux *http.ServeMux, baseURL, name, version string, secure bool) {
	card := &a2a.AgentCard{
		Name: name,
		Description: "Local Agent Cell with a deterministic text Echo skill",
		Version: version,
		SupportedInterfaces: []*a2a.AgentInterface{
			a2a.NewAgentInterface(baseURL+"/a2a", a2a.TransportProtocolJSONRPC),
		},
		DefaultInputModes: []string{"text/plain"},
		DefaultOutputModes: []string{"text/plain"},
		Capabilities: a2a.AgentCapabilities{},
		Skills: []a2a.AgentSkill{{
			ID: "echo", Name: "Echo", Description: "Returns a single text part unchanged.",
			Tags: []string{"echo", "diagnostic"},
			Examples: []string{"Hello, Cell!"},
		}},
	}
	if secure {
		card.Description = "Agent Cell Echo over explicitly paired mutual TLS"
		card.SecuritySchemes = a2a.NamedSecuritySchemes{
			"cell-mtls": a2a.MutualTLSSecurityScheme{Description: "TLS 1.3, explicit Ed25519 public key fingerprints"},
		}
		card.SecurityRequirements = a2a.SecurityRequirementsOptions{{"cell-mtls": {}}}
	}
	executor := a2asrv.AgentExecutorFunc(echo)
	handler := a2asrv.NewJSONRPCHandler(a2asrv.NewHandler(executor))
	mux.Handle("GET "+a2asrv.WellKnownAgentCardPath, a2asrv.NewStaticAgentCardHandler(card))
	// Bound simultaneous requests and request bytes; reject browser-originated POSTs.
	slots := make(chan struct{}, 16)
	mux.Handle("POST /a2a", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		validHost := err == nil && net.ParseIP(host) != nil && net.ParseIP(host).IsLoopback()
		if secure {
			validHost = r.TLS != nil && r.TLS.HandshakeComplete && r.Host == strings.TrimPrefix(baseURL, "https://")
		}
		if !validHost || r.Header.Get("Origin") != "" {
			http.Error(w, "invalid origin or transport", http.StatusForbidden)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func(){ <-slots }()
		default:
			http.Error(w, "busy", http.StatusTooManyRequests)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxRequest)
		if secure && !secureEchoRequest(w, r) {
			return
		}
		handler.ServeHTTP(w, r)
	}))
}

func echo(ctx context.Context, ec *a2asrv.ExecutorContext) iter.Seq2[a2a.Event, error] {
	return func(yield func(a2a.Event, error) bool) {
		if err := ctx.Err(); err != nil {
			yield(nil, err)
			return
		}
		if ec == nil || ec.Message == nil {
			yield(nil, a2a.ErrInvalidParams)
			return
		}
		m := ec.Message
		if m.Role != a2a.MessageRoleUser || m.TaskID != "" || len(m.ReferenceTasks) != 0 || len(m.Parts) != 1 || m.Parts[0] == nil {
			yield(nil, a2a.ErrInvalidParams)
			return
		}
		t, ok := m.Parts[0].Content.(a2a.Text)
		if !ok || len(t) == 0 || len(t) > maxText {
			yield(nil, a2a.ErrInvalidParams)
			return
		}
		msg := a2a.NewMessage(a2a.MessageRoleAgent, a2a.NewTextPart(string(t)))
		msg.ContextID = ec.ContextID
		yield(msg, nil)
	}
}

// localURL only accepts explicit loopback HTTP URLs. No DNS, file URLs or credentials.
func localURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Host == "" ||
		u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return nil, errors.New("expected a literal loopback HTTP URL")
	}
	host, port, err := net.SplitHostPort(u.Host)
	if err != nil || port == "" || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return nil, errors.New("explicit loopback IP and port required")
	}
	return u, nil
}

// Send uses the official card resolver and JSON-RPC SDK client.
// A discovered interface must stay on the explicitly selected origin.
func Send(ctx context.Context, baseURL, message string) (string, error) {
	base, err := localURL(baseURL)
	if err != nil {
		return "", err
	}
	transport := &http.Transport{DialContext: (&net.Dialer{Timeout: 3 * time.Second}).DialContext}
	defer transport.CloseIdleConnections()
	return send(ctx, base, message, newHTTPClient(transport), localURL)
}

func newHTTPClient(transport *http.Transport) *http.Client {
	return &http.Client{Transport: transport, Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("redirects are disabled") }}
}

func send(ctx context.Context, base *url.URL, message string, httpClient *http.Client, validate func(string) (*url.URL, error)) (string, error) {
	if base.Path != "" && base.Path != "/" {
		return "", errors.New("provide a base URL, not a path")
	}
	if len(message) == 0 || len(message) > maxText {
		return "", errors.New("message must contain 1–8192 bytes")
	}
	resolver := agentcard.NewResolver(httpClient)
	card, err := resolver.Resolve(ctx, base.String())
	if err != nil {
		return "", fmt.Errorf("resolve Agent Card: %w", err)
	}
	var selected []*a2a.AgentInterface
	for _, iface := range card.SupportedInterfaces {
		if iface == nil || iface.ProtocolBinding != a2a.TransportProtocolJSONRPC || iface.ProtocolVersion != a2a.Version {
			continue
		}
		u, err := validate(iface.URL)
		if err == nil && u.Scheme == base.Scheme && strings.EqualFold(u.Host, base.Host) && u.Path == "/a2a" && u.RawPath == "" {
			selected = append(selected, iface)
		}
	}
	if len(selected) == 0 {
		return "", errors.New("no same-origin A2A 1.0 JSON-RPC interface")
	}
	card.SupportedInterfaces = selected
	client, err := a2aclient.NewFromCard(ctx, card, a2aclient.WithJSONRPCTransport(httpClient))
	if err != nil {
		return "", err
	}
	defer client.Destroy()
	result, err := client.SendMessage(ctx, &a2a.SendMessageRequest{
		Message: a2a.NewMessage(a2a.MessageRoleUser, a2a.NewTextPart(message)),
	})
	if err != nil {
		return "", err
	}
	m, ok := result.(*a2a.Message)
	if !ok || m.Role != a2a.MessageRoleAgent || len(m.Parts) != 1 || m.Parts[0] == nil {
		return "", errors.New("expected a direct agent text message")
	}
	t, ok := m.Parts[0].Content.(a2a.Text)
	if !ok {
		return "", errors.New("expected text")
	}
	return string(t), nil
}
