package main

import (
	"context"
	"errors"
	"flag"
	"os"

	"github.com/agent-network-cell/agent-cell/internal/cognition"
)

func chatCommand(args []string) error {
	fs := flag.NewFlagSet("chat", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil { return err }
	if fs.NArg() != 0 { return errors.New("usage: agentcell chat") }
	c, err := cognition.New(cognition.Config{
		BaseURL: os.Getenv("AGENTCELL_API_BASE"),
		Model: os.Getenv("AGENTCELL_MODEL"),
		APIKey: os.Getenv("AGENTCELL_API_KEY"),
	})
	if err != nil { return err }
	defer c.Close()
	// Default OS interrupt handling exits even during a blocking terminal read.
	return cognition.Console(context.Background(), os.Stdin, os.Stdout, c.NewSession())
}
