package reminders

import (
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"
)

// answers is how long the other side has to send or take a reminder.
const answers = 10 * time.Second

// looks is how often a listener looks whether the agent that started it still runs.
var looks = 10 * time.Minute

// Session is the one saga runs its hook for.
func Session() string { return os.Getenv("SAGA_SESSION") }

// socket is where a session's listener waits, in a folder that only this account can open.
func socket(session string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	folder := filepath.Join(cache, "interlude")
	return filepath.Join(folder, session), os.MkdirAll(folder, 0o700)
}

func send(session, text string) error {
	path, err := socket(session)
	if err != nil {
		return err
	}
	return give(path, text)
}

// give returns once the listener has closed, so its place is free.
func give(path, text string) error {
	listener, err := net.Dial("unix", path)
	if err != nil {
		return ErrNobody
	}
	defer listener.Close()
	if err := listener.SetDeadline(time.Now().Add(answers)); err != nil {
		return err
	}
	if _, err := io.WriteString(listener, text); err != nil {
		return err
	}
	if err := listener.(*net.UnixConn).CloseWrite(); err != nil {
		return err
	}
	_, err = io.Copy(io.Discard, listener)
	return err
}

func wait(session string) (string, error) {
	path, err := socket(session)
	if err != nil {
		return "", err
	}
	listener, err := listen(path)
	if err != nil {
		return "", err
	}
	defer listener.Close()
	started := os.Getppid()
	for {
		if err := listener.SetDeadline(time.Now().Add(looks)); err != nil {
			return "", err
		}
		sender, err := listener.AcceptUnix()
		if errors.Is(err, os.ErrDeadlineExceeded) {
			if runs(started) {
				continue
			}
			return "", nil
		}
		if err != nil {
			return "", err
		}
		text, err := take(sender, listener)
		if err == nil {
			return text, nil
		}
	}
}

// take reads what one sender says. It frees the socket before it lets the sender go, since a newer listener waits for that.
func take(sender *net.UnixConn, listener *net.UnixListener) (string, error) {
	defer sender.Close()
	if err := sender.SetDeadline(time.Now().Add(answers)); err != nil {
		return "", err
	}
	text, err := io.ReadAll(sender)
	if err != nil {
		return "", err
	}
	return string(text), listener.Close()
}

// listen takes the place of an older listener, which an empty message sends home, or of the socket a dead one left.
func listen(path string) (*net.UnixListener, error) {
	address := &net.UnixAddr{Name: path, Net: "unix"}
	listener, err := net.ListenUnix("unix", address)
	for range 5 {
		if err == nil {
			return listener, nil
		}
		if gone := give(path, ""); errors.Is(gone, ErrNobody) {
			// A socket nobody answers on may be gone by now, which is as good.
			_ = os.Remove(path)
		}
		listener, err = net.ListenUnix("unix", address)
	}
	return listener, err
}

// runs says whether the parent of the start is still there. Its child gets another one on Unix, and keeps the number on Windows.
func runs(parent int) bool {
	process, err := os.FindProcess(parent)
	if err != nil {
		return false
	}
	return os.Getppid() == parent && process.Release() == nil
}
