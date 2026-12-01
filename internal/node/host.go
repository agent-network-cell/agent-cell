package node

import (
	"context"
	"crypto/ed25519"
	"errors"
	"log/slog"
	"net"
	"time"

	"github.com/agent-network-cell/agent-cell/internal/a2aapi"
	"github.com/agent-network-cell/agent-cell/internal/discovery"
	"github.com/agent-network-cell/agent-cell/internal/identity"
	"github.com/agent-network-cell/agent-cell/internal/securetransport"
)

// ServeHost adds independent same-user, same-host discovery to automatic mode.
// The local secure endpoint never shares the unauthenticated diagnostics server.
func ServeHost(ctx context.Context, local net.Listener, id identity.Public, key ed25519.PrivateKey, store securetransport.Store, localOnly bool) error {
	dir,err:=discovery.RegistryDir()
	if err!=nil{return err}
	listener,err:=net.Listen("tcp4","127.0.0.1:0")
	if err!=nil{return err}
	defer listener.Close()
	cert,err:=securetransport.Certificate(key)
	if err!=nil{return err}
	ctx,cancel:=context.WithCancel(ctx)
	defer cancel()
	stop,err:=discovery.RegisterLocal(ctx,dir,id.ID,id.Name,listener.Addr().(*net.TCPAddr).Port)
	if err!=nil{return err}
	defer stop()
	endpoint:="https://"+listener.Addr().String()
	slog.Info("Local mTLS online","endpoint",endpoint)
	addLocal:=func(s discovery.Status)discovery.Status{
		s.LocalEnabled=true
		s.LocalEndpoint=endpoint
		peers,e:=discovery.LocalPeers(dir,id.ID,time.Now())
		s.LocalPeers=peers
		if e!=nil{s.LocalError=e.Error()}
		return s
	}
	done:=make(chan error,2)
	go func(){done<-a2aapi.ServeSecure(ctx,listener,id.Name,"0.1.0-local-preview",cert,store)}()
	go func(){
		if localOnly{
			done<-serveLocal(ctx,local,id,func()discovery.Status{return addLocal(discovery.Status{Peers:[]discovery.Peer{}})})
			return
		}
		done<-serveAdaptive(ctx,local,id,key,store,addLocal)
	}()
	first:=<-done
	cancel()
	return errors.Join(first,<-done)
}
