package discovery

import (
	"net"
	"testing"
	"time"
)

func TestSecureTargets(t *testing.T) {
	id:=testID(2)
	other:=testID(3)
	peers:=[]Peer{
		{ID:id, Access:"loopback-only",Port:10,Addresses:[]string{"192.168.1.3"}},
		{ID:other, Access:"mtls",Port:11,Addresses:[]string{"192.168.1.3"}},
		{ID:id, Access:"mtls",Port:9443,Addresses:[]string{"127.0.0.1","8.8.8.8","10.0.0.2","192.168.1.4","192.168.1.4","fd00::1"}},
	}
	onLink:=func(ip net.IP) bool {return ip.Equal(net.ParseIP("192.168.1.4"))}
	got:=SecureTargets(peers,id,onLink)
	if len(got)!=1 || got[0]!="https://192.168.1.4:9443" {t.Fatal(got)}
	if got:=SecureTargets(peers,"invalid",onLink);len(got)!=0 {t.Fatal(got)}
}
func TestSecureObservation(t *testing.T) {
	table:=NewTable(testID(1))
	record:=[]string{"agent_id="+testID(2),"name=cell","cell_version=0.1","access=mtls"}
	now:=time.Now()
	if !table.Observe(record,[]net.IP{net.ParseIP("192.168.1.4"),net.ParseIP("8.8.8.8")},9443,10,now) {t.Fatal("not observed")}
	p:=table.Snapshot(now)
	if len(p)!=1 || p[0].Access!="mtls" || p[0].Trust!="unverified" || len(p[0].Addresses)!=1 {t.Fatal(p)}
	if len(table.Snapshot(now.Add(10*time.Second)))!=0 {t.Fatal("stale address")}
}
