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
	return func(){cancel(); <-done; server.Shutdown()},nil
}

// New resolver for each window: the upstream resolver deduplicates entries
// for the lifetime of a browse. Periodic fresh windows allow TTL refresh.
func scan(parent context.Context, table *Table) error {
	ctx,cancel:=context.WithTimeout(parent,4*time.Second)
	defer cancel()
	r,err:=zeroconf.NewResolver(nil)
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
