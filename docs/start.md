# Start here

Interlude lists your open work for saga, so saga's window shows it beside the steps, and wakes an agent that stopped.

## 1. See your list

[Install interlude](../README.md#install), and run it in a project:

```sh
interlude issues github
```

```
{"id":"#12","title":"Say hello","status":"open","link":"https://github.com/octocat/shop/issues/12"}
```

Each line is one open issue. For a `TODO.md`, write `todo` in place of `github`.

## 2. Give it to saga

Write this into `~/.config/saga/config.toml`:

```toml
[saga.hooks]
issues = "interlude issues"
```

Without a source it takes GitHub, or what the settings give the project. Check it in a project with a started saga:

```sh
saga issues
```

It prints the same lines, and the window shows them.

## 3. Name other places

A project may work on several repositories, or keep its list elsewhere. Write that into `~/.config/interlude/interlude.toml`:

```toml
version = 1

[project."~/work/shop-loop"]
github = ["octocat/shop", "octocat/shop-api"]

[project."~/work/garden"]
todo = "plan/TODO.md"
```

The same line in saga's config now lists two repositories in the first project, and a file in the second.

## 4. Wake an agent that stopped

Saga says when a saga hasn't moved for an hour. Give that to interlude, in `~/.config/saga/config.toml`:

```toml
[saga.hooks]
remind = "interlude remind"
```

Claude Code has to listen for it. Write this into `~/.claude/settings.json`:

```json
{
  "hooks": {
    "Stop": [{
      "hooks": [{ "type": "command", "asyncRewake": true, "timeout": 604800, "command": "exec interlude remind listen" }]
    }]
  }
}
```

After its next turn, the session waits for reminders without using a token. The `exec` lets the listener see when the session closes. What the reminder says stands in saga's own `prompts.toml`.

## What next

| I want to | Read |
| --- | --- |
| leave out what other people wrote | [the settings](reference.md#settings) |
| know which lines of a to-do file count | [the todo source](reference.md#the-todo-source) |
| understand a refusal | [what it refuses](reference.md#refusals) |
