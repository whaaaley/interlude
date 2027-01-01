<h1 align="center">interlude</h1>

<p align="center">
  <a href="https://github.com/whaaaley/interlude/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/interlude/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/interlude"><img src="https://pkg.go.dev/badge/github.com/whaaaley/interlude.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/MIT-blue" alt="License: MIT"></a>
</p>

**Ready-made hooks for saga.**

[Saga](https://github.com/whaaaley/saga) walks a coding agent through its work, one checked step at a time, and its window shows your open issues beside it.
Saga knows no issue tracker: it runs a command of yours, a hook, and shows its lines.

Interlude is that command. It lists the open issues of GitHub, and the open items of a to-do file, in the form saga reads.
It also wakes the agent's session when saga says that nothing has moved for an hour.
One line in saga's config takes the place of a script:

```toml
[saga.hooks]
issues = "interlude issues"
remind = "interlude remind"
```

## Quick start

### Install

With [Go](https://go.dev/dl/) 1.21 or later, run:

```sh
go install github.com/whaaaley/interlude@latest
interlude --version
```

If the second line says `command not found`, add Go's bin folder, usually `~/go/bin`, to your `PATH`.
For GitHub's issues, install [gh](https://cli.github.com) too, GitHub's own command, and run `gh auth login` once.

### First run

In a new folder:

```sh
mkdir ~/garden && cd ~/garden && echo '- [ ] Water the plants' > TODO.md
interlude issues
```

It names the file for its settings, and what to write there:

```toml
version = 1

[project."~/garden"]
todo = "TODO.md"
```

With that in place, the same command prints the list:

```
{"id":"TODO:1","title":"Water the plants","status":"open","link":"TODO.md"}
```

Then put the hook into saga's config, `~/.config/saga/config.toml`:

```toml
[saga.hooks]
issues = "interlude issues"
```

`saga issues` now prints the same line in a project with a started saga, and saga's window lists it.

[Start here](docs/start.md) goes on from there, with GitHub and with projects that work on several repositories.

## Background

Saga leaves its hooks to you, so it works with any tracker and any agent.
The price is that each person writes the same few scripts: ask GitHub, pick out the fields, print them the way saga wants.
Interlude holds those scripts once, with tests, some of which run saga itself.

## Usage

`interlude help` prints this page, and `interlude --help` prints the same.

```
NAME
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
```

## What it does

**Nothing guessed.** The settings name each project and where its work is listed. For one they don't name, interlude prints the lines to write, filled in with its folder and its repository.

**GitHub, a to-do file, or both.** GitHub's issues come first, then the to-do items.

**A project with several repositories.** They stand in one list, below the project's exact folder:

```toml
version = 1

[project."~/work/shop-loop"]
github = ["octocat/shop", "octocat/shop-api"]
author = "octocat"
todo = "../shop/TODO.md"
```

Each issue then carries its repository's name, as in `shop-api#12`, which is its first label too.
`author` leaves out the issues other people opened, which matters where an agent acts on what an issue says.

**A reminder that wakes the agent.** Saga runs `hooks.remind` for a saga that stands still, and interlude hands its text to the Claude Code session that owns the saga.
Idle, the session wakes up. At work, it reads the text after the command under way. [Start here](docs/start.md#4-wake-an-agent-that-stopped) shows the two lines it takes.

**All or nothing.** When one source can't be read, interlude says why, prints no issue and exits 2. Saga then goes on showing the issues it had before.

[The reference](docs/reference.md) lists each setting and each refusal.

## Performance

`interlude issues` takes as long as GitHub's answer, since interlude itself only starts gh and turns its answer around.
It asks about several repositories at the same time, so ten take as long as the slowest.

<img src="assets/results-size.svg" width="100%" alt="Lines of code of interlude">

The chart counts the Go code, without tests, blanks, comments or generated code.
[Stave](https://github.com/whaaaley/stave) draws the charts from `charts.json`, and `stave count` counts the lines again.

## Compared with others

The other way is a script of your own, such as this one, which is all a single repository needs:

```sh
gh issue list --json number,title,url |
  jq -c '.[] | {id: "#\(.number)", title, status: "open", link: .url}'
```

```
                                       Interlude         A script of your own
Needs                                  gh                gh and jq
Several repositories                   a setting         a loop, one after another
A to-do file                           by name           another script
A repository that can't be read        prints no issue   often prints half the list
A line break in a title                taken out         saga refuses the line
Other trackers                         none yet          any
```

Choose a script for a tracker interlude doesn't know. Saga runs both the same way.

## Project structure

```
main.go             entry point
src/
  cli/              the command, its usage page and its exit codes
  issues/           what gh and a to-do file say, as the lines saga reads
  reminders/        the socket a reminder goes through, from saga to a session
  settings/         interlude.toml
docs/
  start.md          a first list, then GitHub and several repositories
  reference.md      the sources, the settings and every refusal
SKILL.md            rules for coding agents that set interlude up
AGENTS.md           links to this README, for coding agents
CLAUDE.md           links to this README, for Claude Code
.canon/             interlude's rules, checked by canon
.canon-shared/      the canon rules shared word for word with the sibling projects
.hooks/             the maintainer's Git hooks
.parity/            which files interlude keeps in step with its sibling projects
countersign.toml    the checks and hooks only the maintainer may approve changes to
.gitattributes      checks every text file out with LF line endings, on every platform
assets/
  results-size.svg  the lines-of-code chart above
scripts/
  check             runs the lint, test and rule checks
.github/workflows/  the checks, and the release of main after them
```

## Testing instructions

Run each check from the repository's root:

```sh
scripts/check lint       # gofmt, go vet on each system, exhaustive, dogtag, and the charts
scripts/check test       # go test ./...
scripts/check cov        # go test -cover ./..., each package's share
scripts/check decisions  # canon's rules in .canon/
scripts/check github     # the page on GitHub, with gh
```

When `lint` names a chart, it no longer shows what `charts.json` says or how many lines the files have: `go run github.com/whaaaley/stave@v0.1.2 count` draws it again.
[Dogtag](https://whaaaley.github.io/dogtag/) holds each name to Conventional Files, and `scripts/check lint` runs it: `go run github.com/whaaaley/dogtag@v0.5.0`.
The tests ask GitHub nothing, since a stand-in answers for gh.

Two have saga run a hook. They are skipped where saga isn't installed, unless `SAGA_NEEDED` is set, as in CI on Linux.
[Canon](https://github.com/whaaaley/canon) is a separate tool, and has to be installed.

A GitHub page passes with a description of 115 to 140 characters, a website, at least five topics with `go` among them, and the three badges at the top of the README.

## Releases

Each push to `main` runs `.github/workflows/release.yaml`, which releases interlude with [cadence](https://github.com/whaaaley/cadence), at the version the workflow pins, once the checks pass.

## Code style

Interlude is written in Go with two dependencies: `github.com/pelletier/go-toml/v2` decodes `interlude.toml`, and `github.com/yuin/goldmark` reads the to-do file as Markdown.
Files that end in `_edge.go` reach outside the program, and no other does. `gofmt` formats the code and `go vet` checks it.

## Unsupported

These were left out on purpose:

- **Plugins and patterns.** Each source is written out by name.
- **Changing an issue.** Interlude only reads.

## Common issues

### A repository can't be read

```
interlude: gh can't read octocat/shop: GraphQL: Could not resolve to a Repository
```

**Why:** The account gh is signed in with can't see that repository, or its name is misspelled in the settings.

**Fix:** See which account it is, and sign in with the right one:

```sh
gh auth status
gh auth login
```

### Saga doesn't find interlude

```
interlude: not found
```

**Why:** A program started from the desktop may not search the folder that Go installs into.

**Fix:** Write the whole path into saga's config, as this prints it:

```sh
command -v interlude
```

### The settings do nothing

**Why:** The folder in the settings is one above or below the project's own.

**Fix:** Name the exact folder, then see there what saga gets:

```sh
interlude issues
```

### A to-do item is missing

**Why:** Only open items count, and none in a code block or a comment.

**Fix:** Write it with a list sign, `[ ]` and a text:

```md
- [ ] Water the plants
```

### A reminder reaches nobody

```
interlude: session 4f0c-a1 isn't listening
```

**Why:** The session is closed, or has ended no turn since the Stop hook was set.

**Fix:** Open the session again, and check that its settings hold the hook from [Start here](docs/start.md#4-wake-an-agent-that-stopped).

## License

Interlude is released under the [MIT license](LICENSE).
