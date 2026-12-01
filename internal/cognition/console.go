package cognition

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
	"time"
)

const consoleHelp = "/help: commands | /reset: clear context | /status: retained turns | /exit or /quit: exit"

// Console is a line-oriented, non-streaming local REPL. Commands are handled
// locally, never sent to the model. EOF exits normally. No history is persisted.
func Console(ctx context.Context, in io.Reader, out io.Writer, session *Session) error {
	if _, err := fmt.Fprintln(out, "Agent Cell Chat - local session; prompts and context are sent to the configured model API.\n"+consoleHelp); err != nil {
		return err
	}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), 64*1024)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := fmt.Fprint(out, "\nYou> "); err != nil {
			return err
		}
		if !scanner.Scan() {
			return scanner.Err()
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var status string
		switch line {
		case "/exit", "/quit":
			_, err := fmt.Fprintln(out, "Bye.")
			return err
		case "/help":
			status = consoleHelp
		case "/reset":
			session.Reset()
			status = "Context cleared."
		case "/status":
			status = fmt.Sprintf("Retained turns: %d / %d (RAM only)", session.Turns(), maxTurns)
		default:
			if strings.HasPrefix(line, "/") {
				status = "Unknown command. Use /help."
				break
			}
			call, cancel := context.WithTimeout(ctx, 35*time.Second)
			reply, err := session.Ask(call, line)
			cancel()
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				status = "Error: " + err.Error() + " (context unchanged)"
			} else {
				status = "Cell> " + reply
			}
		}
		if _, err := fmt.Fprintln(out, status); err != nil {
			return err
		}
	}
}
