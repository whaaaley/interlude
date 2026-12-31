package cli

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/whaaaley/interlude/src/issues"
	"github.com/whaaaley/interlude/src/settings"
)

const page = `NAME
    interlude - ready-made hooks for saga

SYNOPSIS
    interlude issues
    interlude remind
    interlude remind listen
    interlude --version
    interlude help

DESCRIPTION
    issues prints the open issues of the project in the current
    folder, one JSON object a line, as saga's hooks.issues asks.
    The settings say where they come from. For a project they don't
    name, it prints the lines to write there, and no issue.

    remind gives the reminder on standard input to the session named
    in SAGA_SESSION, as saga's hooks.remind asks. It says nothing of
    its own: the words are those of saga's prompts.toml.

    remind listen waits for that reminder, as a Stop hook of Claude
    Code with asyncRewake, and wakes the session with it. A session
    has one listener: a newer one sends the older one home.

SOURCES
    github
        The open issues of the repositories the settings name. It
        asks gh, GitHub's own command.

    todo
        The open items, such as "- [ ] Say hello", of the file the
        settings name. It comes after github.

OPTIONS
    --version, -v
        Print the version interlude was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help
        Print this page.

EXIT STATUS
    0    every issue is printed, or the reminder is delivered, or the
         listener isn't needed any more
    1    remind listen could not listen, for the reason on stderr
    2    a source or the settings could not be read, or no session
         took the reminder, for the reason on stderr. From remind
         listen it is the reminder, which wakes the session

FILES
    ~/.config/interlude/interlude.toml
        version = 1, and a [project."<folder>"] for each project, with
        github, todo or both, and an author for github.
        $XDG_CONFIG_HOME takes the place of ~/.config.

    interlude/<session> in the system's folder for caches
        The socket a listener waits on, such as ~/.cache/interlude/
        on Linux. Only your own account can open it.
`

// failure is a reason for no answer, and what to do about it.
type failure struct{ reason, next string }

func say(stderr io.Writer, problem *failure) {
	fmt.Fprintf(stderr, "interlude: %s\nnext: %s\n", problem.reason, problem.next)
}

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if slices.Equal(args, []string{"remind", "listen"}) {
		return listen(stdin, stderr)
	}
	text, problem := answer(args, stdin)
	if problem != nil {
		say(stderr, problem)
		return 2
	}
	if _, err := io.WriteString(stdout, text); err != nil {
		fmt.Fprintf(stderr, "interlude: can't print the answer: %v\nnext: run it again, and read all it prints\n", err)
		return 2
	}
	return 0
}

func answer(args []string, stdin io.Reader) (string, *failure) {
	switch {
	case len(args) == 0:
		return "", &failure{"no command is given", "run interlude issues, or interlude help for all it does"}
	case len(args) == 1 && (args[0] == "help" || args[0] == "--help"):
		return page, nil
	case len(args) == 1 && (args[0] == "--version" || args[0] == "-v"):
		return "interlude " + version() + "\n", nil
	case args[0] == "issues":
		return list(args[1:])
	case args[0] == "remind" && len(args) == 1:
		return "", remind(stdin)
	case args[0] == "remind":
		return "", &failure{fmt.Sprintf("remind doesn't know %q", args[1]), "run interlude remind, or interlude remind listen"}
	}
	return "", &failure{fmt.Sprintf("%q is no command", args[0]), "run interlude issues, or interlude help for all it does"}
}

// list prints the issues of each source, or of none when one can't be read, since saga then keeps those it had.
func list(named []string) (string, *failure) {
	project, place, err := settings.Here()
	if err != nil {
		return "", &failure{err.Error(), "mend the settings, whose form is in interlude help"}
	}
	if len(named) > 0 {
		return "", old(named, project, place)
	}
	if len(project.Sources()) == 0 {
		return "", without(project, place)
	}
	var all []issues.Issue
	for _, source := range project.Sources() {
		found, problem := from(source, project)
		if problem != nil {
			return "", problem
		}
		all = append(all, found...)
	}
	text, err := issues.Lines(all)
	if err != nil {
		return "", &failure{err.Error(), "run interlude help"}
	}
	return string(text), nil
}

// old answers a call that names sources, as the version before took them, with how to keep exactly those.
func old(named []string, project settings.Project, place settings.Place) *failure {
	for _, source := range named {
		if source != "github" && source != "todo" {
			return &failure{fmt.Sprintf("issues takes no source, and got %q", source), "run interlude issues, and name github or todo for the project in the settings"}
		}
	}
	reason := "issues takes no source, since " + place.File + " names them"
	github, todo := slices.Contains(named, "github"), slices.Contains(named, "todo")
	if github == (len(project.GitHub) > 0) && todo == (project.Todo != "") {
		return &failure{reason, "run interlude issues, which lists the same"}
	}
	return block(reason, github, todo, project, place)
}

// without answers for a project that has no source: its repository on GitHub, or its to-do file when it has none.
func without(project settings.Project, place settings.Place) *failure {
	reason := place.File + " doesn't name " + place.Folder
	if place.Block {
		reason = place.File + " gives " + place.Folder + " no github or todo"
	}
	repository, err := issues.Repository()
	if err == nil && repository == "" {
		return block(reason, false, true, project, place)
	}
	if err == nil {
		project.GitHub = []string{repository}
	}
	return block(reason, true, false, project, place)
}

// block says what the project's block has to be. Where its repository can't be told right now, it guesses none.
func block(reason string, github, todo bool, project settings.Project, place settings.Place) *failure {
	if !github {
		project.GitHub = nil
	}
	if github && len(project.GitHub) == 0 {
		repository, err := issues.Repository()
		if err == nil && repository == "" {
			err = errors.New("this folder has no Git remote")
		}
		if err != nil {
			return &failure{fmt.Sprintf("%s, and %v", reason, err), "mend that and run it again to see what to write, or write the project in yourself, as interlude help says"}
		}
		project.GitHub = []string{repository}
	}
	if !todo {
		project.Todo = ""
	}
	if todo {
		project.Todo = cmp.Or(project.Todo, "TODO.md")
	}
	next := "write this into it:"
	if place.Block {
		next = "make its block this:"
	}
	return &failure{reason, next + "\n\n" + place.Lines(project)}
}

func from(source string, project settings.Project) ([]issues.Issue, *failure) {
	switch source {
	case "github":
		found, err := issues.FromGitHub(project.GitHub, project.Author)
		if errors.Is(err, issues.ErrNoGh) {
			return nil, &failure{err.Error(), "install it from https://cli.github.com, then run gh auth login"}
		}
		if err != nil {
			return nil, &failure{err.Error(), "run gh auth status, and check the repository's name in the settings"}
		}
		return found, nil
	case "todo":
		found, err := issues.FromTodo(project.Todo)
		if err != nil {
			return nil, &failure{err.Error(), "make the file, or name another as todo in the settings"}
		}
		return found, nil
	}
	return nil, &failure{fmt.Sprintf("no source is called %q", source), "run interlude help"}
}
