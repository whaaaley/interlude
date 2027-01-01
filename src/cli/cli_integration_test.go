package cli

import (
	"bytes"
	"cmp"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// The test program stands in for gh when it is started under that name, since a script can't on Windows.
func TestMain(m *testing.M) {
	if name := filepath.Base(os.Args[0]); name == "gh" || name == "gh.exe" {
		os.Exit(actAsGh(os.Args[1:]))
	}
	os.Exit(m.Run())
}

// actAsGh answers as gh does for the repositories shop and api, and for the folder it runs in.
func actAsGh(args []string) int {
	asked := strings.Join(args, " ")
	number, repository := 7, "shop"
	if asked == "repo view --json url --jq .url" && os.Getenv("GH_FAILS") == "" {
		fmt.Println("https://" + cmp.Or(os.Getenv("GH_SERVER"), "github.com") + "/octocat/shop")
		return 0
	}
	if strings.Contains(asked, "octocat/api") {
		number, repository = 9, "api"
	}
	if strings.Contains(asked, "octocat/gone") || os.Getenv("GH_FAILS") != "" {
		fmt.Fprintln(os.Stderr, "GraphQL: Could not resolve to a Repository\nmore")
		return 1
	}
	title := "Say hello"
	if os.Getenv("GH_HOST") != "" && strings.Contains(asked, "-R octocat/") {
		title = "Say hello, from " + os.Getenv("GH_HOST")
	}
	if strings.Contains(asked, "--author octocat") {
		title = "Say hello, by octocat"
	}
	fmt.Printf(`[{"number":%d,"title":%q,"url":"https://github.com/octocat/%s/issues/%d","labels":[{"name":"bug"}]}]`, number, title, repository, number)
	return 0
}

// setUp makes a project below a home of its own, with gh on the PATH, and moves there.
func setUp(t *testing.T, settings string) string {
	t.Helper()
	// The name is short, since a socket's path holds 104 bytes on macOS, where the folder for temporary files takes 49.
	made, err := os.MkdirTemp("", "i")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(made); err != nil {
			t.Error(err)
		}
	})
	home, err := filepath.EvalSymlinks(made)
	if err != nil {
		t.Fatal(err)
	}
	bin, project := filepath.Join(home, "bin"), filepath.Join(home, "work", "shop")
	for _, folder := range []string{bin, project, filepath.Join(home, "config", "interlude")} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	program, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	gh := "gh"
	if runtime.GOOS == "windows" {
		gh = "gh.exe"
	}
	write(t, filepath.Join(bin, gh), string(program), 0o755)
	if settings != "" {
		write(t, filepath.Join(home, "config", "interlude", "interlude.toml"), settings, 0o644)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GH_HOST", "")
	t.Setenv("GH_REPO", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(home, "state"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, "cache"))
	t.Setenv("LocalAppData", filepath.Join(home, "cache"))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Chdir(project)
	return home
}

func write(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

// edit puts text where pattern stands in a file, and fails where it doesn't stand once.
func edit(t *testing.T, path, pattern, text string) {
	t.Helper()
	old, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	found := regexp.MustCompile(pattern).FindAllIndex(old, -1)
	if len(found) != 1 {
		t.Fatalf("%s has %d places like %s", path, len(found), pattern)
	}
	write(t, path, string(old[:found[0][0]])+text+string(old[found[0][1]:]), 0o644)
}

const (
	own       = `{"id":"#7","title":"Say hello","status":"open","labels":["bug"],"link":"https://github.com/octocat/shop/issues/7"}` + "\n"
	shop      = `{"id":"shop#7","title":"Say hello","status":"open","labels":["shop","bug"],"link":"https://github.com/octocat/shop/issues/7"}` + "\n"
	api       = `{"id":"api#9","title":"Say hello","status":"open","labels":["api","bug"],"link":"https://github.com/octocat/api/issues/9"}` + "\n"
	item      = `{"id":"TODO:1","title":"Water the plants","status":"open","link":"TODO.md"}` + "\n"
	elsewhere = `{"id":"PLAN:1","title":"Paint the door","status":"open","link":"../plan/PLAN.md"}` + "\n"
)

func TestIssues(t *testing.T) {
	block := "version = 1\n[project.\"~/work/shop\"]\n"
	for _, test := range []struct{ name, settings, want string }{
		{"a repository", block + `github = ["octocat/shop"]`, own},
		{"several repositories, as they are listed", block + `github = ["octocat/api", "octocat/shop"]`, api + shop},
		{"a to-do file", block + `todo = "TODO.md"`, item},
		{"a to-do file elsewhere", block + `todo = "../plan/PLAN.md"`, elsewhere},
		{"both, GitHub first", block + "todo = \"TODO.md\"\ngithub = [\"octocat/shop\"]", own + item},
		{"an author beside a to-do file, for whom it means nothing", block + "todo = \"TODO.md\"\nauthor = \"octocat\"", item},
		{"another project without a source", block + "todo = \"TODO.md\"\n[project.\"~/work/shop-api\"]\nauthor = \"octocat\"", item},
		{"an author", block + "github = [\"octocat/shop\"]\nauthor = \"octocat\"", strings.Replace(own, "hello", "hello, by octocat", 1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			home := setUp(t, test.settings)
			write(t, "TODO.md", "- [ ] Water the plants\n", 0o644)
			if err := os.Mkdir(filepath.Join(home, "work", "plan"), 0o755); err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(home, "work", "plan", "PLAN.md"), "- [ ] Paint the door\n", 0o644)
			var out, problem bytes.Buffer
			code := Run([]string{"issues"}, noInput, &out, &problem)
			if code != 0 || out.String() != test.want || problem.Len() > 0 {
				t.Errorf("exit %d\n%s%s\nwant\n%s", code, out.String(), problem.String(), test.want)
			}
		})
	}
}

// Saga keeps the issues it had when the hook fails, so a tracker that can't be read prints none.
func TestIssuesRefuses(t *testing.T) {
	block := "version = 1\n[project.\"~/work/shop\"]\n"
	for _, test := range []struct{ name, settings, args, want string }{
		{"a source it doesn't know", block + `github = ["octocat/shop"]`, "issues gitlab", "takes no source"},
		{"no to-do file", block + `todo = "TODO.md"`, "issues", "TODO.md"},
		{"a repository gh can't read", block + `github = ["octocat/shop", "octocat/gone"]`, "issues", "octocat/gone: GraphQL: Could not resolve"},
		{"broken settings", "version = 3", "issues", "interlude.toml"},
		{"a command it doesn't know", "", "watch", "watch"},
		{"no command", "", "", "command"},
	} {
		t.Run(test.name, func(t *testing.T) {
			setUp(t, test.settings)
			var out, problem bytes.Buffer
			code := Run(strings.Fields(test.args), noInput, &out, &problem)
			lines := strings.Split(strings.TrimSpace(problem.String()), "\n")
			if code != 2 || out.Len() > 0 || len(lines) != 2 || !strings.HasPrefix(lines[0], "interlude: ") || !strings.Contains(lines[0], test.want) || !strings.HasPrefix(lines[1], "next: ") {
				t.Errorf("exit %d, printed %q, said %q", code, out.String(), problem.String())
			}
		})
	}
}

func TestIssuesWithoutGh(t *testing.T) {
	setUp(t, "version = 1\n[project.\"~/work/shop\"]\ngithub = [\"octocat/shop\"]\n")
	t.Setenv("PATH", t.TempDir())
	var problem bytes.Buffer
	if code := Run([]string{"issues"}, noInput, io.Discard, &problem); code != 2 || !strings.Contains(problem.String(), "cli.github.com") {
		t.Errorf("exit %d, said %q", code, problem.String())
	}
}

// What the refusal says to write is right as it stands: copied into the file, it makes the list work.
func TestIssuesSaysWhatToWrite(t *testing.T) {
	other := "version = 1\n\n[project.\"~/work/shop-api\"]\ntodo = \"no.md\"\n"
	for _, test := range []struct{ name, settings, fails, lines, want string }{
		{"no file", "", "", "version = 1\n\n[project.\"~/work/shop\"]\ngithub = [\"octocat/shop\"]\n", own},
		{"an empty file", "\n", "", "version = 1\n\n[project.\"~/work/shop\"]\ngithub = [\"octocat/shop\"]\n", own},
		{"a file with another project", other, "", "[project.\"~/work/shop\"]\ngithub = [\"octocat/shop\"]\n", own},
		{"no remote", other, "yes", "[project.\"~/work/shop\"]\ntodo = \"TODO.md\"\n", item},
	} {
		t.Run(test.name, func(t *testing.T) {
			home := setUp(t, test.settings)
			t.Setenv("GH_FAILS", test.fails)
			if test.fails == "" {
				addRemote(t)
			}
			write(t, "TODO.md", "- [ ] Water the plants\n", 0o644)
			var out, problem bytes.Buffer
			if code := Run([]string{"issues"}, noInput, &out, &problem); code != 2 || out.Len() > 0 {
				t.Errorf("exit %d, printed %q", code, out.String())
			}
			file := filepath.Join(home, "config", "interlude", "interlude.toml")
			if want := "interlude: " + file + " doesn't name ~/work/shop\nnext: write this into it:\n\n" + test.lines; problem.String() != want {
				t.Fatalf("said\n%s\nwant\n%s", problem.String(), want)
			}
			write(t, file, test.settings+"\n"+test.lines, 0o644)
			if code := Run([]string{"issues"}, noInput, &out, &problem); code != 0 || out.String() != test.want {
				t.Errorf("exit %d, printed %q", code, out.String())
			}
		})
	}
}

func addRemote(t *testing.T) {
	t.Helper()
	run(t, "git", "init", "-q")
	run(t, "git", "remote", "add", "origin", "https://github.com/octocat/shop.git")
}

// A checkout whose repository can't be looked up right now must not be told to write its to-do file alone.
func TestIssuesGuessesNothingWhenGhFails(t *testing.T) {
	setUp(t, "")
	addRemote(t)
	t.Setenv("GH_FAILS", "yes")
	var out, problem bytes.Buffer
	code := Run([]string{"issues"}, noInput, &out, &problem)
	if said := problem.String(); code != 2 || !strings.Contains(said, "doesn't name ~/work/shop") || !strings.Contains(said, "GraphQL: Could not resolve") || strings.Contains(said, "todo =") {
		t.Errorf("exit %d, said %q", code, said)
	}
	t.Setenv("PATH", t.TempDir())
	problem.Reset()
	if Run([]string{"issues"}, noInput, &out, &problem); strings.Contains(problem.String(), "todo =") {
		t.Errorf("without git and gh it said %q", problem.String())
	}
}

func TestIssuesNamesTheRepositoryThatGhWouldTake(t *testing.T) {
	for _, test := range []struct{ name, variable, value, want string }{
		{"a server of its own", "GH_SERVER", "git.example.com", "git.example.com/octocat/shop"},
		{"github.com, while gh prefers another", "GH_HOST", "git.example.com", "github.com/octocat/shop"},
		{"the one that gh is told, without a remote", "GH_REPO", "octocat/api", "octocat/api"},
	} {
		t.Run(test.name, func(t *testing.T) {
			setUp(t, "")
			t.Setenv(test.variable, test.value)
			if test.variable != "GH_REPO" {
				addRemote(t)
			}
			var out, problem bytes.Buffer
			if Run([]string{"issues"}, noInput, &out, &problem); !strings.Contains(problem.String(), "github = [\""+test.want+"\"]") {
				t.Errorf("said %q", problem.String())
			}
		})
	}
}

// The version before took sources as arguments, so a call that still names some hears how to keep exactly those.
func TestIssuesSaysHowToKeepTheSourcesOfAnOldCall(t *testing.T) {
	block := "[project.\"~/work/shop\"]\n"
	for _, test := range []struct{ name, settings, args, lines, want string }{
		{"a to-do file in a checkout", "", "todo", "version = 1\n\n" + block + "todo = \"TODO.md\"\n", item},
		{"GitHub", "", "github", "version = 1\n\n" + block + "github = [\"octocat/shop\"]\n", own},
		{"both", "", "todo github", "version = 1\n\n" + block + "github = [\"octocat/shop\"]\ntodo = \"TODO.md\"\n", own + item},
		{"one of the two in the settings", "version = 1\n" + block + "github = [\"octocat/api\"]\nauthor = \"octocat\"\ntodo = \"PLAN.md\"\n", "todo", block + "todo = \"PLAN.md\"\n", ""},
		{"one that the settings lack", "version = 1\n" + block + "todo = \"PLAN.md\"\n", "github", block + "github = [\"octocat/shop\"]\n", own},
		{"those the settings have", "version = 1\n" + block + "todo = \"TODO.md\"\n", "todo", "", item},
	} {
		t.Run(test.name, func(t *testing.T) {
			home := setUp(t, test.settings)
			addRemote(t)
			write(t, "TODO.md", "- [ ] Water the plants\n", 0o644)
			write(t, "PLAN.md", "", 0o644)
			var out, problem bytes.Buffer
			code := Run(append([]string{"issues"}, strings.Fields(test.args)...), noInput, &out, &problem)
			first, rest, _ := strings.Cut(problem.String(), "\n\n")
			if code != 2 || !strings.Contains(first, "takes no source") || rest != test.lines {
				t.Fatalf("exit %d, said\n%s", code, problem.String())
			}
			if test.lines != "" {
				if !strings.HasPrefix(rest, "version") {
					rest = "version = 1\n" + rest
				}
				write(t, filepath.Join(home, "config", "interlude", "interlude.toml"), rest, 0o644)
			}
			if code := Run([]string{"issues"}, noInput, &out, &problem); code != 0 || out.String() != test.want {
				t.Errorf("exit %d, printed %q", code, out.String())
			}
		})
	}
}

// A name without a server is on the one that gh prefers.
func TestIssuesLeavesTheServerToGh(t *testing.T) {
	setUp(t, "version = 1\n[project.\"~/work/shop\"]\ngithub = [\"octocat/shop\"]\n")
	t.Setenv("GH_HOST", "git.example.com")
	var out, problem bytes.Buffer
	if Run([]string{"issues"}, noInput, &out, &problem); !strings.Contains(out.String(), "from git.example.com") {
		t.Errorf("printed %q, said %q", out.String(), problem.String())
	}
}

// The version before took the folder's own repository for a block with an author alone.
func TestIssuesSaysHowToMendABlockWithoutASource(t *testing.T) {
	settings := "version = 1\n[project.\"~/work/shop\"]\nauthor = \"octocat\"\n"
	home := setUp(t, settings)
	addRemote(t)
	file := filepath.Join(home, "config", "interlude", "interlude.toml")
	var out, problem bytes.Buffer
	code := Run([]string{"issues"}, noInput, &out, &problem)
	lines := "[project.\"~/work/shop\"]\ngithub = [\"octocat/shop\"]\nauthor = \"octocat\"\n"
	if want := "interlude: " + file + " gives ~/work/shop no github or todo\nnext: make its block this:\n\n" + lines; code != 2 || problem.String() != want {
		t.Fatalf("exit %d, said\n%s\nwant\n%s", code, problem.String(), want)
	}
	write(t, file, "version = 1\n"+lines, 0o644)
	if code := Run([]string{"issues"}, noInput, &out, &problem); code != 0 || !strings.Contains(out.String(), `"#7","title":"Say hello, by octocat"`) {
		t.Errorf("exit %d, printed %q", code, out.String())
	}
}

// A folder's name can hold what TOML writes in another way.
func TestIssuesSaysWhatToWriteForAnOddFolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows takes no such name")
	}
	home := setUp(t, "")
	odd := filepath.Join(home, `a "shop" \ b`)
	if err := os.Mkdir(odd, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(odd)
	addRemote(t)
	var out, problem bytes.Buffer
	Run([]string{"issues"}, noInput, &out, &problem)
	_, lines, _ := strings.Cut(problem.String(), "\n\n")
	write(t, filepath.Join(home, "config", "interlude", "interlude.toml"), lines, 0o644)
	if code := Run([]string{"issues"}, noInput, &out, &problem); code != 0 || out.String() != own {
		t.Errorf("exit %d, printed %q, said %q", code, out.String(), problem.String())
	}
}

// TestSaga has saga itself run the hook.
func TestSaga(t *testing.T) {
	saga, home := withSaga(t, "issues")
	write(t, filepath.Join(home, "config", "interlude", "interlude.toml"), "version = 1\n[project.\"~/work/shop\"]\ngithub = [\"octocat/shop\", \"octocat/api\"]\ntodo = \"TODO.md\"\n", 0o644)
	write(t, "TODO.md", "- [ ] Water the plants\n", 0o644)
	run(t, saga, "start", "shop")
	if got, want := run(t, saga, "issues"), shop+api+item; got != want {
		t.Errorf("saga prints\n%s\nwant\n%s", got, want)
	}
}

// withSaga gives saga, and a project's home whose saga shop runs this interlude for one hook.
// Without saga the test is skipped, except where SAGA_NEEDED is set, as in CI on Linux.
func withSaga(t *testing.T, hook string) (saga, home string) {
	t.Helper()
	saga, err := exec.LookPath("saga")
	if err != nil && os.Getenv("SAGA_NEEDED") == "" {
		t.Skip("saga is not installed")
	}
	if err != nil {
		t.Fatal(err)
	}
	source, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cache := run(t, "go", "env", "GOCACHE")
	built := filepath.Join(t.TempDir(), "interlude")
	run(t, "go", "build", "-C", source, "-o", built, ".")
	home = setUp(t, "")
	t.Setenv("GOCACHE", strings.TrimSpace(cache))
	// A saga whose check runs these tests names its own state, and this one is a saga apart, in a home and a folder of its own.
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	for _, name := range []string{"SAGA_CHECK", "SAGA_STATE"} {
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir("sagas", 0o755); err != nil {
		t.Fatal(err)
	}
	// Saga asks for each of its settings and texts, and writes them itself.
	run(t, saga, "init")
	write(t, filepath.Join("sagas", "shop.toml"), "version = 1\nname = \"Shop\"\n\n[[step]]\nprompt = \"Open the shop\"\ncheck = { gate = \"command_succeed\", run = \"false\" }\n", 0o644)
	edit(t, filepath.Join(home, "config", "saga", "config.toml"), `\z`, fmt.Sprintf("\n[saga.hooks]\n%s = \"'%s' %s\"\n", hook, built, hook))
	return saga, home
}

func run(
	t *testing.T, name string, args ...string) string {
	t.Helper()
	var problem bytes.Buffer
	command := exec.Command(name, args...)
	command.Stderr = &problem
	out, err := command.Output()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s%s", name, strings.Join(args, " "), err, out, problem.String())
	}
	return string(out)
}

// The settings name a folder as a person knows it, and saga may start the hook in what a link leads to.
func TestIssuesThroughALink(t *testing.T) {
	home := setUp(t, "version = 1\n[project.\"~/shop\"]\ntodo = \"PLAN.md\"\n")
	write(t, "PLAN.md", "- [ ] Paint the door\n", 0o644)
	if err := os.Symlink(filepath.Join(home, "work", "shop"), filepath.Join(home, "shop")); err != nil {
		t.Skip("this system makes no link: ", err)
	}
	var out, problem bytes.Buffer
	if code := Run([]string{"issues"}, noInput, &out, &problem); code != 0 || !strings.Contains(out.String(), "Paint the door") {
		t.Errorf("exit %d, printed %q, said %q", code, out.String(), problem.String())
	}
}

// Two names of one folder must not leave it to chance which one counts.
func TestIssuesRefusesTwoNamesOfOneFolder(t *testing.T) {
	home := setUp(t, "version = 1\n[project.\"~/shop\"]\ntodo = \"PLAN.md\"\n[project.\"~/work/shop\"]\ntodo = \"TODO.md\"\n")
	write(t, "PLAN.md", "- [ ] Paint the door\n", 0o644)
	write(t, "TODO.md", "- [ ] Water the plants\n", 0o644)
	if err := os.Symlink(filepath.Join(home, "work", "shop"), filepath.Join(home, "shop")); err != nil {
		t.Skip("this system makes no link: ", err)
	}
	var out, problem bytes.Buffer
	if code := Run([]string{"issues"}, noInput, &out, &problem); code != 2 || out.Len() > 0 || !strings.Contains(problem.String(), "are one folder") {
		t.Errorf("exit %d, printed %q, said %q", code, out.String(), problem.String())
	}
}

func TestHelpIsTheReadmesPage(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, arg := range []string{"help", "--help"} {
		var out bytes.Buffer
		if code := Run([]string{arg}, noInput, &out, io.Discard); code != 0 || !strings.Contains(string(readme), "```\n"+out.String()+"```\n") {
			t.Errorf("%s: exit %d, and the README shows another page than\n%s", arg, code, out.String())
		}
	}
}
