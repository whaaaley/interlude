package reminders

import (
	"fmt"
	"io"
	"os"
	"os/exec"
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
		text, err := Wait(`{"session_id":"4f0c-a1"}`)
		fmt.Printf("ended with %q, %v", text, err)
	default:
		os.Exit(m.Run())
	}
}

// A closed session sends its listener nothing, so the listener looks for itself.
func TestAListenerEndsWithTheAgentThatStartedIt(t *testing.T) {
	home := t.TempDir()
	agent := exec.Command(os.Args[0])
	agent.Env = append(os.Environ(), "ACTS_AS=agent", "HOME="+home, "XDG_CACHE_HOME="+home, "LocalAppData="+home)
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
