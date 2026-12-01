package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"
	"unicode"

	"github.com/agent-network-cell/agent-cell/internal/cognition"
)

// Model output is data, never an executable command or permission grant.
func thinkCommand(args []string) error {
	fs := flag.NewFlagSet("think", flag.ContinueOnError)
	stdin := fs.Bool("stdin", false, "read prompt from stdin instead of an argument")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var prompt string
	if *stdin && fs.NArg() == 0 {
		b, err := io.ReadAll(io.LimitReader(os.Stdin, 8193))
		if err != nil {
			return err
		}
		prompt = string(b)
	} else if !*stdin && fs.NArg() == 1 {
		prompt = fs.Arg(0)
	} else {
		return errors.New("usage: agentcell think [--stdin | PROMPT]")
	}
	c, err := cognition.New(cognition.Config{
		BaseURL: os.Getenv("AGENTCELL_API_BASE"),
		Model:   os.Getenv("AGENTCELL_MODEL"),
		APIKey:  os.Getenv("AGENTCELL_API_KEY"),
	})
	if err != nil {
		return err
	}
	defer c.Close()
	root, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(root, 35*time.Second)
	defer cancel()
	reply, err := c.Think(ctx, prompt)
	if err != nil {
		return err
	}
	// Prevent terminal escape/control sequence injection by model output.
	for _, r := range reply {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return errors.New("model response contained terminal control characters")
		}
	}
	fmt.Println(reply)
	return nil
}
