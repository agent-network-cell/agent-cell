package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"time"
)

type Status struct {
	Enabled bool `json:"enabled"`
	SecureEndpoint string `json:"secure_endpoint,omitempty"`
	Peers []Peer `json:"peers"`
	LocalEnabled bool `json:"local_enabled"`
	LocalEndpoint string `json:"local_endpoint,omitempty"`
	LocalPeers []Peer `json:"local_peers,omitempty"`
	LocalError string `json:"local_error,omitempty"`
	MDNSError string `json:"mdns_error,omitempty"`
}

// List reads the local node's observation table, never an advertised endpoint.
func List(ctx context.Context, addr string) (Status,error) {
	host,port,err:=net.SplitHostPort(addr)
	if err!=nil || port=="" || net.ParseIP(host)==nil || !net.ParseIP(host).IsLoopback() {
		return Status{},errors.New("literal loopback address and port required")
	}
	tr:=&http.Transport{DialContext:(&net.Dialer{Timeout:2*time.Second}).DialContext}
	defer tr.CloseIdleConnections()
	c:=&http.Client{Transport:tr,Timeout:3*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return errors.New("redirects disabled")}}
	req,err:=http.NewRequestWithContext(ctx,"GET","http://"+addr+"/v0/local/peers",nil)
	if err!=nil {return Status{},err}
	resp,err:=c.Do(req)
	if err!=nil {return Status{},err}
	defer resp.Body.Close()
	if resp.StatusCode!=http.StatusOK {return Status{},errors.New("peer table unavailable")}
	var result Status
	err=json.NewDecoder(io.LimitReader(resp.Body,1<<20)).Decode(&result)
	return result,err
}
