package cli

import (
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
    interlude issues [github] [todo]
    interlude --version
    interlude help

DESCRIPTION
    issues prints the open issues of the project in the current
    folder, one JSON object a line, as saga's hooks.issues asks.
    The sources are listed in the order they are named. With none
    named, those the settings give the project count, or else github.

SOURCES
    github
        The open issues of the folder's own repository, or of those
        the settings name. It asks gh, GitHub's own command.

    todo
        The open items, such as "- [ ] Say hello", of TODO.md or of
        the file the settings name.

OPTIONS
    --version, -v
        Print the version interlude was built at, such as v0.1.4, or
        (devel) for a build outside a release.

    help, --help
        Print this page.

EXIT STATUS
    0    every source was read, and its issues are printed
    2    a source or the settings could not be read, for the reason
         on stderr, and no issue is printed

FILES
    ~/.config/interlude/interlude.toml
        Optional: version = 1, and a [project."<folder>"] with github,
        author and todo for each project that lists its work elsewhere.
        $XDG_CONFIG_HOME takes the place of ~/.config.
`

// failure is a reason for no answer, and what to do about it.
type failure struct{ reason, next string }

func Run(args []string, stdout, stderr io.Writer) int {
	text, problem := answer(args)
	if problem != nil {
		fmt.Fprintf(stderr, "interlude: %s\nnext: %s\n", problem.reason, problem.next)
		return 2
	}
	if _, err := io.WriteString(stdout, text); err != nil {
		fmt.Fprintf(stderr, "interlude: can't print the answer: %v\nnext: run it again, and read all it prints\n", err)
		return 2
	}
	return 0
}

func answer(args []string) (string, *failure) {
	switch {
	case len(args) == 0:
		return "", &failure{"no command is given", "run interlude issues, or interlude help for all it does"}
	case len(args) == 1 && (args[0] == "help" || args[0] == "--help"):
		return page, nil
	case len(args) == 1 && (args[0] == "--version" || args[0] == "-v"):
		return "interlude " + version() + "\n", nil
	case args[0] == "issues":
		return list(args[1:])
	}
	return "", &failure{fmt.Sprintf("%q is no command", args[0]), "run interlude issues, or interlude help for all it does"}
}

// list prints the issues of each source, or of none when one can't be read, since saga then keeps those it had.
func list(sources []string) (string, *failure) {
	for at, source := range sources {
		if slices.Contains(sources[:at], source) {
			return "", &failure{source + " is named twice", "name each source once"}
		}
	}
	project, err := settings.Here()
	if err != nil {
		return "", &failure{err.Error(), "mend the settings, whose form is in interlude help"}
	}
	if len(sources) == 0 {
		sources = usual(project)
	}
	var all []issues.Issue
	for _, source := range sources {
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

// usual gives the sources of a project when none is named: those its settings give, or else GitHub.
func usual(project settings.Project) []string {
	var sources []string
	if len(project.GitHub) > 0 || project.Todo == "" {
		sources = append(sources, "github")
	}
	if project.Todo != "" {
		sources = append(sources, "todo")
	}
	return sources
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
		path := project.Todo
		if path == "" {
			path = "TODO.md"
		}
		found, err := issues.FromTodo(path)
		if err != nil {
			return nil, &failure{err.Error(), "make the file, or name another as todo in the settings"}
		}
		return found, nil
	}
	return nil, &failure{fmt.Sprintf("no source is called %q", source), "name github, todo or both"}
}
