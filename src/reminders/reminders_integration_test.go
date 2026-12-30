package reminders

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The test program stands in for the agent, which starts a listener and ends, and for that listener.
func TestMain(m *testing.M) {
	switch os.Getenv("ACTS_AS") {
	case "agent":
		listener := exec.Command(os.Args[0])
		listener.Env = append(os.Environ(), "ACTS_AS=listener")
		listener.Stdout = os.Stdout
		if err := listener.Start(); err != nil {
			fmt.Println(err)
		}
		time.Sleep(300 * time.Millisecond)
	case "listener":
		looks = 50 * time.Millisecond
		if long, err := time.ParseDuration(os.Getenv("LOOKS")); err == nil {
			looks = long
		}
		text, err := Wait(`{"session_id":"4f0c-a1"}`)
		fmt.Printf("ended with %q, %v", text, err)
	default:
		os.Exit(m.Run())
	}
}

// A closed session sends its listener nothing, so the listener looks for itself.
func TestAListenerEndsWithTheAgentThatStartedIt(t *testing.T) {
	ownCache(t)
	agent := exec.Command(os.Args[0])
	agent.Env = append(os.Environ(), "ACTS_AS=agent")
	out, err := agent.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := agent.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan string, 1)
	go func() {
		text, err := io.ReadAll(out)
		if err != nil {
			t.Error(err)
		}
		ended <- string(text)
	}()
	select {
	case got := <-ended:
		if got != `ended with "", <nil>` {
			t.Errorf("the listener %s", got)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the listener still waits")
	}
	if err := agent.Wait(); err != nil {
		t.Error(err)
	}
}

// ownCache gives a test a cache folder of its own, short enough for a socket.
func ownCache(t *testing.T) {
	home, err := os.MkdirTemp("", "i")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	for _, name := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(name, home)
	}
}

// Between the agent's end and the listener's next look, a reminder has nobody to wake.
func TestAListenerWhoseAgentIsGoneTakesNoReminder(t *testing.T) {
	ownCache(t)
	agent := exec.Command(os.Args[0])
	agent.Env = append(os.Environ(), "ACTS_AS=agent", "LOOKS=1h")
	out, err := agent.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := agent.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := agent.Process.Wait(); err != nil {
		t.Fatal(err)
	}
	if err := Send("4f0c-a1", "go on"); !errors.Is(err, ErrNobody) {
		t.Errorf("a reminder for a closed session gave %v", err)
	}
	text, err := io.ReadAll(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(text) != `ended with "", <nil>` {
		t.Errorf("the listener %s", text)
	}
}

// The session can also close while its listener still reads.
func TestAReminderThatOutlastsItsSessionIsNotTaken(t *testing.T) {
	ownCache(t)
	agent := exec.Command(os.Args[0])
	agent.Env = append(os.Environ(), "ACTS_AS=agent", "LOOKS=1h")
	if err := agent.Start(); err != nil {
		t.Fatal(err)
	}
	path, err := socket("4f0c-a1")
	if err != nil {
		t.Fatal(err)
	}
	sender, err := net.Dial("unix", path)
	for end := time.Now().Add(5 * time.Second); err != nil && time.Now().Before(end); sender, err = net.Dial("unix", path) {
		time.Sleep(5 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer sender.Close()
	if _, err := io.WriteString(sender, "go "); err != nil {
		t.Fatal(err)
	}
	if err := agent.Wait(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(sender, "on"); err != nil {
		t.Fatal(err)
	}
	if err := sender.(*net.UnixConn).CloseWrite(); err != nil {
		t.Fatal(err)
	}
	if answer, err := io.ReadAll(sender); err != nil || len(answer) != 0 {
		t.Errorf("the listener answers %q, %v", answer, err)
	}
}

// The name a socket is made under counts too, where the session's own is shorter.
func TestAPathTooLongForTheFirstNameIsNamed(t *testing.T) {
	ownCache(t)
	path, err := socket("a")
	if err != nil {
		t.Fatal(err)
	}
	deeper := filepath.Join(os.Getenv("HOME"), strings.Repeat("d", longest-len(path)-1))
	for _, name := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(name, deeper)
	}
	if err := Send("a", "go on"); !errors.Is(err, ErrLong) {
		t.Errorf("Send gave %v", err)
	}
}

func TestAPathTooLongForASocketIsNamed(t *testing.T) {
	ownCache(t)
	long := filepath.Join(os.Getenv("HOME"), strings.Repeat("deep", 30))
	for _, name := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(name, long)
	}
	if err := Send("4f0c-a1", "go on"); !errors.Is(err, ErrLong) {
		t.Errorf("Send gave %v", err)
	}
	if _, err := Wait(`{"session_id":"4f0c-a1"}`); !errors.Is(err, ErrLong) {
		t.Errorf("Wait gave %v", err)
	}
}

// Two hooks that both find a dead listener's socket leave one that is reached, and none that waits for nothing.
func TestListenersThatStartTogetherLeaveOneThatIsReached(t *testing.T) {
	ownCache(t)
	before := looks
	looks = 20 * time.Millisecond
	t.Cleanup(func() { looks = before })
	for round := range 100 {
		session := fmt.Sprintf("s-%d", round)
		path, err := socket(session)
		if err != nil {
			t.Fatal(err)
		}
		dead, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
		if err != nil {
			t.Fatal(err)
		}
		dead.SetUnlinkOnClose(false)
		if err := dead.Close(); err != nil {
			t.Fatal(err)
		}
		ended := make(chan string, 2)
		for range 2 {
			go func() {
				text, err := wait(session)
				if err != nil {
					text = err.Error()
				}
				ended <- text
			}()
		}
		sent := errors.New("not sent")
		for end := time.Now().Add(5 * time.Second); sent != nil && time.Now().Before(end); {
			time.Sleep(5 * time.Millisecond)
			sent = send(session, "go on")
		}
		if sent != nil {
			t.Fatalf("round %d: %v", round, sent)
		}
		got, left := "", 2
		// Windows lets a sender that stands behind another one wait until its time is over.
		for end := time.Now().Add(3 * answers); left > 0; {
			select {
			case text := <-ended:
				got += text
				left--
			case <-time.After(5 * time.Millisecond):
				// The other one goes home, as when the next hook starts.
				sent = send(session, "")
			}
			if time.Now().After(end) {
				t.Fatalf("round %d: a listener waits where nothing reaches it: %v", round, sent)
			}
		}
		if got != "go on" {
			t.Fatalf("round %d: the listeners ended with %q", round, got)
		}
	}
}
