// Package discovery maintains untrusted, expiring DNS-SD observations.
package discovery

import (
	"encoding/hex"
	"net"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxPeers = 256
const maxAge = 30 * time.Second

type Peer struct {
	ID string `json:"agent_id"`
	Name string `json:"name"`
	Addresses []string `json:"addresses"`
	Port int `json:"advertised_port"`
	Access string `json:"access"`
	Trust string `json:"trust"`
	Source string `json:"source,omitempty"`
	LastSeen time.Time `json:"last_seen"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Table struct {
	mu sync.Mutex
	self string
	peers map[string]Peer
}

func NewTable(self string) *Table {
	return &Table{self:self, peers:make(map[string]Peer)}
}

func validID(id string) bool {
	s := strings.TrimPrefix(id,"sha256:")
	if len(id)!=71 || len(s)!=64 || strings.ToLower(s)!=s { return false }
	_, err := hex.DecodeString(s)
	return err==nil
}

func validName(s string) bool {
	if s=="" || len(s)>128 || !utf8.ValidString(s) {return false}
	for _, r := range s {if unicode.IsControl(r) {return false}}
	return true
}

// Observe only records metadata. Nothing here authorizes a peer or dials a URL.
func (t *Table) Observe(txt []string, ips []net.IP, port int, ttl uint32, now time.Time) bool {
	if len(txt)>16 || port<1 || port>65535 || ttl==0 {return false}
	kv := make(map[string]string)
	for _, item := range txt {
		k,v,ok:=strings.Cut(item,"=")
		if !ok || len(item)>255 {return false}
		if _,duplicate:=kv[k]; duplicate {return false}
		kv[k]=v
	}
	id,name:=kv["agent_id"],kv["name"]
	if !validID(id) || id==t.self || !validName(name) || kv["cell_version"]!="0.1" || (kv["access"]!="loopback-only" && kv["access"]!="mtls") {return false}
	addrs:=make([]string,0,8)
	seen:=make(map[string]bool)
	for _, ip:=range ips {
		if ip==nil || !ip.IsGlobalUnicast() || ip.IsLoopback() {continue}
		if kv["access"]=="mtls" && !PrivateIPv4(ip) {continue}
		s:=ip.String()
		if !seen[s] && len(addrs)<8 {addrs=append(addrs,s); seen[s]=true}
	}
	if len(addrs)==0 {return false}
	sort.Strings(addrs)
	age:=time.Duration(ttl)*time.Second
	if age>maxAge {age=maxAge}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.prune(now)
	if _,ok:=t.peers[id]; !ok && len(t.peers)>=maxPeers {return false}
	t.peers[id]=Peer{ID:id,Name:name,Addresses:addrs,Port:port,Access:kv["access"],Trust:"unverified",Source:"mdns",LastSeen:now,ExpiresAt:now.Add(age)}
	return true
}

func (t *Table) prune(now time.Time) {
	for id,p:=range t.peers {if !now.Before(p.ExpiresAt) {delete(t.peers,id)}}
}

func (t *Table) Snapshot(now time.Time) []Peer {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.prune(now)
	out:=make([]Peer,0,len(t.peers))
	for _,p:=range t.peers {
		p.Addresses=append([]string(nil),p.Addresses...)
		out=append(out,p)
	}
	sort.Slice(out,func(i,j int)bool{return out[i].ID<out[j].ID})
	return out
}

// Clear drops stale observations when a LAN session ends.
func (t *Table) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	clear(t.peers)
}
