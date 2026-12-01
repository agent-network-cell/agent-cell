package a2aapi

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/agent-network-cell/agent-cell/internal/identity"
	"github.com/agent-network-cell/agent-cell/internal/securetransport"
)

func securePeer(t *testing.T, name string) (identity.Public, tls.Certificate, securetransport.Store) {
	t.Helper()
	dir := t.TempDir()
	id, err := identity.Init(dir, name)
	if err != nil { t.Fatal(err) }
	key, err := identity.LoadKey(dir)
	if err != nil { t.Fatal(err) }
	cert, err := securetransport.Certificate(key)
	if err != nil { t.Fatal(err) }
	return id, cert, securetransport.Store{Dir: dir}
}
func TestSecureA2AEcho(t *testing.T) {
	a, ac, as := securePeer(t, "alpha")
	b, bc, bs := securePeer(t, "beta")
	c, cc, cs := securePeer(t, "stranger")
	for _, p := range []struct{s securetransport.Store; id string}{{as,b.ID},{bs,a.ID},{cs,a.ID},{bs,c.ID}} {
		if err := p.s.Allow(p.id); err != nil { t.Fatal(err) }
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil { t.Fatal(err) }
	defer l.Close()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error,1)
	go func(){done <- ServeSecure(ctx,l,a.Name,"0.1.0-dev",ac,as)}()
	defer func(){cancel();select {case err:=<-done: if err!=nil {t.Error(err)};case <-time.After(5*time.Second):t.Error("shutdown timeout")}}()
	base := "https://"+l.Addr().String()
	got, err := SendSecure(ctx,base,"你好，Cell！",a.ID,bc,bs)
	if err!=nil || got!="你好，Cell！" {t.Fatalf("Echo=%q err=%v",got,err)}
	if _,err=SendSecure(ctx,base,"unknown caller",a.ID,cc,cs);err==nil{t.Fatal("unpaired caller accepted")}
	if _,err=SendSecure(ctx,base,"wrong fingerprint",c.ID,bc,bs);err==nil{t.Fatal("wrong pin accepted")}
	cfg,err:=securetransport.ClientConfig(bc,bs,a.ID)
	if err!=nil{t.Fatal(err)}
	tr:=&http.Transport{TLSClientConfig:cfg}
	defer tr.CloseIdleConnections()
	client:=newHTTPClient(tr)
	resp,err:=client.Get(base+"/v0/local/info")
	if err!=nil{t.Fatal(err)}
	resp.Body.Close()
	if resp.StatusCode!=404{t.Fatal("local diagnostics exposed",resp.StatusCode)}
	resp,err=client.Post(base+"/a2a","application/json",strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"GetTask","params":{"id":"x"}}`))
	if err!=nil{t.Fatal(err)}
	defer resp.Body.Close()
	var out struct{ Error struct{Code int `json:"code"`} `json:"error"` }
	if err:=json.NewDecoder(resp.Body).Decode(&out);err!=nil || out.Error.Code!=-32601 {t.Fatal("forbidden method not rejected",out,err)}
	if err=as.Revoke(b.ID);err!=nil{t.Fatal(err)}
	if _,err=SendSecure(ctx,base,"revoked",a.ID,bc,bs);err==nil{t.Fatal("revoked caller accepted")}
}
