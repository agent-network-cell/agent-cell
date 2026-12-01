package a2aapi

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2aclient/agentcard"
	"github.com/agent-network-cell/agent-cell/internal/securetransport"
	"github.com/agent-network-cell/agent-cell/internal/skills"
)

// secureEchoRequest allows only standalone SendMessage with no tasks or push callbacks.
// Decode and re-encode the envelope so the authorization and SDK see the same method.
func secureSkillRequest(w http.ResponseWriter, r *http.Request, allowed func(*http.Request,string)bool) bool {
	var req struct {
		Version string `json:"jsonrpc"`
		ID json.RawMessage `json:"id"`
		Method string `json:"method"`
		Params json.RawMessage `json:"params"`
	}
	fail := func(code int, message string) bool {
		id := req.ID
		if len(id) == 0 {
			id = json.RawMessage("null")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": message},
		})
		return false
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "request too large or unreadable", http.StatusBadRequest)
		return false
	}
	if json.Unmarshal(body, &req) != nil || req.Version != "2.0" || len(req.ID) == 0 {
		return fail(-32600, "Invalid Request")
	}
	if req.Method != "SendMessage" {
		return fail(-32601, "Method not allowed by Echo policy")
	}
	var params a2a.SendMessageRequest
	if json.Unmarshal(req.Params, &params) != nil || params.Message == nil ||
		params.Message.TaskID != "" || len(params.Message.ReferenceTasks) != 0 ||
		(params.Config != nil && params.Config.PushConfig != nil) {
		return fail(-32602, "Only standalone Echo messages without push configuration are allowed")
	}
	// The SDK independently validates parameters. Re-encoding removes duplicate
	// top-level keys without rewriting any SDK-specific content.
	id,err:=skills.Selected(params.Message.Metadata)
	if err!=nil{return fail(-32602,"Invalid skill selector")}
	if !allowed(r,id){return fail(-32600,"Skill not authorized")}
	// Authorization and execution must see the same typed parameters.
	req.Params,err=json.Marshal(params)
	if err!=nil{return fail(-32600,"Invalid parameters")}
	canonical, err := json.Marshal(req)
	if err != nil {
		return fail(-32600, "Invalid Request")
	}
	r.Body = io.NopCloser(bytes.NewReader(canonical))
	r.ContentLength = int64(len(canonical))
	return true
}

// SecureHandler exposes only the A2A Card and Echo RPC, not local diagnostics.
// Every request is checked against the live trust store after mTLS authentication.
func SecureHandler(baseURL, name, version string, store securetransport.Store) http.Handler {
	mux := http.NewServeMux()
	register(mux,baseURL,name,version,func(r *http.Request,skill string)bool{
		if r.TLS==nil{return false}
		id,err:=securetransport.PeerID(*r.TLS,x509.ExtKeyUsageClientAuth)
		return err==nil && store.AllowedSkill(id,skill)
	})
	return securetransport.Authorize(store, mux)
}

// ServeSecure must use an explicit private IPv4 or loopback listener.
func ServeSecure(ctx context.Context, listener net.Listener, name, version string, cert tls.Certificate, store securetransport.Store) error {
	if err := securetransport.Address(listener.Addr().String(), false); err != nil {
		return err
	}
	srv := &http.Server{
		Handler: SecureHandler("https://"+listener.Addr().String(), name, version, store),
		TLSConfig: securetransport.ServerConfig(cert, store),
		ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second,
		WriteTimeout: 5 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 8192,
	}
	done := make(chan error, 1)
	go func() { done <- srv.ServeTLS(listener, "", "") }()
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) { return nil }
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := srv.Shutdown(shutdown)
		if err != nil { _ = srv.Close() }
		serveErr := <-done
		if errors.Is(serveErr, http.ErrServerClosed) { serveErr = nil }
		return errors.Join(err, serveErr)
	}
}

// SendSecure authenticates the target by fingerprint, never by mDNS or name.
func SendSecure(ctx context.Context, baseURL, message, peer string, cert tls.Certificate, store securetransport.Store) (string, error) {
	return SendSecureSkill(ctx,baseURL,message,peer,"echo",cert,store)
}

func SendSecureSkill(ctx context.Context,baseURL,message,peer,skill string,cert tls.Certificate,store securetransport.Store)(string,error){
	if !store.AllowedSkill(peer,skill){return "",errors.New("target skill has no local permission")}
	base, err := securetransport.URL(baseURL)
	if err != nil { return "", err }
	cfg, err := securetransport.ClientConfig(cert, store, peer)
	if err != nil { return "", err }
	tr := &http.Transport{TLSClientConfig: cfg, DialContext: (&net.Dialer{Timeout: 3*time.Second}).DialContext}
	defer tr.CloseIdleConnections()
	return send(ctx, base, message, newHTTPClient(tr), securetransport.URL,skill)
}

// InspectSecure retrieves the authenticated card only; it never submits a task.
func InspectSecure(ctx context.Context,baseURL,peer string,cert tls.Certificate,store securetransport.Store)(*a2a.AgentCard,error){
	base,err:=securetransport.URL(baseURL)
	if err!=nil{return nil,err}
	if base.Path!="" && base.Path!="/"{return nil,errors.New("base URL required")}
	cfg,err:=securetransport.ClientConfig(cert,store,peer)
	if err!=nil{return nil,err}
	tr:=&http.Transport{TLSClientConfig:cfg,DialContext:(&net.Dialer{Timeout:2*time.Second}).DialContext}
	defer tr.CloseIdleConnections()
	return agentcard.NewResolver(newHTTPClient(tr)).Resolve(ctx,base.String())
}
