package discovery

import (
	"net"
	"testing"
	"time"
)

func TestClearOnNetworkChange(t *testing.T) {
	table:=NewTable(testID(1))
	if !table.Observe(txt(testID(2)),[]net.IP{net.ParseIP("192.168.1.3")},8787,30,time.Now()){t.Fatal("observe")}
	table.Clear()
	if got:=table.Snapshot(time.Now());len(got)!=0{t.Fatal(got)}
	if !table.Observe(txt(testID(2)),[]net.IP{net.ParseIP("192.168.2.3")},8788,30,time.Now()){t.Fatal("refresh")}
	got:=table.Snapshot(time.Now())
	if len(got)!=1 || got[0].Addresses[0]!="192.168.2.3"{t.Fatal(got)}
}
