package reminders

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
)

const (
	// answers is how long the other side has to send or take a reminder.
	answers = 10 * time.Second

	// longest is how many letters every system takes as a socket's path.
	longest = 103

	// refused is what Windows says where nobody listens. The syscall package has no name for it.
	refused = syscall.Errno(10061)

	taken = "taken"
)

// looks is how often a listener looks whether it is still the one a reminder reaches.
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
	path := filepath.Join(folder, session)
	if len(filepath.Join(folder, first(0))) > longest || len(path) > longest {
		return "", fmt.Errorf("%s %w", path, ErrLong)
	}
	return path, os.MkdirAll(folder, 0o700)
}

// first is the name a socket is made under, before it moves to the session's. No session's id holds a dot.
func first(number int) string { return fmt.Sprintf(".%04s", strconv.FormatInt(int64(number), 36)) }

func send(session, text string) error {
	path, err := socket(session)
	if err != nil {
		return err
	}
	return give(path, text)
}

// give returns once the listener says that it took the text.
func give(path, text string) error {
	listener, err := net.Dial("unix", path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, refused) {
		return ErrNobody
	}
	if err != nil {
		return err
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
	answer, err := io.ReadAll(listener)
	if err == nil && string(answer) != taken {
		return ErrNobody
	}
	return err
}

func wait(session string) (string, error) {
	runs := watch()
	path, err := socket(session)
	if err != nil {
		return "", err
	}
	// An older listener goes home at an empty message. One that doesn't answer sees for itself that its place is taken.
	_ = give(path, "")
	listener, own, err := listen(path)
	if err != nil {
		return "", err
	}
	defer listener.Close()
	for {
		if err := listener.SetDeadline(time.Now().Add(looks)); err != nil {
			return "", err
		}
		sender, err := listener.AcceptUnix()
		if err != nil && !errors.Is(err, os.ErrDeadlineExceeded) {
			return "", err
		}
		if sender != nil {
			if text, err := take(sender, runs); err == nil {
				return text, nil
			}
		}
		if !runs() || !holds(path, own) {
			return "", nil
		}
	}
}

// holds says whether the path still leads to the listener's own socket.
func holds(path string, own fs.FileInfo) bool {
	now, err := os.Lstat(path)
	return err == nil && os.SameFile(own, now)
}

// take reads what one sender says, and answers only while the session is there to wake.
func take(sender *net.UnixConn, runs func() bool) (string, error) {
	defer sender.Close()
	if err := sender.SetDeadline(time.Now().Add(answers)); err != nil {
		return "", err
	}
	text, err := io.ReadAll(sender)
	if err != nil {
		return "", err
	}
	if !runs() {
		return "", ErrNobody
	}
	_, err = io.WriteString(sender, taken)
	return string(text), err
}

// listen opens a socket under a name of its own and moves it to the path in one step.
// So whoever comes last is reached, however many start together, and nobody removes another one's socket.
func listen(path string) (*net.UnixListener, fs.FileInfo, error) {
	mine := filepath.Join(filepath.Dir(path), first(rand.Intn(36*36*36*36)))
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: mine, Net: "unix"})
	if err != nil {
		return nil, nil, err
	}
	listener.SetUnlinkOnClose(false)
	own, err := os.Lstat(mine)
	if err == nil {
		err = move(mine, path)
	}
	if err != nil {
		return nil, nil, errors.Join(err, listener.Close(), os.Remove(mine))
	}
	return listener, own, nil
}

// move tries for a second, since Windows refuses it while somebody else has the socket at the path open.
func move(mine, path string) error {
	err := os.Rename(mine, path)
	for end := time.Now().Add(time.Second); err != nil && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
		err = os.Rename(mine, path)
	}
	return err
}

// watch gives the check whether the agent that started this program still runs.
// On Unix the program gets another parent once that one ends. On Windows it keeps the number, and the end can be waited for.
func watch() func() bool {
	parent := os.Getppid()
	var gone atomic.Bool
	process, err := os.FindProcess(parent)
	if err != nil {
		return func() bool { return false }
	}
	go func() {
		_, err := process.Wait()
		gone.Store(err == nil)
	}()
	return func() bool { return !gone.Load() && os.Getppid() == parent }
}
