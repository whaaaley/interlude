# Start here

Interlude lists your open work for saga, so saga's window shows it beside the steps.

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

## What next

| I want to | Read |
| --- | --- |
| leave out what other people wrote | [the settings](reference.md#settings) |
| know which lines of a to-do file count | [the todo source](reference.md#the-todo-source) |
| understand a refusal | [what it refuses](reference.md#refusals) |
