package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"strings"
	"crypto/tls"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/agent-network-cell/agent-cell/internal/a2aapi"

	"github.com/agent-network-cell/agent-cell/internal/identity"
	"github.com/agent-network-cell/agent-cell/internal/discovery"
	"github.com/agent-network-cell/agent-cell/internal/node"
	"github.com/agent-network-cell/agent-cell/internal/securetransport"
	"github.com/agent-network-cell/agent-cell/internal/skills"
)

const version = "0.1.0-local-preview"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "agentcell:", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: agentcell <init|info|start|send|call|skills|peers|trust|think|chat|tasks|doctor|interfaces|version> [flags]")
	}
	if args[0] == "chat" {
		return chatCommand(args[1:])
	}
	if args[0] == "think" {
		return thinkCommand(args[1:])
	}
	if args[0] == "version" {
		if len(args) != 1 {
			return errors.New("version takes no arguments")
		}
		fmt.Println(version)
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {return err}
	defaultDir := filepath.Join(home,".agentcell")
	if args[0]=="doctor"{return doctorCommand(args[1:],defaultDir)}
	if args[0]=="interfaces"{if len(args)!=1{return errors.New("interfaces takes no arguments")};return json.NewEncoder(os.Stdout).Encode(discovery.Interfaces())}
	if args[0]=="tasks"{return tasksCommand(args[1:],defaultDir)}
	if args[0] == "trust" {
		return trustCommand(args[1:])
	}
	if args[0]=="skills" {
		if len(args)!=1{return errors.New("skills takes no arguments")}
		return json.NewEncoder(os.Stdout).Encode(skills.List())
	}
	if args[0]=="call"{return callCommand(args[1:],defaultDir)}
	if args[0] == "send" {
		fs := flag.NewFlagSet("send", flag.ContinueOnError)
		to := fs.String("to", "", "loopback HTTP or private IPv4 HTTPS base URL")
		peer := fs.String("peer", "", "verified target fingerprint (required for HTTPS)")
		skill:=fs.String("skill","echo","native skill ID")
		data := fs.String("data", "", "local identity directory (required for HTTPS)")
		if err := fs.Parse(args[1:]); err != nil { return err }
		if !skills.Valid(*skill){return errors.New("unknown skill")}
		if fs.NArg() != 1 { return errors.New("usage: agentcell send --peer FINGERPRINT [--data DIR] MESSAGE") }
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		var reply string
		var err error
		if *to=="" || strings.HasPrefix(*to, "https://") {
			if *peer == "" {return errors.New("secure send requires --peer")}
			if *data=="" {*data=defaultDir}
			store:=securetransport.Store{Dir:*data}
			if !store.AllowedSkill(*peer,*skill) {return errors.New("peer skill has no local permission")}
			key, e := identity.LoadKey(*data)
			if e != nil { return e }
			cert, e := securetransport.Certificate(key)
			if e != nil { return e }
			if *to==""{
				id,e:=identity.Load(*data)
				if e!=nil{return e}
				_,target,e:=resolveProvider(ctx,id.ID,*peer,*skill,cert,store)
				if e!=nil{return e}
				*to=target
			}
			reply, err = a2aapi.SendSecureSkill(ctx, *to, fs.Arg(0), *peer,*skill, cert, store)
		} else {
			if *peer != "" || *data != "" || *skill!="echo" { return errors.New("explicit peer, data or non-Echo skill requires HTTPS") }
			reply, err = a2aapi.Send(ctx, *to, fs.Arg(0))
		}
		if err != nil {return err}
		fmt.Println(reply)
		return nil
	}
	if args[0]=="peers" {
		fs:=flag.NewFlagSet("peers",flag.ContinueOnError)
		from:=fs.String("from","","optional running node loopback address")
		localOnly:=fs.Bool("local",false,"scan same-user local records only")
		data:=fs.String("data",defaultDir,"local identity directory")
		if err:=fs.Parse(args[1:]); err!=nil {return err}
		if fs.NArg()!=0 {return errors.New("usage: agentcell peers --from 127.0.0.1:8787")}
		ctx,cancel:=context.WithTimeout(context.Background(),6*time.Second)
		defer cancel()
		if *from!="" && *localOnly{return errors.New("--local conflicts with --from")}
		if *from=="" {
			id,err:=identity.Load(*data)
			if err!=nil && !errors.Is(err,os.ErrNotExist) {return err}
			return json.NewEncoder(os.Stdout).Encode(scanStatus(ctx,id.ID,*localOnly))
		}
		status,err:=discovery.List(ctx,*from)
		if err!=nil {return err}
		return json.NewEncoder(os.Stdout).Encode(status)
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	dir := fs.String("data", defaultDir, "agent data directory")
	var name, listen, secureListen *string
	var discover, offline, localOnly *bool
	var startName *string
	switch args[0] {
	case "init":
		name = fs.String("name", "", "agent name")
	case "start":
		listen = fs.String("listen", "127.0.0.1:0", "loopback diagnostics address (automatic port by default)")
		startName=fs.String("name","cell","display name for first start only")
		offline=fs.Bool("offline",false,"disable discovery and secure listening")
		localOnly=fs.Bool("local-only",false,"same-user loopback discovery and mTLS only")
		discover=fs.Bool("discover",true,"advertise identity metadata and secure endpoint over mDNS")
		secureListen = fs.String("secure-listen", "", "optional mTLS Echo listener (explicit private IPv4:port)")
	case "info":
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if name != nil {
		id, err := identity.Init(*dir, *name)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(id)
	}
	var id identity.Public
	if listen!=nil {id,err=identity.Ensure(*dir,*startName)} else {id,err=identity.Load(*dir)}
	if err!=nil {return err}
	if listen == nil {
		return json.NewEncoder(os.Stdout).Encode(id)
	}
	if *localOnly && (*offline || !*discover || *secureListen!=""){return errors.New("--local-only conflicts with --offline, --discover=false or --secure-listen")}
	l, err := node.Listen(*listen)
	if err != nil {
		return err
	}
	defer l.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	fmt.Fprintf(os.Stderr, "%s (%s) ready at http://%s (local A2A Echo and diagnostics only)\n", id.Name, id.ID, l.Addr())
	if *offline {
		if *secureListen!="" {return errors.New("--offline conflicts with --secure-listen")}
		return node.ServeWithDiscovery(ctx,l,id,false)
	}
	if *secureListen=="" && *discover {
		key,e:=identity.LoadKey(*dir)
		if e!=nil {return e}
		return node.ServeHost(ctx,l,id,key,securetransport.Store{Dir:*dir},*localOnly)
	}
	if *secureListen=="" {return node.ServeWithDiscovery(ctx,l,id,false)}
	if err := securetransport.Address(*secureListen, true); err != nil { return err }
	key, err := identity.LoadKey(*dir)
	if err != nil { return err }
	cert, err := securetransport.Certificate(key)
	if err != nil { return err }
	secure, err := net.Listen("tcp4", *secureListen)
	if err != nil { return err }
	defer secure.Close()
	fmt.Fprintf(os.Stderr, "%s mTLS Echo at https://%s (explicit pairing required)\n", id.Name, secure.Addr())
	if *discover {
		addr:=secure.Addr().(*net.TCPAddr)
		if _,e:=discovery.LANForIP(addr.IP);e!=nil {
			fmt.Fprintln(os.Stderr,"mDNS disabled for selected secure address:",e)
			*discover=false
		}
	}
	return serveBoth(ctx, l, secure, id, *discover, cert, securetransport.Store{Dir: *dir})
}

func serveBoth(ctx context.Context, local, secure net.Listener, id identity.Public, discover bool, cert tls.Certificate, store securetransport.Store) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 2)
	go func() { done <- node.ServeWithEndpoint(ctx, local, id, discover, secure.Addr().(*net.TCPAddr)) }()
	go func() { done <- a2aapi.ServeSecure(ctx, secure, id.Name, version, cert, store) }()
	first := <-done
	cancel()
	return errors.Join(first, <-done)
}

func trustCommand(args []string) error {
	if len(args) == 0 { return errors.New("usage: agentcell trust <add|revoke|list|grant-skill|revoke-skill> --data DIR [--peer FINGERPRINT]") }
	fs := flag.NewFlagSet("trust "+args[0], flag.ContinueOnError)
	dir := fs.String("data", "", "existing local identity directory")
	peer := fs.String("peer", "", "out-of-band verified peer fingerprint")
	skill:=fs.String("skill","","extra native skill ID")
	if err := fs.Parse(args[1:]); err != nil { return err }
	if fs.NArg() != 0 || *dir == "" { return errors.New("trust requires --data and no positional arguments") }
	id, err := identity.Load(*dir)
	if err != nil { return err }
	store := securetransport.Store{Dir: *dir}
	switch args[0] {
	case "grant-skill":
		return store.GrantSkill(*peer,*skill)
	case "revoke-skill":
		return store.RevokeSkill(*peer,*skill)
	case "add":
		if *skill!=""{return errors.New("use grant-skill for extra permissions")}
		if *peer == id.ID { return errors.New("cannot pair with self") }
		if err := store.Allow(*peer); err != nil { return err }
		fmt.Println("Echo allowed for", *peer)
	case "revoke":
		if *skill!=""{return errors.New("use revoke-skill for extra permissions")}
		if err := store.Revoke(*peer); err != nil { return err }
		fmt.Println("Echo revoked for", *peer)
	case "list":
		if *peer != "" { return errors.New("list does not take --peer") }
		ids, err := store.List()
		if err != nil { return err }
		if *skill!=""{
			if !skills.Valid(*skill){return errors.New("unknown skill")}
			filtered:=make([]string,0)
			for _,p:=range ids{if store.AllowedSkill(p,*skill){filtered=append(filtered,p)}}
			ids=filtered
		}
		return json.NewEncoder(os.Stdout).Encode(ids)
	default:
		return errors.New("unknown trust command")
	}
	return nil
}
