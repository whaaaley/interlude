// Package reminders hands what saga says of a saga that stands still to the agent's session that owns it.
package reminders

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// ErrNobody says that no listener waits for the session.
var ErrNobody = errors.New("isn't listening")

// ErrLong says that the folder for caches lies too deep for a socket.
var ErrLong = errors.New("is too long for a socket, which takes 103 letters")

// The session's id names its socket, so it holds nothing that leads to another folder.
var plain = regexp.MustCompile(`^[A-Za-z0-9-]+$`)

func check(session string) error {
	if !plain.MatchString(session) {
		return fmt.Errorf("%q is no session's id", session)
	}
	return nil
}

// Send gives the text to the session's listener.
func Send(session, text string) error {
	if session == "" {
		return errors.New("SAGA_SESSION is empty, so no session owns this saga")
	}
	if err := check(session); err != nil {
		return err
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("no reminder is on standard input")
	}
	return send(session, text)
}

// Wait gives the reminder that comes for the session the hook's input names.
// It is empty once a newer listener takes over, or the agent that started this one is gone.
func Wait(input string) (string, error) {
	var hook struct {
		Session string `json:"session_id"`
	}
	if err := json.Unmarshal([]byte(input), &hook); err != nil {
		return "", fmt.Errorf("can't read session_id on standard input: %w", err)
	}
	if hook.Session == "" {
		return "", errors.New("standard input holds no session_id")
	}
	if err := check(hook.Session); err != nil {
		return "", err
	}
	return wait(hook.Session)
}
