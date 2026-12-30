package cli

import (
	"errors"
	"fmt"
	"io"

	"github.com/whaaaley/interlude/src/reminders"
)

const shorter = "give your account a folder for caches with a shorter path"

// remind gives the reminder saga hands its hook to the session that owns the saga.
func remind(stdin io.Reader) *failure {
	text, err := io.ReadAll(stdin)
	if err != nil {
		return &failure{"can't read the reminder: " + err.Error(), "let saga run it, as its hooks.remind"}
	}
	session := reminders.Session()
	err = reminders.Send(session, string(text))
	if errors.Is(err, reminders.ErrNobody) {
		return &failure{fmt.Sprintf("session %s %v", session, err), "open the session, and set interlude remind listen as its Stop hook"}
	}
	if errors.Is(err, reminders.ErrLong) {
		return &failure{err.Error(), shorter}
	}
	if err != nil {
		return &failure{err.Error(), "let saga run it, as its hooks.remind, for a saga a session owns"}
	}
	return nil
}

// listen waits for a reminder and exits 2 with its text alone, which wakes the session.
// Its own failures exit 1, since the session needn't wake for them.
func listen(stdin io.Reader, stderr io.Writer) int {
	input, err := io.ReadAll(stdin)
	text := ""
	if err == nil {
		text, err = reminders.Wait(string(input))
	}
	if errors.Is(err, reminders.ErrLong) {
		say(stderr, &failure{err.Error(), shorter})
		return 1
	}
	if err != nil {
		say(stderr, &failure{err.Error(), "let Claude Code run it, as a Stop hook with asyncRewake"})
		return 1
	}
	if text == "" {
		return 0
	}
	if _, err := io.WriteString(stderr, text); err != nil {
		return 1
	}
	return 2
}
