// Package node exposes loopback-only diagnostics and A2A Echo.
package node

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/agent-network-cell/agent-cell/internal/identity"
	"github.com/agent-network-cell/agent-cell/internal/discovery"
	"github.com/agent-network-cell/agent-cell/internal/a2aapi"
)

func Handler(id identity.Public) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ready"})
	})
	mux.HandleFunc("GET /v0/local/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(id)
	})
	return mux
}

func Listen(addr string) (net.Listener, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return nil, errors.New("diagnostics must bind a literal loopback address")
	}
	return net.Listen("tcp", addr)
}

func Serve(ctx context.Context, listener net.Listener, id identity.Public) error {
	return ServeWithDiscovery(ctx,listener,id,false)
}

func ServeWithDiscovery(ctx context.Context, listener net.Listener, id identity.Public, enabled bool) error {
	return ServeWithEndpoint(ctx,listener,id,enabled,nil)
}

func ServeWithEndpoint(ctx context.Context, listener net.Listener, id identity.Public, enabled bool, endpoint *net.TCPAddr) error {
	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok || !addr.IP.IsLoopback() {
		return errors.New("A2A listener must be loopback")
	}
	table:=discovery.NewTable(id.ID)
	if enabled {
		var stop func()
		var err error
		if endpoint!=nil {stop,err=discovery.StartSecure(ctx,id.ID,id.Name,endpoint,table)} else {stop,err=discovery.Start(ctx,id.ID,id.Name,addr.Port,table)}
		if err!=nil {return err}
		defer stop()
	}
	return serveLocal(ctx,listener,id,func() discovery.Status {
		return discovery.Status{Enabled:enabled,Peers:table.Snapshot(time.Now())}
	})
}

func serveLocal(ctx context.Context, listener net.Listener, id identity.Public, status func() discovery.Status) error {
	addr,ok:=listener.Addr().(*net.TCPAddr)
	if !ok || !addr.IP.IsLoopback() {return errors.New("local listener must be loopback")}
	mux := http.NewServeMux()
	mux.Handle("GET /v0/local/peers",http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Type","application/json")
		w.Header().Set("Cache-Control","no-store")
		_ = json.NewEncoder(w).Encode(status())
	}))
	mux.Handle("/", Handler(id))
	a2aapi.Register(mux, "http://"+addr.String(), id.Name, "0.1.0-cognition-preview")
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(listener) }()
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := srv.Shutdown(shutdown)
		if err != nil {
			_ = srv.Close()
		}
		serveErr := <-done
		if err != nil {
			return err
		}
		if !errors.Is(serveErr, http.ErrServerClosed) {
			return serveErr
		}
		return nil
	}
}
