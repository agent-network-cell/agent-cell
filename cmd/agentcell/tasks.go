package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/agent-network-cell/agent-cell/internal/identity"
	"github.com/agent-network-cell/agent-cell/internal/tasks"
)

func tasksCommand(args []string,defaultDir string)error{
	if len(args)==0{return errors.New("usage: agentcell tasks <submit|run|get|list|cancel>")}
	fs:=flag.NewFlagSet("tasks "+args[0],flag.ContinueOnError)
	dir:=fs.String("data",defaultDir,"local identity directory")
	var id,skill,after *string
	var timeout *time.Duration
	switch args[0]{
	case "submit":
		id=fs.String("id","","optional idempotency ID (32 lowercase hex characters)")
		skill=fs.String("skill","echo","native skill ID")
		timeout=fs.Duration("timeout",5*time.Second,"execution timeout, maximum 30s")
	case "run","get","cancel":
		id=fs.String("id","","task ID")
	case "list":
		after=fs.String("after","","optional lexical ID cursor")
	default:return errors.New("unknown tasks command")
	}
	if err:=fs.Parse(args[1:]);err!=nil{return err}
	if args[0]=="submit"{
		if fs.NArg()!=1{return errors.New("submit requires one text input")}
	}else if fs.NArg()!=0{return errors.New("unexpected positional arguments")}
	owner,err:=identity.Load(*dir)
	if err!=nil{return err}
	store:=tasks.Store{Dir:*dir,Owner:owner.ID}
	enc:=json.NewEncoder(os.Stdout)
	var task tasks.Task
	switch args[0]{
	case "submit":
		if *id==""{*id,err=tasks.NewID();if err!=nil{return err}}
		// Avoid accidentally persisting the currently configured API credential.
		if key:=os.Getenv("AGENTCELL_API_KEY");key!=""&&strings.Contains(fs.Arg(0),key){return errors.New("input contains configured API credential")}
		task,err=store.Submit(*id,*skill,fs.Arg(0),*timeout)
	case "run":
		ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt)
		defer stop()
		task,err=store.Run(ctx,*id)
	case "get":task,err=store.Get(*id)
	case "cancel":task,err=store.Cancel(*id)
	case "list":
		list,e:=store.List(*after);if e!=nil{return e};return enc.Encode(list)
	}
	if err!=nil{return err}
	return enc.Encode(task)
}
