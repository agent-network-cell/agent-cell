package discovery

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/grandcat/zeroconf"
)

const Service = "_agentcell._tcp"
const Domain = "local."

// Start opts into public LAN metadata advertisement, not LAN task execution.
// The returned stop function cancels scanning and unregisters the announcement.
func Start(ctx context.Context, id,name string, port int, table *Table) (func(),error) {
	if !validID(id) || !validName(name) || port<1 || port>65535 {
		return nil,fmt.Errorf("invalid local discovery identity or port")
	}
	instance:="cell-"+id[7:55]
	server,err:=zeroconf.Register(instance,Service,Domain,port,[]string{
		"cell_version=0.1","agent_id="+id,"name="+name,"access=loopback-only",
	},nil)
	if err!=nil {return nil,fmt.Errorf("mDNS registration: %w",err)}
	return maintain(ctx,server,table),nil
}

// StartSecure advertises the actual bound address, not every host interface.
func StartSecure(ctx context.Context,id,name string,addr *net.TCPAddr,table *Table) (func(),error) {
	if addr==nil || !PrivateIPv4(addr.IP) || addr.Port<1 || addr.Port>65535 || !validID(id) || !validName(name) {
		return nil,fmt.Errorf("invalid secure discovery endpoint")
	}
	lan,err:=LANForIP(addr.IP)
	if err!=nil {return nil,err}
	instance:="cell-"+id[7:55]
	server,err:=zeroconf.RegisterProxy(instance,Service,"local",addr.Port,instance,[]string{addr.IP.String()},[]string{
		"cell_version=0.1","agent_id="+id,"name="+name,"access=mtls",
	},[]net.Interface{lan.Interface})
	if err!=nil {return nil,fmt.Errorf("secure mDNS registration: %w",err)}
	return maintain(ctx,server,table),nil
}

func maintain(ctx context.Context,server *zeroconf.Server,table *Table) func() {
	ctx,cancel:=context.WithCancel(ctx)
	done:=make(chan struct{})
	go func(){
		defer close(done)
		for ctx.Err()==nil {
			if err:=scan(ctx,table); err!=nil && ctx.Err()==nil {slog.Warn("mDNS scan failed","error",err)}
			select {
			case <-ctx.Done(): return
			case <-time.After(2*time.Second):
			}
		}
	}()
	return func(){cancel(); <-done; server.Shutdown()}
}

// New resolver for each window: the upstream resolver deduplicates entries
// for the lifetime of a browse. Periodic fresh windows allow TTL refresh.
func scan(parent context.Context, table *Table) error {
	ctx,cancel:=context.WithTimeout(parent,4*time.Second)
	defer cancel()
	r,err:=zeroconf.NewResolver(zeroconf.SelectIPTraffic(zeroconf.IPv4))
	if err!=nil {return err}
	entries:=make(chan *zeroconf.ServiceEntry,32)
	err=r.Browse(ctx,Service,Domain,entries)
	if err!=nil {cancel()}
	for entry:=range entries {
		if entry==nil || ctx.Err()!=nil {continue}
		ips:=append(append([]net.IP(nil),entry.AddrIPv4...),entry.AddrIPv6...)
		table.Observe(entry.Text,ips,entry.Port,entry.TTL,time.Now())
	}
	return err
}

// Scan takes one fresh bounded observation window. It does not dial peers.
func Scan(ctx context.Context,self string) ([]Peer,error) {
	table:=NewTable(self)
	if err:=scan(ctx,table);err!=nil {return nil,err}
	return table.Snapshot(time.Now()),nil
}
