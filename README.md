<h1 align="center">interlude</h1>

<p align="center">
  <a href="https://github.com/whaaaley/interlude/actions/workflows/release.yaml"><img src="https://github.com/whaaaley/interlude/actions/workflows/release.yaml/badge.svg" alt="Release"></a>
  <a href="https://pkg.go.dev/github.com/whaaaley/interlude"><img src="https://pkg.go.dev/badge/github.com/whaaaley/interlude.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue" alt="License: MIT"></a>
</p>

**Ready-made hooks for saga.**

[Saga](https://github.com/whaaaley/saga) walks a coding agent through its work, one checked step at a time, and its window shows your open issues beside it.
Saga knows no issue tracker: it runs a command of yours, a hook, and shows what that prints.

Interlude is that command. It lists the open issues of GitHub, and the open items of a to-do file, in the form saga reads.
One line in saga's config takes the place of a script:

```toml
[saga.hooks]
issues = "interlude issues"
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
mkdir garden && cd garden && echo '- [ ] Water the plants' > TODO.md
interlude issues todo
# {"id":"TODO:1","title":"Water the plants","status":"open","link":"TODO.md"}
```

Then put the hook into saga's config, `~/.config/saga/config.toml`:

```toml
[saga.hooks]
issues = "interlude issues todo"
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
```

## What it does

**One source, or several.** `interlude issues github todo` prints GitHub's issues first, then the to-do items.

**A project with several repositories.** The settings name them, by the project's exact folder:

```toml
version = 1

[project."~/work/shop-loop"]
github = ["octocat/shop", "octocat/shop-api"]
author = "octocat"
todo = "../shop/TODO.md"
```

Each issue then carries its repository's name, as in `shop-api#12`, which is its first label too.
`author` leaves out the issues other people opened, which matters where an agent acts on what an issue says.

**All or nothing.** When one source can't be read, interlude says why, prints no issue and exits 2, and saga keeps the issues it had.

[The reference](docs/reference.md) lists each setting and each refusal.

## Performance

A run takes as long as GitHub's answer, since interlude itself only starts gh and turns its answer around.
It asks about several repositories at the same time, so ten take about as long as the slowest one.

<img src="assets/results-size.svg" width="100%" alt="Lines of code of interlude">

The chart counts the Go code, with tests but without blanks, comments or generated code.
`scripts/loc.sh` draws it again from the tracked files.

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
  loc.sh            draws results-size.svg
.github/workflows/  the checks, the file names, and the release of main after them
```

## Testing instructions

Run each check from the repository's root:

```sh
scripts/check lint       # gofmt, go vet for Linux, macOS and Windows, and the size chart
scripts/check test       # go test ./...
scripts/check decisions  # canon's rules in .canon/
scripts/check github     # the page on GitHub, with gh
```

When `lint` names `assets/results-size.svg`, the chart shows another line count than the files have: `scripts/loc.sh` draws it again.
[Dogtag](https://whaaaley.github.io/dogtag/) holds each name to Conventional Files, and `names.yaml` runs it on every push: `go run github.com/whaaaley/dogtag@v0.5.0`.
The tests ask GitHub nothing, since a stand-in answers for gh.
One has saga run the hook. It is skipped where saga isn't installed, unless `SAGA_NEEDED` is set, as in CI on Linux.
[Canon](https://github.com/whaaaley/canon) is a separate tool, and has to be installed.
A GitHub page passes with a description of 115 to 140 characters, a website, at least five topics with `go` among them, and the three badges at the top of the README.

## Releases

Each push to `main` runs `.github/workflows/release.yaml`, which releases interlude with [cadence](https://github.com/whaaaley/cadence), at the version the workflow pins, once the checks pass.

## Code style

Interlude is written in Go with two dependencies: `github.com/pelletier/go-toml/v2` decodes `interlude.toml`, and `github.com/yuin/goldmark` reads the to-do file as Markdown.
Files that end in `_edge.go` reach outside the program, and no other does. `gofmt` formats the code and `go vet` checks it.

## Unsupported

These were left out on purpose:

- **Plugins and patterns.** Each source is written out by name. A tracker that is missing here stays a command of your own.
- **Changing an issue.** Interlude only reads.

## Common issues

**`gh can't read octocat/shop`.** The words after it are gh's own. Most often the account gh is signed in with can't see the repository: `gh auth status` names it.

**`interlude: not found`, in saga.** A program started from the desktop may not search the folder Go installs into. Write the whole path into saga's config, as `command -v interlude` prints it.

**The settings seem to do nothing.** The folder has to be the project's own, exactly, not one above or below it. `interlude issues` in that folder shows what saga gets.

**A to-do item is missing.** Only open items count, a list sign, `[ ]` and a text. Those in a code block or a comment don't.

## License

Interlude is released under the [MIT license](LICENSE).
