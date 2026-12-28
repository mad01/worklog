# `worklog` recipe

Builds and installs the `worklog` CLI + MCP server. Source lives in this
repo, at the root (see the root `CLAUDE.md`).

This recipe is consumed remotely: a machine's ralph config declares a
`[[recipe_sources]]` stanza pointing at this repo (source name `worklog`),
and ralph merges the recipe with the identity `worklog/worklog`. The package
`working_dir` therefore names the source cache
(`~/.config/ralph/sources/worklog`), not a dev checkout.

## Prerequisites

Go and `make` to build, `git` at runtime for the store.

## What this recipe does

- `wave = 0`: builds `~/code/bin/worklog` before the consuming repo's MCP
  registration recipe (wave 1) registers `worklog mcp`.
- **`dotfiles.worklog_skill` / `dotfiles.worklog_codex_skill`**: symlink the
  repo-root `skills/worklog/` dir into `~/.claude/skills/` and
  `~/.agents/skills/` so the skill ships with the tool on every machine.
- Public layer per thismoon ADR-0006. MCP registration and the ticket-firewall
  config overlay (`~/.config/worklog/config.yaml`) are machine-private wiring
  and live in the consuming repo's companion recipe.

The item keys (`packages.worklog`, `dotfiles.worklog_skill`,
`dotfiles.worklog_codex_skill`) are the ones the thismoon recipe used, so the
package build state carries across the move. The recipe identity does change,
from `thismoon/worklog` to `worklog/worklog`: an enable or hosts override
keyed by the old identity no longer matches.

Update the thismoon source to a version without its worklog recipe before
adding this one, or turn that recipe off with an override: ralph rejects the
duplicate item keys.
