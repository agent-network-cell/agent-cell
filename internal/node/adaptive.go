package node

import (
	"context"
	"crypto/ed25519"
	"errors"
	"log/slog"
	"net"
	"sync/atomic"
	"time"

	"github.com/agent-network-cell/agent-cell/internal/a2aapi"
	"github.com/agent-network-cell/agent-cell/internal/discovery"
	"github.com/agent-network-cell/agent-cell/internal/identity"
	"github.com/agent-network-cell/agent-cell/internal/mobility"
	"github.com/agent-network-cell/agent-cell/internal/securetransport"
)

// ServeAdaptive leaves local diagnostics alive while the optional LAN session
// is replaced. No reinitialization of identity or trust occurs on network change.
func ServeAdaptive(ctx context.Context, local net.Listener, id identity.Public, key ed25519.PrivateKey, store securetransport.Store) error {
	return serveAdaptive(ctx,local,id,key,store,func(s discovery.Status)discovery.Status{return s})
}

func serveAdaptive(ctx context.Context, local net.Listener,id identity.Public,key ed25519.PrivateKey,store securetransport.Store,decorate func(discovery.Status)discovery.Status)error{
	ctx,cancel:=context.WithCancel(ctx)
	defer cancel()
	table:=discovery.NewTable(id.ID)
	var endpoint atomic.Value
	endpoint.Store("")
	selectNetwork:=func() mobility.Network {
		lan,err:=discovery.SelectLAN()
		if err!=nil {return mobility.Network{}}
		return mobility.Network{IP:lan.IP.String(),Index:lan.Interface.Index,Prefix:lan.Prefix}
	}
	start:=func(parent context.Context,n mobility.Network)(mobility.Session,error) {
		// Recheck the selected address before binding; a change will be retried.
		lan,err:=discovery.LANForIP(net.ParseIP(n.IP))
		if err!=nil || lan.Interface.Index!=n.Index || lan.Prefix!=n.Prefix {return mobility.Session{},errors.New("LAN selection changed")}
		addr:=net.JoinHostPort(n.IP,"0")
		if err=securetransport.Address(addr,true);err!=nil {return mobility.Session{},err}
		listener,err:=net.Listen("tcp4",addr)
		if err!=nil {slog.Warn("LAN bind failed","error",err);return mobility.Session{},err}
		cert,err:=securetransport.Certificate(key)
		if err!=nil {listener.Close();slog.Warn("LAN certificate failed","error",err);return mobility.Session{},err}
		sessionCtx,stop:=context.WithCancel(parent)
		stopDiscovery,err:=discovery.StartSecure(sessionCtx,id.ID,id.Name,listener.Addr().(*net.TCPAddr),table)
		if err!=nil {
			stop()
			listener.Close()
			table.Clear()
			slog.Warn("LAN discovery registration failed","error",err)
			return mobility.Session{},err
		}
		actual:="https://"+listener.Addr().String()
		endpoint.Store(actual)
		slog.Info("LAN mTLS Echo online","endpoint",actual)
		done:=make(chan struct{})
		go func(){
			defer close(done)
			err:=a2aapi.ServeSecure(sessionCtx,listener,id.Name,"0.1.0-local-preview",cert,store)
			stop()
			listener.Close()
			endpoint.Store("")
			stopDiscovery()
			table.Clear()
			if err!=nil && parent.Err()==nil {slog.Warn("LAN session ended","error",err)}
			slog.Info("LAN mTLS Echo offline","endpoint",actual)
		}()
		return mobility.Session{Done:done,Stop:stop},nil
	}
	networkDone:=make(chan struct{})
	go func(){defer close(networkDone);mobility.Run(ctx,2*time.Second,selectNetwork,start)}()
	err:=serveLocal(ctx,local,id,func() discovery.Status {
		current:=endpoint.Load().(string)
		peers:=table.Snapshot(time.Now())
		if current=="" {peers=[]discovery.Peer{}}
		return decorate(discovery.Status{Enabled:current!="",SecureEndpoint:current,Peers:peers})
	})
	cancel()
	<-networkDone
	return err
}
