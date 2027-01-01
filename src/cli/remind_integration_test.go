package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

var noInput = strings.NewReader("")

const waiting = `{"session_id":"4f0c-a1","hook_event_name":"Stop"}`

// ended is how a run of interlude went.
type ended struct {
	code         int
	out, problem string
}

func interlude(stdin string, args ...string) ended {
	var out, problem bytes.Buffer
	code := Run(args, strings.NewReader(stdin), &out, &problem)
	return ended{code, out.String(), problem.String()}
}

// listening starts a listener for the session 4f0c-a1, whose end the channel holds.
func listening() <-chan ended {
	done := make(chan ended, 1)
	go func() { done <- interlude(waiting, "remind", "listen") }()
	return done
}

// arrives sends a reminder until somebody listens.
func arrives(t *testing.T, text string) {
	t.Helper()
	var sent ended
	for range 500 {
		if sent = interlude(text, "remind"); sent.code == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if sent != (ended{}) {
		t.Fatalf("the reminder isn't delivered: %+v", sent)
	}
}

func end(t *testing.T, listener <-chan ended) ended {
	t.Helper()
	select {
	case got := <-listener:
		return got
	case <-time.After(10 * time.Second):
		t.Fatal("the listener still waits")
		return ended{}
	}
}

// Claude Code wakes the session when its hook exits 2, with what the hook said on stderr.
func TestRemindWakesTheSessionWithTheTextAlone(t *testing.T) {
	setUp(t, "")
	t.Setenv("SAGA_SESSION", "4f0c-a1")
	text := "Shop has not moved for 61 minutes\n\nnext: fix what failed\n"

	for range 2 {
		listener := listening()
		arrives(t, text)
		if got := end(t, listener); got != (ended{2, "", text}) {
			t.Errorf("the listener ends with %+v", got)
		}
	}
}

// Each turn that ends starts a listener, so the one of the turn before goes home without a word.
func TestRemindKeepsOneListenerForASession(t *testing.T) {
	setUp(t, "")
	t.Setenv("SAGA_SESSION", "4f0c-a1")
	first := listening()
	appears(t)
	second := listening()

	if got := end(t, first); got != (ended{}) {
		t.Errorf("the first listener ends with %+v", got)
	}
	arrives(t, "Shop stands still")
	if got := end(t, second); got != (ended{2, "", "Shop stands still"}) {
		t.Errorf("the second listener ends with %+v", got)
	}
}

func appears(t *testing.T) {
	t.Helper()
	for range 500 {
		if _, err := os.Lstat(socket(t)); err == nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no listener appears")
}

// A listener that was killed leaves its socket behind.
func TestRemindListensWhereADeadListenerStood(t *testing.T) {
	setUp(t, "")
	t.Setenv("SAGA_SESSION", "4f0c-a1")
	write(t, socket(t), "", 0o600)

	if got := interlude("Shop stands still", "remind"); got.code != 2 {
		t.Errorf("a dead listener takes the reminder: %+v", got)
	}
	listener := listening()
	arrives(t, "Shop stands still")
	if got := end(t, listener); got.code != 2 || got.problem != "Shop stands still" {
		t.Errorf("the listener ends with %+v", got)
	}
}

func TestRemindRefuses(t *testing.T) {
	for _, test := range []struct {
		name, session, stdin, args string
		code                       int
		want                       string
	}{
		{"a session nobody listens for", "4f0c-a1", "Shop stands still", "remind", 2, "session 4f0c-a1 isn't listening"},
		{"no session", "", "Shop stands still", "remind", 2, "SAGA_SESSION"},
		{"a session that is a path", "../4f0c", "Shop stands still", "remind", 2, `"../4f0c"`},
		{"no text", "4f0c-a1", "\n", "remind", 2, "no reminder"},
		{"a word it doesn't know", "4f0c-a1", "Shop stands still", "remind loudly", 2, "loudly"},
		// Exit 2 would wake the session, so a listener that can't listen exits 1.
		{"to listen without a session", "", "{}", "remind listen", 1, "session_id"},
		{"to listen for a path", "", `{"session_id":"../4f0c"}`, "remind listen", 1, `"../4f0c"`},
		{"to listen without JSON", "", "4f0c-a1", "remind listen", 1, "session_id"},
	} {
		t.Run(test.name, func(t *testing.T) {
			setUp(t, "")
			t.Setenv("SAGA_SESSION", test.session)
			got := interlude(test.stdin, strings.Fields(test.args)...)
			lines := strings.Split(strings.TrimSpace(got.problem), "\n")
			if got.code != test.code || got.out != "" || len(lines) != 2 || !strings.HasPrefix(lines[0], "interlude: ") || !strings.Contains(lines[0], test.want) || !strings.HasPrefix(lines[1], "next: ") {
				t.Errorf("%+v", got)
			}
		})
	}
}

// The next line names the folder, since opening the session again mends nothing there.
func TestRemindNamesAFolderTooDeepForASocket(t *testing.T) {
	setUp(t, "")
	t.Setenv("SAGA_SESSION", "4f0c-a1")
	deep := filepath.Join(t.TempDir(), strings.Repeat("deep", 30))
	for _, name := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(name, deep)
	}
	for args, code := range map[string]int{"remind": 2, "remind listen": 1} {
		got := interlude(waiting, strings.Fields(args)...)
		if got.code != code || !strings.Contains(got.problem, "is too long for a socket") || !strings.Contains(got.problem, "next: "+shorter) {
			t.Errorf("%s: %+v", args, got)
		}
	}
}

// Saga itself runs the hook for a saga that hasn't moved for an hour.
func TestSagaReminds(t *testing.T) {
	saga, home := withSaga(t, "remind")
	edit(t, filepath.Join(home, "config", "saga", "prompts.toml"), `(?s)text = '''\n\{saga\} has not moved for.*?'''`, `text = "{saga} has not moved for {minutes} minutes"`)
	run(t, saga, "start", "--session", "4f0c-a1", "shop")
	state := filepath.Join(".saga", "state", "shop.toml")
	text, err := os.ReadFile(state)
	if err != nil {
		t.Fatal(err)
	}
	began := regexp.MustCompile(`(?m)^run = \d+$`)
	if !began.Match(text) {
		t.Fatalf("saga keeps its start elsewhere now:\n%s", text)
	}
	hourAgo := "run = " + strconv.FormatInt(time.Now().Add(-61*time.Minute).UnixNano(), 10)
	write(t, state, began.ReplaceAllString(string(text), hourAgo), 0o644)
	listener := listening()
	appears(t)

	if got := run(t, saga, "remind"); got != "reminded: shop\n" {
		t.Errorf("saga prints %q", got)
	}
	if got := end(t, listener); got.code != 2 || got.problem != "Shop has not moved for 61 minutes\n" {
		t.Errorf("the listener ends with %+v", got)
	}
}

// socket is where the session 4f0c-a1 listens.
func socket(t *testing.T) string {
	t.Helper()
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(cache, "interlude")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(folder, "4f0c-a1")
}
