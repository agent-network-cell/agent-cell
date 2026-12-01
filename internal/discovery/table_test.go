package discovery

import (
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func testID(i int) string {return fmt.Sprintf("sha256:%064x",i)}
func txt(id string) []string {return []string{"agent_id="+id,"name=beta","cell_version=0.1","access=loopback-only"}}

func TestObserveAndExpiry(t *testing.T) {
	now:=time.Unix(100,0)
	table:=NewTable(testID(1))
	ips:=[]net.IP{net.ParseIP("192.168.1.7"),net.ParseIP("192.168.1.7"),net.ParseIP("127.0.0.1")}
	if table.Observe(txt(testID(1)),ips,8787,60,now) {t.Fatal("self accepted")}
	if !table.Observe(txt(testID(2)),ips,8788,60,now) {t.Fatal("peer rejected")}
	p:=table.Snapshot(now)
	if len(p)!=1 || p[0].Trust!="unverified" || len(p[0].Addresses)!=1 {t.Fatalf("bad snapshot: %+v",p)}
	p[0].Addresses[0]="mutated"
	if table.Snapshot(now)[0].Addresses[0]!="192.168.1.7" {t.Fatal("snapshot alias")}
	if !table.Observe(txt(testID(2)),[]net.IP{net.ParseIP("192.168.1.8")},8789,10,now.Add(time.Second)) {t.Fatal("refresh failed")}
	p=table.Snapshot(now.Add(2*time.Second))
	if len(p)!=1 || p[0].Port!=8789 || p[0].Addresses[0]!="192.168.1.8" {t.Fatal(p)}
	if len(table.Snapshot(now.Add(11*time.Second)))!=0 {t.Fatal("expired peer retained")}
}

func TestMalformedAndBounded(t *testing.T) {
	table:=NewTable(testID(0))
	now:=time.Now()
	ips:=[]net.IP{net.ParseIP("192.168.1.2")}
	for _,bad:=range [][]string{txt("invalid"),txt("sha256:"+strings.Repeat("Z",64)),append(txt(testID(2)),"agent_id="+testID(3)),{"agent_id="+testID(2),"name=x","cell_version=0.1","access=lan"}} {
		if table.Observe(bad,ips,8787,30,now) {t.Fatal("bad record accepted",bad)}
	}
	for i:=1;i<=maxPeers;i++ {if !table.Observe(txt(testID(i)),ips,8787,300,now) {t.Fatal("capacity",i)}}
	if table.Observe(txt(testID(maxPeers+1)),ips,8787,300,now) {t.Fatal("capacity exceeded")}
	if len(table.Snapshot(now.Add(maxAge)))!=0 {t.Fatal("maximum age not enforced")}
}
