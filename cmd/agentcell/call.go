package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/agent-network-cell/agent-cell/internal/a2aapi"
	"github.com/agent-network-cell/agent-cell/internal/discovery"
	"github.com/agent-network-cell/agent-cell/internal/identity"
	"github.com/agent-network-cell/agent-cell/internal/securetransport"
	"github.com/agent-network-cell/agent-cell/internal/skills"
)

// call selects a locally authorized, authenticated capability provider. Selection
// only reads cards; after choosing a provider it submits exactly one RPC.
func callCommand(args []string,defaultDir string)error{
	fs:=flag.NewFlagSet("call",flag.ContinueOnError)
	dir:=fs.String("data",defaultDir,"local identity directory")
	skill:=fs.String("skill","","required native skill ID")
	if err:=fs.Parse(args);err!=nil{return err}
	if fs.NArg()!=1 || !skills.Valid(*skill){return errors.New("usage: agentcell call --skill SKILL [--data DIR] TEXT")}
	if len(fs.Arg(0))==0 || len(fs.Arg(0))>skills.MaxText{return errors.New("invalid input size")}
	id,err:=identity.Load(*dir)
	if err!=nil{return err}
	key,err:=identity.LoadKey(*dir)
	if err!=nil{return err}
	cert,err:=securetransport.Certificate(key)
	if err!=nil{return err}
	store:=securetransport.Store{Dir:*dir}
	ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second)
	defer cancel()
	peers,err:=discovery.Scan(ctx,id.ID)
	if err!=nil{return err}
	attempts:=0
	for _,peer:=range peers{
		if peer.ID==id.ID || !store.AllowedSkill(peer.ID,*skill){continue}
		for _,target:=range discovery.SecureTargets(peers,peer.ID,discovery.OnLink){
			if ctx.Err()!=nil || attempts>=8{return errors.New("capability lookup budget exhausted")}
			attempts++
			probe,stop:=context.WithTimeout(ctx,2*time.Second)
			card,e:=a2aapi.InspectSecure(probe,target,peer.ID,cert,store)
			stop()
			if e!=nil || card==nil{continue}
			for _,s:=range card.Skills{
				if s.ID!=*skill{continue}
				fmt.Fprintln(os.Stderr,"Selected provider:",peer.ID)
				out,e:=a2aapi.SendSecureSkill(ctx,target,fs.Arg(0),peer.ID,*skill,cert,store)
				if e!=nil{return e}
				fmt.Println(out)
				return nil
			}
		}
	}
	return errors.New("no authorized discovered provider advertising requested skill")
}
