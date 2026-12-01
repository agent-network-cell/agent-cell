package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/agent-network-cell/agent-cell/internal/a2aapi"
	"github.com/agent-network-cell/agent-cell/internal/discovery"
	"github.com/agent-network-cell/agent-cell/internal/identity"
	"github.com/agent-network-cell/agent-cell/internal/securetransport"
)

// Local hints are preferred. A failed authenticated card probe may fall back,
// but an actual task submission is never retried at another endpoint.
func resolveProvider(ctx context.Context,self,peer,skill string,cert tls.Certificate,store securetransport.Store)(string,string,error){
	attempts:=0
	seen:=map[string]bool{}
	probe:=func(peers []discovery.Peer)(string,string){
		for _,p:=range peers{
			if (peer!="" && p.ID!=peer)||p.ID==self||!store.AllowedSkill(p.ID,skill){continue}
			for _,target:=range discovery.SecureTargets(peers,p.ID,discovery.OnLink){
				k:=p.ID+"|"+target
				if seen[k]{continue}
				if ctx.Err()!=nil||attempts>=8{return "",""}
				seen[k]=true
				attempts++
				call,cancel:=context.WithTimeout(ctx,1500*time.Millisecond)
				card,err:=a2aapi.InspectSecure(call,target,p.ID,cert,store)
				cancel()
				if err!=nil||card==nil{continue}
				for _,s:=range card.Skills{if s.ID==skill{return p.ID,target}}
			}
		}
		return "",""
	}
	dir,err:=discovery.RegistryDir()
	if err==nil{
		local,e:=discovery.LocalPeers(dir,self,time.Now())
		if e==nil{
			if id,target:=probe(local);target!=""{return id,target,nil}
		}
	}
	lan,e:=discovery.Scan(ctx,self)
	if e!=nil{return "","",fmt.Errorf("mDNS scan failed; check doctor --scan or use --to: %w",e)}
	if id,target:=probe(lan);target!=""{return id,target,nil}
	return "","",errors.New("no authorized reachable provider; check both start logs, doctor --scan, peer ID and trust; use --to for manual fallback")
}

func scanStatus(ctx context.Context,self string,localOnly bool) discovery.Status{
	s:=discovery.Status{Peers:[]discovery.Peer{}}
	dir,err:=discovery.RegistryDir()
	if err==nil{
		s.LocalPeers,err=discovery.LocalPeers(dir,self,time.Now())
		s.LocalEnabled=err==nil
		s.Peers=append(s.Peers,s.LocalPeers...)
	}
	if err!=nil{s.LocalError=err.Error()}
	if !localOnly{
		lan,e:=discovery.Scan(ctx,self)
		if e!=nil{s.MDNSError=e.Error()}else{s.Enabled=true;s.Peers=append(s.Peers,lan...)}
	}
	return s
}

func doctorCommand(args []string,defaultDir string)error{
	fs:=flag.NewFlagSet("doctor",flag.ContinueOnError)
	dir:=fs.String("data",defaultDir,"local identity directory")
	from:=fs.String("from","","running local diagnostics HOST:PORT")
	scan:=fs.Bool("scan",false,"also perform a fresh mDNS scan")
	if err:=fs.Parse(args);err!=nil{return err}
	if fs.NArg()!=0{return errors.New("unexpected positional arguments")}
	report:=map[string]any{"interfaces":discovery.Interfaces(),"version":version,"data":*dir}
	id,err:=identity.Load(*dir)
	if err!=nil{report["identity_error"]=err.Error()}else{report["agent_id"]=id.ID}
	reg,e:=discovery.RegistryDir()
	if e!=nil{report["registry_error"]=e.Error()}else{report["registry_dir"]=reg}
	ctx,cancel:=context.WithTimeout(context.Background(),8*time.Second)
	defer cancel()
	report["scan"]=scanStatus(ctx,id.ID,!*scan)
	if *from!=""{
		s,e:=discovery.List(ctx,*from)
		if e!=nil{report["node_error"]=e.Error()}else{report["node"]=s}
	}
	return json.NewEncoder(os.Stdout).Encode(report)
}
