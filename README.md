# Shadows

**Shadows** is a CLI tool for managing personal development files that live naturally in work repositories but shouldn't be committed to the main repo. It's designed for developers who work across multiple environments (WSL/Windows, multiple machines) and need to keep personal scripts, tests, and experiments in sync without polluting the work repository.

## The Problem

As a developer, you often have:

- Personal test files in `tests/` that you want to run but not commit
- Helper scripts in the natural location but not ready for production
- Experiments that need to stay with the project but aren't part of the official codebase
- Files that need to sync between Windows and WSL (or other environments)
- Eventually, some of these files get promoted to the main repository

Traditional solutions have issues:

- Hidden subdirectories break the natural workflow
- Separate repositories fragment your codebase
- Manual .gitignore management is error-prone
- No version control for personal files means risk of data loss
- Syncing between environments is manual and tedious

## The Solution

Shadows provides:

1. **Natural file placement** - Keep files where they belong (tests in `tests/`, scripts in `scripts/`)
2. **Automatic .git/info/exclude management** - Files are ignored in work repo but tracked by Shadows
3. **Git-backed storage** - Your shadow files get full version control
4. **Smart syncing** - Sync between WSL/Windows or any environments with conflict detection
5. **Easy promotion** - Graduate shadow files to the main repo with one command
6. **Backup support** - Push shadow repos to personal remotes for safety

## Project Status

**In Development** - This is a learning project built while learning Go. Expect rough edges!

The CLI is in place, and `shadows --help` lists the commands that ship today. The workflow under
Basic Usage below is the plan rather than what runs yet. See
[docs/architecture/ROADMAP.md](docs/architecture/ROADMAP.md) for the plan phase by phase.

## Quick Start

### Prerequisites

- Go at the version on the `go` line of [go.mod](go.mod) or newer
- Git installed and configured
- (Optional) A work repository you want to add shadow files to

### Installation

```bash
# Clone this repository
git clone https://github.com/datapointchris/shadows.git
cd shadows

# Install dependencies
go mod tidy

# Build the binary
go build -o bin/shadows .

# (Optional) Add to PATH
export PATH=$PATH:$(pwd)/bin
```

### Basic Usage

One command runs today. It prints where the config file belongs, though no command reads that
file yet:

```bash
shadows config path
```

The workflow below is planned. None of its commands is built yet, so each fails with
`unknown command` until it lands.

```bash
# Navigate to your work repository
cd ~/work/my-project

# Initialize shadow tracking
shadows init

# Add a file to shadow tracking
shadows add tests/test_my_experiment.py

# View shadow files
shadows list

# Sync between environments
shadows sync

# Promote a shadow file to the main repo
shadows promote tests/test_my_experiment.py
```

## Documentation

This project includes extensive documentation for both the project and learning Go:

### For Users

- [Command Reference](docs/api/COMMANDS.md) - Detailed command documentation
- [Architecture Overview](docs/architecture/OVERVIEW.md) - How Shadows works

### For Developers & Learners

- [Getting Started](GETTING_STARTED.md) - Set up the toolchain and make your first change
- [Go Learning Path](docs/learning/GO_BASICS.md) - Learn Go while building this project
- [Development Guide](docs/DEVELOPMENT.md) - How to contribute and develop

## Project Goals

1. **Solve a real problem** - Manage personal dev files effectively
2. **Learn Go** - Build something useful while learning
3. **Best practices** - Well-documented, tested, idiomatic Go code
4. **Educational** - Help others learn from this project

## Contributing

This is primarily a learning project, but contributions are welcome! Please read the [Development Guide](docs/DEVELOPMENT.md) first.

## License

MIT License - See [LICENSE](LICENSE) for details

## Acknowledgments

Built with:

- [Cobra](https://github.com/spf13/cobra) - CLI framework

Inspired by Git's power and the need for better personal file management in professional environments.
