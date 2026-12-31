# Reference

## Issues

`interlude issues` lists the project in the current folder, which is where saga runs a hook. The [settings](#settings) name its sources, and `github` comes before `todo`.

A project they don't name gets no list. Interlude says what to write for it: its folder and its repository on GitHub, as gh knows it, or `TODO.md` in a folder without a Git remote. A repository that `GH_REPO` names goes first. When there is a remote and gh can't answer, it says why and suggests nothing.

Each line holds the `id`, `title`, `status`, `labels` and `link` that [`saga issues`](https://github.com/whaaaley/saga/blob/main/docs/commands.md) reads. The status is always `open`.

### The github source

It runs `gh issue list`, for up to 1,000 open issues of each repository, with the account gh is signed in with.

| | One repository | Several |
| --- | --- | --- |
| `id` | `#12` | `shop-api#12` |
| `labels` | the issue's | the repository's name, then the issue's |

When two repositories in one project have the same name, they keep their owner's too, as in `octocat/shop#12`.

### The todo source

It reads the one Markdown file the settings name. A line counts when it holds:

1. `-`, `*`, `+` or a number with `.` or `)`, after any spaces
2. `[ ]`
3. a text

An item in a code block or a comment doesn't count. The `id` is the file's name and the line's number, as `TODO:12`.

## Reminders

| Command | Who runs it | It reads |
| --- | --- | --- |
| `interlude remind` | saga, as `hooks.remind` | the text on standard input, the session's id in `SAGA_SESSION` |
| `interlude remind listen` | Claude Code, as a `Stop` hook with `asyncRewake` | the hook's JSON on standard input, for its `session_id` |

The listener waits on a socket named after the session, in `interlude/` below the system's folder for caches. Only your own account can open that folder. The socket stays there when the listener ends, empty, and the next one takes its place.

| The listener ends | It exits |
| --- | --- |
| with a reminder, which it prints on stderr word for word | 2, which wakes the session |
| when the session's next listener takes over | 0 |
| within ten minutes of the session's end | 0 |
| because it can't listen | 1, so it wakes nobody |

## Settings

`~/.config/interlude/interlude.toml`, or `interlude/interlude.toml` below `$XDG_CONFIG_HOME`. `interlude issues` needs it, and `interlude remind` doesn't.

| Key | Holds |
| --- | --- |
| `version` | `1` |
| `[project."<folder>"]` | a project, by its whole path or one that begins with `~/`. It has `github`, `todo` or both |
| `github` | its repositories, as `["octocat/shop"]` |
| `author` | the one account whose issues on GitHub count |
| `todo` | its to-do file, seen from the project's folder |

A folder stands for itself alone, not for those below it, and there are no patterns.

## Refusals

Each prints a reason and a `next:` line on stderr, prints no issue, and exits 2. A listener exits 1.

| It says | What to do |
| --- | --- |
| `…/interlude.toml doesn't name ~/work/shop` | write the lines below it into that file |
| `…/interlude.toml gives ~/work/shop no github or todo` | make the project's block the one below it |
| `…, and gh can't tell the repository: …` | read gh's own words after it, then run it again |
| `issues takes no source, …` | write the block below it, if there is one, and leave the source out |
| `gh is not installed` | install it from [cli.github.com](https://cli.github.com) |
| `gh can't read octocat/shop: …` | read gh's own words after it |
| `can't read TODO.md: …` | make the file, or name another in the settings |
| `…/interlude.toml: …` | mend what the words after it name |
| `session 4f0c-a1 isn't listening` | open the session, and set `interlude remind listen` as its Stop hook |
| `…/interlude/4f0c-a1 is too long for a socket, …` | give your account a folder for caches with a shorter path |
| `SAGA_SESSION is empty, so no session owns this saga` | start the saga from a session, so that one owns it |
| `no reminder is on standard input` | let saga run it, as its `hooks.remind` |
| `standard input holds no session_id` | let Claude Code run it, as a Stop hook |
