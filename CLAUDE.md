# Shadows

Shadows is a CLI tool for managing personal development files that live in work repositories but shouldn't be committed. It's designed for developers working across multiple environments (WSL/Windows, multiple machines) who need to keep personal scripts, tests, and experiments in sync.

**Language:** Go — the minimum version is the `go` line in `go.mod`, and no other file restates it

## Build and test

`Taskfile.yml` holds the commands: `task build`, `task test`, `task lint` and `task format`, with
`task` alone listing the rest. `build` and `test` are stock Go. `format` needs gofumpt, and
`lint` needs gofumpt and golangci-lint. Nothing here takes a repo-specific flag.

## Architecture Overview

What runs today is `shadows config path`, plus the `completion` and `help` commands that Cobra
adds. Package `config` resolves the config and data paths, and package `exclude` edits
`.git/info/exclude`, though no command calls `exclude` yet. The rest of this section is the
planned design. None of `add`, `sync`, `promote`, shadow storage or the database is built.

A shadow file lives naturally in a work repository but must be tracked separately. `shadows add
<path>` must copy it into shadow storage at `repos/<repo>/<path>` under the data directory,
`$XDG_DATA_HOME/shadows` (fallback `~/.local/share/shadows`), and add it to
`.git/info/exclude`, so the work repo never sees it. Shadow storage must be a Git repository, so
that every file has version history. `shadows sync` must move changes between environments, and
`shadows promote <path>` must hand a file to the work repo once it is ready. A SQLite database
must record which files are shadowed and where each repository lives.

## Every external effect has one door

Anything that leaves the process goes through one named function, and every caller uses it.
That function is where a timeout, a retry or a test stub attaches, once.

- **`.git/info/exclude` in a work repo** is written only by package `exclude`:
  `exclude.Add` creates `info/` if missing and appends, and `exclude.Remove` rewrites
  the file through `writeLines`. `exclude.FilePath` finds the file by following a `.git`
  file's `gitdir:` line and the git directory's `commondir`, as git does. So a linked
  worktree or a submodule reads the same exclude file that git reads for it.
- **The shadows data directory** is created only by `config.EnsureShadowsDir`.

The code runs no subprocess, makes no network call and opens no database yet. When the
`git` shell-outs and the SQLite store arrive, each gets one wrapper of its own, named here
beside the two above. No other package calls `exec.Command` or opens the database directly.

## Development Workflow

Go conventions, error handling, package layout and testing follow ordinary Go practice:
gofumpt formatting through `task format`, which the commit hooks enforce, wrapped errors with
`%w`, and table-driven tests where cases share a shape. Nothing about them is specific to
shadows, so this file does not restate them. The comment policy is the one exception, set out
under Key Design Decisions.

Specific to shadows:

- **Roadmap first** — `docs/architecture/ROADMAP.md` carries the planned features.
- **Go patterns reference** — `docs/learning/GO_BASICS.md`.
- Work items are tracked outside the repo, not in this file.

## Key Design Decisions

1. **Why SQLite?** - Lightweight, no server needed, perfect for CLI tools
2. **Why Git for storage?** - Free versioning, backup, and conflict resolution
3. **Why .git/info/exclude?** - Local only, doesn't affect team's .gitignore
4. **Why top-level packages (not internal/ or pkg/)?** - No other module imports these packages, so `internal/` would protect nothing, and `pkg/` does not make code more importable
5. **Why extensive comments?** - Learning project, helps Go beginners. **This is a deliberate override** of the default that a comment is earned only by why the code exists or by what will bite the next person to touch it. Here the commentary is the point, because the repo exists to teach Go, so when in doubt, add more. A comment still explains the code as it is, never the change that produced it. Do not apply this to any other repo.

## Shadows targets Windows as well as Mac and Linux

A tool that runs only on Unix-like systems can get away with a hand-concatenated `"/"`.
Shadows cannot, so `filepath.Join()` is load-bearing here rather than stylistic.

Each development phase should be functional on its own.
