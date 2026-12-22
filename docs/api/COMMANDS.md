# Shadows Command Reference

This document describes the commands that run today and the ones that are planned. A section that
ends in a **Phase** line describes a planned command. It says what the command must do, and
nothing in it is built. Running a planned command fails with `unknown command`.

## Command Overview

These run today:

```text
shadows                          # Show help
shadows config path              # Print the config file's path
shadows completion <shell>       # Print a shell's completion script
shadows help <command>           # Show help for a command
```

These are planned:

```text
shadows init                     # Initialize shadow tracking
shadows add <file>               # Add file to shadow tracking
shadows list                     # List shadow files
shadows remove <file>            # Remove from shadow tracking
shadows sync                     # Sync between environments
shadows status                   # Show sync status
shadows promote <file>           # Promote to work repo
shadows log <file>               # Show file history
shadows restore <file>           # Restore previous version
shadows push                     # Push to remote
shadows pull                     # Pull from remote
```

## Global Flags

- `--help, -h` - Show help for any command. `shadows help <command>` prints the same screen

Every other flag belongs to the command that reads it, and is listed under that command.

## Commands

### `shadows init`

Initialize shadow file tracking for the current repository.

**Usage:**

```bash
# In your work repository
cd ~/work/my-project
shadows init
```

**What it must do:**

1. Check that you're in a Git repository
2. Prompt for repository information (WSL path, Windows path, etc.)
3. Create a shadow repository at `repos/<repo-name>/` in the data directory (`$XDG_DATA_HOME/shadows`, fallback `~/.local/share/shadows`)
4. Add an entry to the Shadows database
5. Initialize a Git repository for shadow files

**Interactive prompts:**

- Repository name (default: directory name)
- WSL path (auto-detected if in WSL)
- Windows path (optional)
- Git remote URL for backup (optional)

**Flags:**

- `--name <name>` - Repository name (skip prompt)
- `--wsl-path <path>` - WSL path (skip prompt)
- `--windows-path <path>` - Windows path (skip prompt)
- `--remote <url>` - Git remote URL (skip prompt)

**Examples:**

```bash
# Interactive mode
shadows init

# Non-interactive mode
shadows init --name my-project --wsl-path /home/chris/work/my-project

# With remote backup
shadows init --remote git@github.com:chris/shadows-my-project.git
```

**Phase:** 1 (MVP)

---

### `shadows add <file>`

Add a file to shadow tracking.

**Usage:**

```bash
shadows add tests/test_chris_experiment.py
shadows add scripts/my_helper.sh
```

**What it must do:**

1. Validate that the file exists in the work repository
2. Copy the file to the shadow repository
3. Add the file to `.git/info/exclude` (so Git ignores it)
4. Record it in the database
5. Commit to the shadow repository (if auto-commit is enabled)

**Arguments:**

- `<file>` - Path to file relative to repository root

**Flags:**

- `--no-commit` - Don't auto-commit to shadow repo

**Examples:**

```bash
# Add a single file
shadows add tests/test_my_feature.py

# Add multiple files
shadows add tests/test_1.py tests/test_2.py scripts/helper.sh
```

**Errors it must report:**

- File doesn't exist
- File is outside repository
- File is already a shadow file
- Not in a repository with shadow tracking

**Phase:** 1 (MVP)

---

### `shadows list`

List all shadow files for the current repository.

**Usage:**

```bash
shadows list
```

**Output it must print:**

```text
Shadow files for my-project:

  tests/test_chris_experiment.py     shadowed    2 days ago
  scripts/my_helper.sh               shadowed    1 week ago
  tests/test_api_mock.py             promoted    3 weeks ago

Total: 3 files (2 shadowed, 1 promoted)
```

**Flags:**

- `--status <status>` - Filter by status (`shadowed`, `promoted`, `deleted`)
- `--json` - Output as JSON

**Examples:**

```bash
# List all files
shadows list

# List only active shadow files
shadows list --status shadowed

# List promoted files
shadows list --status promoted

# JSON output
shadows list --json
```

**Phase:** 1 (MVP)

---

### `shadows remove <file>`

Remove a file from shadow tracking.

**Usage:**

```bash
shadows remove tests/test_old_experiment.py
```

**What it must do:**

1. Mark the file as "deleted" in the database
2. Remove it from `.git/info/exclude`
3. With `--delete`, delete the file from disk once confirmed

**Arguments:**

- `<file>` - Path to shadow file

**Flags:**

- `--delete` - Also delete the file from disk
- `--keep-shadow` - Keep in shadow repo for history
- `--yes, -y` - Delete without asking, for scripts

**Confirmation:**

Deleting a file cannot be undone from the work repo, so `--delete` must ask first. On a
terminal it must name the file and wait for an answer, and anything but `y` must leave the
file in place:

```text
Delete tests/test_old.py from disk? [y/N]:
```

When stdin is not a terminal, nothing can answer, so `--delete` without `--yes` must delete
nothing. It must exit `2` with an error naming `--yes`, rather than wait on input that never
comes. Without `--delete`, the file must stay on disk and `remove` must ask nothing.

**Examples:**

```bash
# Stop tracking but keep file
shadows remove tests/test_experiment.py

# Stop tracking and delete file (asks first)
shadows remove --delete tests/test_old.py

# Same, from a script
shadows remove --delete --yes tests/test_old.py
```

**Phase:** 1 (MVP)

---

### `shadows sync`

Sync shadow files between environments.

**Usage:**

```bash
# In WSL
shadows sync    # Must sync changes from WSL to shadow repo

# In Windows
shadows sync    # Must sync changes from shadow repo to Windows
```

**What it must do:**

1. Detect which files changed in the work repository
2. Detect which files changed in the shadow repository
3. Sync changes (copy files and commit)
4. Handle conflicts (ask the user which version to keep)

**Flags:**

- `--dry-run` - Show what would be synced without doing it
- `--from <location>` - Force sync from location (`wsl`, `windows`)
- `--to <location>` - Force sync to location
- `--strategy <strategy>` - Conflict resolution strategy (`ask`, `ours`, `theirs`)

**Examples:**

```bash
# Normal sync
shadows sync

# Preview what would happen
shadows sync --dry-run

# Force sync from WSL to Windows
shadows sync --from wsl --to windows

# Auto-resolve conflicts (keep WSL version)
shadows sync --strategy ours
```

**Conflict resolution:**
If a file is modified in both locations, `sync` must ask which version to keep, unless
`--strategy ours` or `--strategy theirs` settles it:

```text
Conflict detected: tests/test_experiment.py
Modified in WSL:     2023-11-03 10:30
Modified in Windows: 2023-11-03 11:15

Choose resolution:
  1. Keep WSL version
  2. Keep Windows version
  3. Show diff and merge manually
  4. Skip this file

[1-4]:
```

**Phase:** 3 (Basic Sync) and 4 (Smart Sync)

---

### `shadows status`

Show sync status for all shadow files.

**Usage:**

```bash
shadows status
```

**Output it must print:**

```text
Shadow files status:

  Modified in work repo:
    tests/test_experiment.py    (10 minutes ago)
    scripts/helper.sh           (2 hours ago)

  Modified in shadow repo:
    tests/test_api.py           (1 day ago)

  Conflicts:
    tests/test_both.py          (modified in both locations)

  Up to date:
    config/settings.py
    scripts/old_script.sh

Use 'shadows sync' to synchronize
```

**Flags:**

- `--short` - Compact output

**Phase:** 3 (Basic Sync)

---

### `shadows promote <file>`

Promote a shadow file to the work repository.

**Usage:**

```bash
shadows promote tests/test_feature.py
```

**What it must do:**

1. Remove the file from `.git/info/exclude`
2. Mark it as "promoted" in the database
3. Leave the file in place, so the work repo's Git can track it
4. Keep it in the shadow repo for history, unless `--remove-shadow` is given

**Arguments:**

- `<file>` - Path to shadow file to promote

**Flags:**

- `--remove-shadow` - Also remove from shadow repo

**Examples:**

```bash
# Promote file (keep shadow history)
shadows promote tests/test_feature.py

# Promote and remove from shadow tracking
shadows promote --remove-shadow tests/test_feature.py

# After promoting, commit to work repo
git add tests/test_feature.py
git commit -m "Add feature test"
```

**Phase:** 5 (Promotion)

---

### `shadows log <file>`

Show version history of a shadow file.

**Usage:**

```bash
shadows log tests/test_experiment.py
```

**Output it must print:**

```text
History for tests/test_experiment.py:

  a3f8c2d  2023-11-03 11:30  Update test assertions
  b7e1d9a  2023-11-02 14:15  Add edge case tests
  c9f2a4b  2023-11-01 09:00  Initial test implementation

Use 'shadows restore <file> --version <commit>' to restore
```

**Flags:**

- `--limit <n>` - Show only last n commits
- `--oneline` - Compact output

**Phase:** 2 (Git Integration)

---

### `shadows restore <file>`

Restore a shadow file to a previous version.

**Usage:**

```bash
shadows restore tests/test_experiment.py --version HEAD~1
```

**Arguments:**

- `<file>` - Path to shadow file

**Flags:**

- `--version <ref>` - Git ref to restore (commit hash, HEAD~n, etc.)
- `--yes, -y` - Overwrite without asking, for scripts

**Confirmation:**

`restore` must overwrite the file in the work repo. Every version the shadow repo holds can be
restored again, but changes made since the last sync exist nowhere else. So when the file
has such changes, `restore` must ask first. On a terminal it must name the file and the ref,
and anything but `y` must leave the file as it is:

```text
tests/test.py has changes not in the shadow repo. Overwrite it with HEAD~1? [y/N]:
```

When stdin is not a terminal, `restore` without `--yes` must overwrite nothing in that case.
It must exit `2` with an error naming `--yes`, rather than wait on input that never comes.

**Examples:**

```bash
# Restore to previous version (asks first if the file has unsynced changes)
shadows restore tests/test.py --version HEAD~1

# Same, from a script
shadows restore tests/test.py --version HEAD~1 --yes

# Restore to specific commit
shadows restore tests/test.py --version a3f8c2d

# Restore to version from 2 days ago
shadows restore tests/test.py --version HEAD@{2.days.ago}
```

**Phase:** 2 (Git Integration)

---

### `shadows push`

Push shadow repository to remote backup.

**Usage:**

```bash
shadows push
```

**What it must do:**

1. Push the shadow repo to the configured remote
2. Back up all shadow files to Git hosting (GitHub, GitLab, etc.)

**Flags:**

- `--repo <name>` - Push specific repository (default: current)

**Phase:** 6 (Remote Backup)

---

### `shadows pull`

Pull shadow repository from remote backup.

**Usage:**

```bash
shadows pull
```

**What it must do:**

1. Pull the latest changes from the remote
2. Update the local shadow repository
3. Sync changes to the work repository

**Flags:**

- `--repo <name>` - Pull specific repository

**Phase:** 6 (Remote Backup)

---

### `shadows config path`

Print where the config file belongs. No command reads that file yet, so settings written there
have no effect.

**Usage:**

```bash
shadows config path
```

**Flags:**

- `--config, -c <path>` - Path to print in place of the default

**What it does:**

Prints the `--config` value when one is given. Otherwise it prints the default, `config.toml` in
the Shadows directory under `$XDG_CONFIG_HOME`, or under `~/.config` when that is unset.

---

### `shadows completion <shell>`

Print the script that lets a shell complete `shadows` commands and flags on Tab.

**Usage:**

```bash
# Load completions into the current zsh session
source <(shadows completion zsh)
```

**Arguments:**

- `<shell>` - `bash`, `zsh`, `fish` or `powershell`

**Flags:**

- `--no-descriptions` - Leave the descriptions out of the completions

**What it does:**

Prints the script to stdout and changes no file. `shadows completion <shell> --help` says how to
load it in that shell, for one session or for every new one.

---

## Exit Codes

- `0` - Success
- `1` - General error
- `2` - Invalid arguments

The planned commands must add these, and nothing returns them yet:

- `3` - Not in a Git repository
- `4` - Shadow tracking not initialized
- `5` - Conflict detected (needs manual resolution)

## Environment Variables

These are planned. Shadows must read each one, and reads none of them yet:

- `SHADOWS_CONFIG` - Path to config file (overrides default)
- `SHADOWS_DIR` - Path to shadows directory (overrides default)
- `SHADOWS_VERBOSE` - Set to `1` for verbose output

## Examples

Both workflows use planned commands, so neither runs yet.

### Typical Workflow

```bash
# 1. Initialize shadow tracking
cd ~/work/my-project
shadows init

# 2. Add some personal files
shadows add tests/test_chris_redis.py
shadows add scripts/debug_helper.sh

# 3. Work on the files...
vim tests/test_chris_redis.py

# 4. Switch to Windows, sync changes
shadows sync

# 5. Continue working in Windows...
# 6. Switch back to WSL, sync again
shadows sync

# 7. File is ready for production, promote it
shadows promote tests/test_chris_redis.py
git add tests/test_chris_redis.py
git commit -m "Add Redis connection tests"
```

### Multi-Machine Workflow

```bash
# Machine 1 (WSL)
shadows init --remote git@github.com:chris/shadows-my-project.git
shadows add tests/test_experiment.py
shadows push

# Machine 2 (WSL)
shadows init --remote git@github.com:chris/shadows-my-project.git
shadows pull
# The shadow file must now be on machine 2
```

## Notes

The planned commands must keep to these:

- All file paths must be relative to the repository root
- Shadow files must stay out of the work repository's commits until they are promoted
- Files must be ignored locally through `.git/info/exclude` (not `.gitignore`)
- Shadow repositories must use Git for versioning, so you get full history
- Shadow repos at `repos/<repo-name>/` in the data directory must stay ordinary Git repositories, so you can work with them by hand
