# Start here

Interlude lists your open work for saga, so saga's window shows it beside the steps, and wakes an agent that stopped.

## 1. Name your project

[Install interlude](../README.md#install). Then write your project into `~/.config/interlude/interlude.toml`, with the repository its issues are in:

```toml
version = 1

[project."~/work/shop"]
github = ["octocat/shop"]
```

- Several repositories stand in the same list: `github = ["octocat/shop", "octocat/shop-api"]`.
- For a to-do file, write `todo = "TODO.md"`, in place of `github` or below it.

## 2. See your list

Run it in the project's folder:

```sh
interlude issues
```

```
{"id":"#12","title":"Say hello","status":"open","link":"https://github.com/octocat/shop/issues/12"}
```

Each line is one open issue. In a folder the settings don't name, it prints the lines to add for it.

## 3. Give it to saga

Write this into `~/.config/saga/config.toml`, once for all projects:

```toml
[saga.hooks]
issues = "interlude issues"
```

Check it in a project with a started saga:

```sh
saga issues
```

It prints the same lines, and the window shows them.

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
