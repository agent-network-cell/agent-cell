package discovery

import (
	"errors"
	"net"
	"sort"
	"strconv"
)

// LAN selects one up, multicast-capable interface with a private IPv4 address.
// Selection is deterministic; it does not guess whether a network is trustworthy.
type LAN struct {
	Interface net.Interface
	IP net.IP
	Prefix string
}

func PrivateIPv4(ip net.IP) bool {
	return ip.To4() != nil && ip.IsPrivate() && ip.IsGlobalUnicast() && !ip.IsLoopback()
}

func candidates() []LAN {
	ifaces, err := net.Interfaces()
	if err != nil { return nil }
	sort.Slice(ifaces, func(i,j int) bool { return ifaces[i].Index < ifaces[j].Index })
	var out []LAN
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagMulticast == 0 || iface.Flags&net.FlagLoopback != 0 { continue }
		addrs, err := iface.Addrs()
		if err != nil { continue }
		var ips []LAN
		for _, addr := range addrs {
			ip, subnet, err := net.ParseCIDR(addr.String())
			if err == nil && PrivateIPv4(ip) { ips = append(ips, LAN{Interface:iface, IP:ip, Prefix:subnet.String()}) }
		}
		sort.Slice(ips,func(i,j int) bool { if ips[i].IP.String()==ips[j].IP.String() {return ips[i].Prefix<ips[j].Prefix};return ips[i].IP.String()<ips[j].IP.String() })
		out=append(out,ips...)
	}
	return out
}

func SelectLAN() (LAN,error) {
	choices := candidates()
	if len(choices)==0 { return LAN{}, errors.New("no multicast-capable private IPv4 interface") }
	return choices[0],nil
}

func LANForIP(ip net.IP) (LAN,error) {
	for _, choice := range candidates() {
		if choice.IP.Equal(ip) { return choice,nil }
	}
	return LAN{},errors.New("secure listener is not on an eligible multicast interface")
}

// OnLink limits automatic outbound dials to directly attached private subnets.
func OnLink(ip net.IP) bool {
	if !PrivateIPv4(ip) { return false }
	for _, choice := range candidates() {
		addrs,err:=choice.Interface.Addrs()
		if err!=nil { continue }
		for _,a:=range addrs {
			local, subnet,err:=net.ParseCIDR(a.String())
			if err==nil && PrivateIPv4(local) && subnet.Contains(ip) { return true }
		}
	}
	return false
}

// SecureTargets returns only bounded, unverified HTTPS address hints.
// Authorization and TLS key verification are mandatory at the call site.
func SecureTargets(peers []Peer, id string, onLink func(net.IP) bool) []string {
	var out []string
	seen:=map[string]bool{}
	if !validID(id) { return out }
	for _,p:=range peers {
		if p.ID!=id || p.Access!="mtls" || p.Port<1 || p.Port>65535 { continue }
		for _,a:=range p.Addresses {
			ip:=net.ParseIP(a)
			if p.Source=="local" {
				if a!="127.0.0.1" {continue}
			} else if !PrivateIPv4(ip) || !onLink(ip) { continue }
			u:="https://"+net.JoinHostPort(ip.String(),strconv.Itoa(p.Port))
			if !seen[u] && len(out)<8 { out=append(out,u);seen[u]=true }
		}
	}
	return out
}

// InterfaceReport describes actual eligible candidates and the deterministic selection.
type InterfaceReport struct {
	Name string `json:"name"`
	Index int `json:"index"`
	IP string `json:"ipv4"`
	Prefix string `json:"prefix"`
	Selected bool `json:"selected"`
}
func Interfaces() []InterfaceReport {
	out:=make([]InterfaceReport,0)
	for i,lan:=range candidates(){
		out=append(out,InterfaceReport{Name:lan.Interface.Name,Index:lan.Interface.Index,IP:lan.IP.String(),Prefix:lan.Prefix,Selected:i==0})
	}
	return out
}
