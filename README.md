# worklog

![worklog: work state you can resume, keyed by task. A hand-drawn style log plants a checkpoint flag at the end of a dotted trail.](docs/banner.png)

Resumable, ticket/topic-keyed cross-session work state: a CLI and MCP server.

Long tasks that span several repos and get picked up days later need a stable
home for "where was I." Claude Code's per-directory memory loses that when you
start in a tmp dir. Work across three repos from `/tmp/foo`, stop, and the
memory is orphaned under a tmp slug you can never find again. worklog keys
work on the **task** (a ticket id or a topic) instead and groups per-repo
context underneath it. It keeps the whole thing in a local git history you
can search.

## How it works

The task is the unit, not the directory. One ticket spanning three repos is
one item with three per-repo notes, not three scattered memories. The store
is a git repo, local-first: with no `remote:` config it stays on the machine
that created it, and with one it follows you across machines.

### Sync across machines

Give the store an upstream in `~/.config/worklog/config.yaml`, a private
git repo you create once, empty:

```yaml
remote:
  url: git@github.com:you/worklog-store.git
  push: true
```

From then on every checkpoint commits and pushes automatically (a failed
push degrades to a warning; the write always lands locally). A fresh machine
clones the store on first use, and `worklog sync` fast-forward pulls then
pushes when you switch machines. One writer at a time is the assumption:
sync before switching, there is no merge strategy.

Machines that must not share a store (a personal one and a work one, say)
each get their own `url`. Which machine gets which is decided when the
machine is provisioned, not at runtime: worklog no longer resolves an
upstream from a profile label. Full reference: [config.md](config.md).

## Install

From a checkout of this repo, with Go installed:

```sh
make install   # builds and installs to ~/code/bin/worklog
```

`make install` also applies an adhoc codesign signature, which macOS 15+
requires for stdio MCP binaries.

### With mise

[mise](https://mise.jdx.dev) installs the released binary, macOS arm64 only:

```sh
mise use -g github:mad01/worklog
```

mise installs the binary and nothing else. The skill and the MCP server come
from the [Claude Code plugin](#claude-code-plugin).

### From a release

Each release, tagged `vX.Y.Z`, carries the binary as
`worklog_vX.Y.Z_darwin_arm64.tar.gz`, the MCP bundle
`worklog_vX.Y.Z_darwin_arm64.mcpb`, a `checksums.txt` over both, and
`checksums.txt.bundle`, a keyless cosign signature of the checksums.
[docs/releasing.md](docs/releasing.md#verifying-a-download) has the commands
that verify a download. Releases up to 0.15.0 came from the
[thismoon](https://github.com/mad01/thismoon) repo, tagged `worklog/vX.Y.Z`.

### Claude Code plugin

```
/plugin install worklog --marketplace mad01/worklog
```

On a Claude Code version without `--marketplace`, add the marketplace first:

```
/plugin marketplace add mad01/worklog
/plugin install worklog@worklog
```

The plugin adds the worklog skill and registers the MCP server. It does not
carry the binary: install `worklog` first (above) and keep it on `PATH`,
since the plugin starts the server as `worklog mcp`.

## Usage

```bash
# Save where you are (creates the item, auto-detects the current repo):
worklog checkpoint ABC-1234 --where "auth middleware wired, tests red" \
  --note "next: fix the 401 path in handler_test.go"

# Find your way back:
worklog list --status active
worklog list --repo ralph          # items that touched this repo
worklog search "401"
worklog show ABC-1234

# Close it out:
worklog status ABC-1234 done

# Which config file is read, and the settings in effect:
worklog config

# Check the config, git and the store (read-only; exits 1 on a failure):
worklog doctor
```

## MCP

`worklog mcp` starts the MCP stdio server, exposing the same operations as
tools so an agent can checkpoint and resume without shelling out:
`worklog_checkpoint`, `worklog_list`, `worklog_search`, `worklog_show`,
`worklog_status`. `worklog_checkpoint` takes an optional `status` (`active`,
`paused`, or `done`), so the closing checkpoint can mark the item done in the
same write.

The Claude Code plugin registers it. On an install without the plugin,
register it once:

```sh
claude mcp add --scope user worklog -- worklog mcp
```

On a ralph-managed machine, skip the manual command: registration is
machine-private wiring that ships from the consuming repo's companion
recipe, unsandboxed as first-party code
([thismoon ADR-0006](https://github.com/mad01/thismoon/blob/main/docs/adr/0006-recipe-layering-and-platform-deps.md)).
See [`CLAUDE.md`](CLAUDE.md) for the two-layer build/install vs. wiring
split.

No backing service has to be running: the MCP process reads and writes
`~/code/worklog` directly, the same store the CLI uses. Confirm the server
is registered with `claude mcp list`, which should list `worklog` among the
connected servers. When a tool errors, run `worklog doctor`: it checks the
config, git and the store, and changes nothing. `worklog docs` prints the
embedded operating doc (runtime behavior, failure modes, first moves).

## Where things live

The store lives at `~/code/worklog/` (override with `$WORKLOG_DIR`), one
directory per item:

```
~/code/worklog/ABC-1234/
  CONTEXT.md          # status, repos touched, "Where I am", and a reverse-chron log
  repos/ralph.md      # per-repo notes, created when the task touches that repo
```

## Develop

```bash
make build    # ./worklog
make test     # go test ./...
make llms     # llms.txt lists every doc and every link in it resolves
```

See [`CLAUDE.md`](CLAUDE.md) for the store internals, MCP tool signatures, and
the ticket-scan firewall.

## Docs

- [architecture](architecture.md): internal structure and data flow
- [operating](operating.md): runtime behavior, failure modes, first moves
- [why](why.md): why this component exists
- [config](config.md): configuration reference
- [releasing](docs/releasing.md): how a release is cut and verified
- [decision records](docs/adr/): why the ticket firewall and the store remote work as they do

## License

[MIT](LICENSE)
