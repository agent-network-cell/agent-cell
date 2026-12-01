package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/agent-network-cell/agent-cell/internal/a2aapi"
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
	ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
	defer cancel()
	peer,target,err:=resolveProvider(ctx,id.ID,"",*skill,cert,store)
	if err!=nil{return err}
	fmt.Fprintln(os.Stderr,"Selected provider:",peer)
	out,err:=a2aapi.SendSecureSkill(ctx,target,fs.Arg(0),peer,*skill,cert,store)
	if err!=nil{return err}
	fmt.Println(out)
	return nil
}
