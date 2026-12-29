# Reference

## Issues

`interlude issues [<source>...]` lists the project in the current folder, which is where saga runs a hook.

| Given | It lists |
| --- | --- |
| sources, as `github todo` | those, in that order |
| none, and the settings name `github` or `todo` for the project | what they name, `github` first |
| none, and the settings name neither | `github` |

Each line holds the `id`, `title`, `status`, `labels` and `link` that [`saga issues`](https://github.com/whaaaley/saga/blob/main/docs/commands.md) reads. The status is always `open`.

### The github source

It runs `gh issue list`, for up to 1,000 open issues of each repository, with the account gh is signed in with.

| | The folder's own repository | One the settings name |
| --- | --- | --- |
| `id` | `#12` | `shop-api#12` |
| `labels` | the issue's | the repository's name, then the issue's |

When two repositories in one project have the same name, they keep their owner's too, as in `octocat/shop#12`.

### The todo source

It reads one Markdown file, `TODO.md` unless the settings name another. A line counts when it holds:

1. `-`, `*`, `+` or a number with `.` or `)`, after any spaces
2. `[ ]`
3. a text

Lines in a code block between ` ``` ` or `~~~` don't count. The `id` is the file's name and the line's number, as `TODO:12`.

## Settings

`~/.config/interlude/interlude.toml`, or `interlude/interlude.toml` below `$XDG_CONFIG_HOME`. The file is optional.

| Key | Holds |
| --- | --- |
| `version` | `1` |
| `[project."<folder>"]` | a project, by its whole path or one that begins with `~/` |
| `github` | its repositories, as `["octocat/shop"]` |
| `author` | the one account whose issues count |
| `todo` | its to-do file, seen from the project's folder |

A folder stands for itself alone, not for those below it, and there are no patterns.

## Refusals

Each prints a reason and a `next:` line on stderr, prints no issue, and exits 2.

| It says | What to do |
| --- | --- |
| `no source is called "gitlab"` | name `github` or `todo` |
| `github is named twice` | name it once |
| `gh is not installed` | install it from [cli.github.com](https://cli.github.com) |
| `gh can't read octocat/shop: …` | read gh's own words after it |
| `can't read TODO.md: …` | make the file, or name another in the settings |
| `…/interlude.toml: …` | mend what the words after it name |
