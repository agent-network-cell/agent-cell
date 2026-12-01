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
)

const version = "0.1.0-dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "agentcell:", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: agentcell <init|info|start|send|peers|trust|version> [flags]")
	}
	if args[0] == "version" {
		if len(args) != 1 {
			return errors.New("version takes no arguments")
		}
		fmt.Println(version)
		return nil
	}
	if args[0] == "trust" {
		return trustCommand(args[1:])
	}
	if args[0] == "send" {
		fs := flag.NewFlagSet("send", flag.ContinueOnError)
		to := fs.String("to", "", "loopback HTTP or private IPv4 HTTPS base URL")
		peer := fs.String("peer", "", "verified target fingerprint (required for HTTPS)")
		data := fs.String("data", "", "local identity directory (required for HTTPS)")
		if err := fs.Parse(args[1:]); err != nil { return err }
		if fs.NArg() != 1 { return errors.New("usage: agentcell send --to http://127.0.0.1:8787 MESSAGE") }
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var reply string
		var err error
		if strings.HasPrefix(*to, "https://") {
			if *data == "" || *peer == "" {
				return errors.New("HTTPS send requires --data and --peer")
			}
			key, e := identity.LoadKey(*data)
			if e != nil { return e }
			cert, e := securetransport.Certificate(key)
			if e != nil { return e }
			reply, err = a2aapi.SendSecure(ctx, *to, fs.Arg(0), *peer, cert, securetransport.Store{Dir: *data})
		} else {
			if *peer != "" || *data != "" { return errors.New("--peer and --data require HTTPS") }
			reply, err = a2aapi.Send(ctx, *to, fs.Arg(0))
		}
		if err != nil {return err}
		fmt.Println(reply)
		return nil
	}
	if args[0]=="peers" {
		fs:=flag.NewFlagSet("peers",flag.ContinueOnError)
		from:=fs.String("from","127.0.0.1:8787","local node address")
		if err:=fs.Parse(args[1:]); err!=nil {return err}
		if fs.NArg()!=0 {return errors.New("usage: agentcell peers --from 127.0.0.1:8787")}
		ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second)
		defer cancel()
		status,err:=discovery.List(ctx,*from)
		if err!=nil {return err}
		return json.NewEncoder(os.Stdout).Encode(status)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	dir := fs.String("data", filepath.Join(home, ".agentcell"), "agent data directory")
	var name, listen, secureListen *string
	var discover *bool
	switch args[0] {
	case "init":
		name = fs.String("name", "", "agent name")
	case "start":
		listen = fs.String("listen", "127.0.0.1:8787", "loopback A2A and diagnostics address")
		discover=fs.Bool("discover",false,"advertise public identity metadata over mDNS")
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
	id, err := identity.Load(*dir)
	if err != nil {
		return err
	}
	if listen == nil {
		return json.NewEncoder(os.Stdout).Encode(id)
	}
	l, err := node.Listen(*listen)
	if err != nil {
		return err
	}
	defer l.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	fmt.Fprintf(os.Stderr, "%s (%s) ready at http://%s (local A2A Echo and diagnostics only)\n", id.Name, id.ID, l.Addr())
	if *secureListen == "" {
		return node.ServeWithDiscovery(ctx, l, id, *discover)
	}
	if err := securetransport.Address(*secureListen, true); err != nil { return err }
	key, err := identity.LoadKey(*dir)
	if err != nil { return err }
	cert, err := securetransport.Certificate(key)
	if err != nil { return err }
	secure, err := net.Listen("tcp4", *secureListen)
	if err != nil { return err }
	defer secure.Close()
	fmt.Fprintf(os.Stderr, "%s mTLS Echo at https://%s (explicit pairing required)\n", id.Name, secure.Addr())
	return serveBoth(ctx, l, secure, id, *discover, cert, securetransport.Store{Dir: *dir})
}

func serveBoth(ctx context.Context, local, secure net.Listener, id identity.Public, discover bool, cert tls.Certificate, store securetransport.Store) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 2)
	go func() { done <- node.ServeWithDiscovery(ctx, local, id, discover) }()
	go func() { done <- a2aapi.ServeSecure(ctx, secure, id.Name, version, cert, store) }()
	first := <-done
	cancel()
	return errors.Join(first, <-done)
}

func trustCommand(args []string) error {
	if len(args) == 0 { return errors.New("usage: agentcell trust <add|revoke|list> --data DIR [--peer FINGERPRINT]") }
	fs := flag.NewFlagSet("trust "+args[0], flag.ContinueOnError)
	dir := fs.String("data", "", "existing local identity directory")
	peer := fs.String("peer", "", "out-of-band verified peer fingerprint")
	if err := fs.Parse(args[1:]); err != nil { return err }
	if fs.NArg() != 0 || *dir == "" { return errors.New("trust requires --data and no positional arguments") }
	id, err := identity.Load(*dir)
	if err != nil { return err }
	store := securetransport.Store{Dir: *dir}
	switch args[0] {
	case "add":
		if *peer == id.ID { return errors.New("cannot pair with self") }
		if err := store.Allow(*peer); err != nil { return err }
		fmt.Println("Echo allowed for", *peer)
	case "revoke":
		if err := store.Revoke(*peer); err != nil { return err }
		fmt.Println("Echo revoked for", *peer)
	case "list":
		if *peer != "" { return errors.New("list does not take --peer") }
		ids, err := store.List()
		if err != nil { return err }
		return json.NewEncoder(os.Stdout).Encode(ids)
	default:
		return errors.New("unknown trust command")
	}
	return nil
}
