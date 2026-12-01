package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/agent-network-cell/agent-cell/internal/a2aapi"

	"github.com/agent-network-cell/agent-cell/internal/identity"
	"github.com/agent-network-cell/agent-cell/internal/node"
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
		return errors.New("usage: agentcell <init|info|start|send|version> [flags]")
	}
	if args[0] == "version" {
		if len(args) != 1 {
			return errors.New("version takes no arguments")
		}
		fmt.Println(version)
		return nil
	}
	if args[0] == "send" {
		fs := flag.NewFlagSet("send", flag.ContinueOnError)
		to := fs.String("to", "", "explicit loopback Agent base URL")
		if err := fs.Parse(args[1:]); err != nil { return err }
		if fs.NArg() != 1 { return errors.New("usage: agentcell send --to http://127.0.0.1:8787 MESSAGE") }
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		reply, err := a2aapi.Send(ctx, *to, fs.Arg(0))
		if err != nil {return err}
		fmt.Println(reply)
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	dir := fs.String("data", filepath.Join(home, ".agentcell"), "agent data directory")
	var name, listen *string
	switch args[0] {
	case "init":
		name = fs.String("name", "", "agent name")
	case "start":
		listen = fs.String("listen", "127.0.0.1:8787", "loopback A2A and diagnostics address")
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
	return node.Serve(ctx, l, id)
}
