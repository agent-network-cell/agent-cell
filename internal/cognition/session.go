package cognition

import "context"

const maxTurns = 12
const historyBytes = 48 * 1024

// Session retains completed pairs in RAM only. It is owned by a single console
// goroutine; callers must not use a Session concurrently.
type Session struct {
	client *Client
	history []message
}

func (c *Client) NewSession() *Session { return &Session{client: c} }
func (s *Session) Reset() { s.history = nil }
func (s *Session) Turns() int { return len(s.history) / 2 }

func prune(history []message, pairs, budget int) []message {
	size := 0
	for _, m := range history {
		size += len(m.Content)
	}
	for len(history) > 0 && (len(history)/2 > pairs || size > budget) {
		size -= len(history[0].Content) + len(history[1].Content)
		history = history[2:]
	}
	return history
}

// Ask commits a whole turn only after a successful, validated response.
// Old complete turns are dropped rather than splitting a user/assistant pair.
func (s *Session) Ask(ctx context.Context, input string) (string, error) {
	if err := s.client.validateInput(input); err != nil {
		return "", err
	}
	history := prune(s.history, maxTurns, historyBytes-len(input))
	messages := make([]message, 0, len(history)+2)
	messages = append(messages, message{"system", systemPrompt})
	messages = append(messages, history...)
	messages = append(messages, message{"user", input})
	reply, err := s.client.complete(ctx, messages)
	if err != nil {
		return "", err
	}
	if err = ctx.Err(); err != nil {
		return "", err
	}
	next := append(append([]message(nil), history...), message{"user", input}, message{"assistant", reply})
	s.history = append([]message(nil), prune(next, maxTurns, historyBytes)...)
	return reply, nil
}
