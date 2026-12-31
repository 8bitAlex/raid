# Raid - Declarative development environment orchestrator

<p align="center">
<a href="https://github.com/8bitAlex/raid/actions/workflows/build.yml"><img src="https://github.com/8bitAlex/raid/actions/workflows/build.yml/badge.svg" alt="Build and Test"></a>
<a href="https://codecov.io/github/8bitAlex/raid"><img src="https://codecov.io/github/8bitAlex/raid/graph/badge.svg?token=Z75V7I2TLW" alt="codecov"></a>
<a href="https://goreportcard.com/report/github.com/8bitAlex/raid"><img src="https://goreportcard.com/badge/github.com/8bitAlex/raid" alt="Go Report Card"></a>
<br>
<img src="https://img.shields.io/github/v/release/8bitAlex/raid?label=Stable&color=green" alt="Stable">
<img src="https://img.shields.io/badge/dynamic/regex?url=https%3A%2F%2Fraw.githubusercontent.com%2F8bitAlex%2Fraid%2Fmain%2Fsrc%2Fresources%2Fapp.properties&search=version%3D(.%2B)&replace=%241&label=Latest&color=blue" alt="Latest">
<img src="https://img.shields.io/github/last-commit/8bitAlex/raid?label=Last%20Updated" alt="Last Updated">
<br>
<img src="https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-blue" alt="Platforms">
</p>

<br/>

**Raid is a cross-platform, open-source CLI that turns your team's multi-repo development environment into version-controlled YAML.** Stop losing hours to wiki archaeology, stale setup scripts, and "what's the command for that again?" Slack threads — define commands, environments, and workflows once and let every developer run them the same way on macOS, Linux, and Windows.

It's more than *just* a command runner.

<p align="center">
<img src="docs/assets/raid-comparison.gif" alt="Raid vs. manual setup — side-by-side comparison of a multi-repo developer environment orchestrated with the raid CLI">
</p>

---

Every complex system has the same problem. There's a Confluence page from two years ago, a Slack thread with the "actual" way to start the proxy, a bash script that lives on one person's machine, and a handful of developers who've memorized what everyone else has to ask about. Running the test suite, patching a dependency, switching to staging, deploying a service — each one is a small excavation through wikis, READMEs, and tribal knowledge. It works until someone leaves, or until the script quietly breaks.

**Raid replaces all of it.** Define your team's commands, environments, and workflows as YAML that lives in the repository — versioned, shared, and executable. Anyone can run `raid test`, `raid patch`, or `raid deploy` correctly, consistently, without reading docs or asking another dev.

```bash
raid install    # clone all repos and set up the full environment
raid env local  # switch everything to local — all repos, all at once
raid test       # run the test suite — however this repo defines that
raid patch      # apply a patch — whatever that means for this service
```

The config commits with the code. When the process changes, the command changes with it — one place, not scattered across wikis, scripts, and memory.

📖 For the full design rationale, see the [design proposal](https://alexsalerno.dev/blog/raid-design-proposal).

---

## How Raid works

A **profile** (`*.raid.yaml`) describes your full system: which repos to clone, what environments exist, and what commands the team uses. It lives in a YAML file you register with raid once.

Each **repository** can commit its own `raid.yaml` at its root, defining the commands and environment config specific to that service. Raid merges these automatically when the profile loads.

When a developer runs any raid command, it executes against the right repo, in the right environment, with the right variables — no manual steps, no guessing.

---

## Key Features

- **Commands that live with the code** — `raid test`, `raid patch`, `raid proxy` — define once in YAML, run anywhere. No more tracking down scripts or asking how something works.
- **Consistent environments** — define local, staging, and production environments once. `raid env staging` applies the right variables and tasks across every repo in a single command.
- **Full system orchestration** — manage any number of repos as a single unit. Clone, configure, and run them together or individually.
- **Rich task runner** — 11 built-in task types: shell commands, scripts, HTTP downloads, git operations, health checks, template rendering, prompts, confirmations, and more.
- **AI-ready context** — `raid context` emits an MCP-shaped snapshot of the workspace, and `raid context serve` runs raid as an MCP server so AI agents can read repo state and invoke commands directly.
- **Portable** — config is just YAML in the repo. Works on macOS, Linux, and Windows.

---

## Why Raid? (vs. Make, Taskfile, Just, and docker-compose)

Most task runners are built to orchestrate a *single project*. Raid is built for the problem one layer up: **operating a multi-repo development environment** as a team. Here's how it compares to tools you might already use:

| Capability                                    | Raid | Make | Taskfile | Just | docker-compose |
|------------------------------------------------|:----:|:----:|:--------:|:----:|:--------------:|
| Declarative YAML config                        |  ✅  |  ❌  |    ✅    |  ❌  |       ✅       |
| Multi-repo orchestration                       |  ✅  |  ❌  |    ❌    |  ❌  |       ❌       |
| Merges top-level profile + per-repo config     |  ✅  |  ❌  |    ❌    |  ❌  |       ❌       |
| Named environments (local / staging / prod)    |  ✅  |  ❌  |    ❌    |  ❌  |      ⚠️       |
| Built-in `Git`, `HTTP`, `Wait`, `Prompt` tasks |  ✅  |  ❌  |    ❌    |  ❌  |       ❌       |
| Cross-platform (macOS / Linux / Windows)       |  ✅  |  ⚠️  |    ✅    |  ✅  |       ✅       |
| JSON Schema autocomplete via SchemaStore       |  ✅  |  ❌  |    ❌    |  ❌  |      ⚠️       |
| Custom `raid <cmd>` subcommands in `--help`    |  ✅  |  ❌  |    ✅    |  ✅  |       ❌       |

**Use Raid when** your team works across more than one repository and needs a single, consistent way to clone repos, switch environments, and run day-to-day commands.

**Skip Raid when** you're building a single-language project in isolation — a standard build tool (Make, Taskfile, npm scripts, cargo) is probably all you need.

---

## Development Status

Raid is in **active development toward v1.0**. Core functionality is stable and usable today — multi-repo profiles, environments, custom commands, eleven task types, the MCP server, opt-in telemetry, and headless mode all ship behind a documented contract. A small set of v1-milestone issues remains; expect additive changes and a few targeted refinements before the v1 tag.

Feedback, issues, and contributions are welcome.

---

## Getting Started

### Installation

**macOS**
```bash
brew install 8bitalex/tap/raid
```

**Linux / WSL**
```bash
curl -fsSL https://raw.githubusercontent.com/8bitalex/raid/main/install.sh | bash
```

**Windows (Git Bash)**

From a Git Bash shell the same script installs `raid.exe` into `~/bin` (it prints the `PATH` line to add if that directory isn't already on your `PATH`):

```bash
curl -fsSL https://raw.githubusercontent.com/8bitalex/raid/main/install.sh | bash
```

**Windows (manual)**

1. Go to the [latest release](https://github.com/8bitalex/raid/releases/latest) and download `raid_<version>_windows_amd64.zip`
2. Extract the zip — you'll find `raid.exe` inside
3. Move `raid.exe` to a folder that's on your `PATH` (e.g. `C:\Program Files\raid\`)
4. If you moved it to a new folder, add that folder to your `PATH`:
   - Open **Settings** → **System** → **About** → **Advanced system settings**
   - Click **Environment Variables** → select **Path** under System variables → **Edit** → **New**
   - Paste the folder path and click OK
5. Open a new terminal and verify: `raid --version`

**Preview builds**

Want to try the latest features before they ship? Install the preview channel — it receives updates ahead of stable and may include experimental functionality.

```bash
# macOS / Linux (Homebrew)
brew install 8bitalex/tap/raid-preview
```

You can also download preview binaries directly from the [GitHub releases page](https://github.com/8bitalex/raid/releases). Preview builds are tagged with a `-preview` suffix (e.g. `0.6.0-preview`) and update independently from stable. You can have both installed side-by-side.

### Quickstart

```bash
raid profile create   # interactive wizard: name your profile and add repositories
raid install          # clone repos and run install tasks
```

You can also write a profile file manually (see [Configuration](#configuration)) and register it with `raid profile add <path|url>`.

---

## Commands

### `raid profile`

Manage profiles. A profile is a named collection of repositories and environments.

- `raid profile create` — interactive wizard to create and register a new profile
- `raid profile add <path|url>` — register profiles from a local file, a git repo URL, or a raw file URL
- `raid profile list` — list all registered profiles
- `raid profile <name>` — switch the active profile
- `raid profile remove <name>` — remove a profile

### `raid install`

Clone all repositories in the active profile and run any configured install tasks. Already-cloned repos are skipped.

- `raid install` — clone all repos and run install tasks
- `raid install <repo>` — clone and install a single named repository only (profile-level install tasks are not run)

Clones run concurrently. Use `-t` to cap the number of concurrent clone threads.

### `raid env`

- `raid env <name>` — apply a named environment: writes `.env` files into each repo and runs environment tasks
- `raid env` — show the currently active environment
- `raid env list` — list available environments

### `raid context`

Print a condensed snapshot of the active workspace — profile, environment, repos with live git state, custom commands, and recent command-run history.

- `raid context` — human-readable summary
- `raid context --json` — MCP-shaped JSON for AI agents
- `raid context serve` — run raid as a [Model Context Protocol](https://modelcontextprotocol.io) server over stdio, exposing workspace state as resources and raid actions (`raid_install`, `raid_env_switch`, `raid_run_task`, …) as tools

### `raid doctor`

Check the current configuration for issues and get suggestions for fixing them. Useful after initial setup or when something isn't working as expected.

### JSON output for read commands

Read commands accept `--json` for scriptable, machine-readable output: `raid profile list`, `raid env`, `raid env list`, `raid doctor`, and `raid context`. Output shapes are stable; severity strings in `doctor` are one of `ok`, `warn`, `error`.

### Headless mode (`-y` / `--yes` / `--headless`)

CI runs, scheduled jobs, and agent-driven invocations don't have a human at a terminal to answer interactive prompts. Pass `-y`, `--yes`, or `--headless` (all equivalent) — or set `RAID_HEADLESS=1` — to auto-resolve every prompt:

```bash
raid -y deploy
raid --headless install
RAID_HEADLESS=1 raid deploy
```

- `Confirm` tasks **auto-accept** in headless mode. Stronger destructive-action gates must come from a [`verify:`](https://raidcli.dev/docs/references/schema#verify) entry, a `condition:` on the destructive task, or an explicit env-var check — not from a prompt that a non-interactive caller will always say yes to.
- `Prompt` tasks **use their `default:`** value instead of reading stdin.
- A `Prompt` **without a `default:`** fails fast with `HEADLESS_PROMPT_NO_DEFAULT` (exit code 3, category `task`) so the variable is never silently set to empty. Add a default for every Prompt you expect CI / agent invocations to run.

### Telemetry (opt-in, anonymous)

raid ships an **opt-in** anonymous CLI telemetry pipeline. It is **off by default** and the first interactive run prompts (capital-N default); non-interactive contexts (no TTY, `--yes`/`--headless`, `--json`, `DO_NOT_TRACK=1`) skip the prompt entirely and stay off. Events carry sanitized properties only — command names, task types, structured error codes, duration — never `cmd:` bodies, paths, env values, or task output.

Manage state with `raid telemetry on / off / status / purge / preview`. `raid telemetry preview` shows the exact payload raid would post (with the API key redacted) so you can audit before opting in. Full disclosure at [raidcli.dev/docs/telemetry](https://raidcli.dev/docs/telemetry).

### `raid <command>`

Run a custom command defined in the active profile or any of its repositories.

```bash
raid test         # run the "test" command
raid patch        # run the "patch" command
raid deploy       # run the "deploy" command
```

Arguments passed after the command name are available inside tasks as `$RAID_ARG_1`, `$RAID_ARG_2`, etc.

```bash
raid deploy staging v1.2.3   # $RAID_ARG_1=staging, $RAID_ARG_2=v1.2.3
```

Custom commands appear alongside built-in commands in `raid --help`. Commands defined in a profile take priority over same-named commands from repositories.

### `raid <repo> <command>`

Run a command defined in a specific repository's `raid.yaml`. This is useful when a repo defines a command with the same name as a profile-level command — `raid <repo> <command>` always targets the repo's version.

```bash
raid backend test     # run the "test" command from the backend repo
raid frontend build   # run the "build" command from the frontend repo
```

Each repository that defines commands appears as a subcommand in `raid --help`. Run `raid <repo> --help` to see available commands for that repo.

### Exit codes

Raid emits categorical exit codes so scripts and agents can branch on the failure class without parsing prose:

| Code | Category | Meaning |
|---|---|---|
| `0` | _success_ | The command completed successfully. |
| `1` | generic | Unclassified failure. |
| `2` | config | Invalid profile / repo / schema. |
| `3` | task | A user task failed. |
| `4` | network | Clone or HTTP failure. |
| `5` | not-found | Profile, repo, env, or command missing. |

Pass `--json` (a persistent flag, works on any subcommand) to receive a structured `{"error": {"code": "...", "category": "...", "message": "...", "hint": "..."}}` document on stderr. See the [errors reference](https://raidcli.dev/docs/references/errors) for the full code table and stability contract.

---

## Configuration

### Profile (`*.raid.yaml`)

A profile defines the repositories, environments, and tasks for a project. The `$schema` annotation enables autocomplete and validation in editors like VS Code. See [Tasks](#tasks) for available task types.

Supported formats: `.yaml`, `.yml`, `.json`

Example `my-project.raid.yaml`:
```yaml
# yaml-language-server: $schema=https://raidcli.dev/schema/v1/raid-profile.schema.json

name: my-project

repositories:
  - name: frontend
    path: ~/Developer/frontend
    url: https://github.com/myorg/frontend
  - name: backend
    path: ~/Developer/backend
    url: https://github.com/myorg/backend

environments:
  - name: dev
    variables:
      - name: NODE_ENV
        value: development
      - name: DATABASE_URL
        value: postgresql://localhost:5432/myproject
    tasks:
      - type: Print
        message: "Applying dev environment..."
        color: green
      - type: Shell
        cmd: docker compose up -d
      - type: Wait
        url: localhost:5432
        timeout: 30s

install:
  tasks:
    - type: Shell
      cmd: brew install node

task_groups:
  verify-services:
    - type: Wait
      url: http://localhost:3000
      timeout: 10s
    - type: Wait
      url: localhost:5432
      timeout: 10s

commands:
  - name: sync
    usage: "Pull latest on all repos and restart services"
    tasks:
      - type: Git
        op: pull
        path: ~/Developer/frontend
      - type: Git
        op: pull
        path: ~/Developer/backend
      - type: Shell
        cmd: docker compose restart
      - type: Group
        ref: verify-services
```

Multiple profiles can be defined in a single file using YAML document separators (`---`) or a JSON array.

### Repository (`raid.yaml`)

Individual repositories can carry their own `raid.yaml` at their root to define repo-specific environments and commands. These are merged with the profile configuration at load time. Committing this file to each repo is the primary way knowledge is shared — the command for running tests, applying patches, or starting a proxy lives here instead of in a wiki.

```yaml
# yaml-language-server: $schema=https://raidcli.dev/schema/v1/raid-repo.schema.json

name: my-service
branch: main

environments:
  - name: dev
    tasks:
      - type: Shell
        cmd: npm install
      - type: Shell
        cmd: npm run build

commands:
  - name: test
    usage: "Run the test suite"
    tasks:
      - type: Shell
        cmd: npm test
```

---

## Tasks

Tasks are the unit of work in raid. They appear in environments, install steps, commands, and task groups. Each task has a `type` and type-specific fields.

Tasks fall into two categories:

- **Primitive tasks** are the general-purpose building blocks. They can express virtually any operation and are the foundation everything else is built on.
- **Convenience tasks** are higher-level wrappers around common operations. Anything they do could technically be written with a primitive task, but using a purpose-built type is clearer, safer, and cross-platform.

**Primitive tasks**

| Type | Description |
|------|-------------|
| `Script` | Execute a script file |
| `Set` | Set a variable to a static or derived value |
| `Shell` | Run a shell command |

**Convenience tasks**

| Type | Description |
|------|-------------|
| `Confirm` | Prompt the user for a yes/no confirmation |
| `Git` | Run a git operation (`pull`, `checkout`, `fetch`, `reset`) |
| `Group` | Execute a named task group by `ref` |
| `HTTP` | Download a file from a URL |
| `Print` | Print a message to the console |
| `Prompt` | Prompt the user for input and store it in a variable |
| `Template` | Render a template file |
| `Wait` | Poll a URL or address until it responds |

All task types support two optional modifiers:

```yaml
concurrent: true   # run in parallel with other concurrent tasks
condition:         # skip this task unless all conditions are met
  platform: darwin # only on this OS (darwin, linux, windows)
  exists: ~/.config/myapp  # only if this path exists
  cmd: which docker        # only if this command exits 0
```

Tasks marked `concurrent: true` have their stdout/stderr line-prefixed with `[task-name]` and a deterministic per-task color on TTY sinks, so interleaved output stays attributable. Prefixing auto-suppresses on pipes, file redirects, and CI logs. Disable via `--no-prefix` / `RAID_NO_PREFIX=1`, or drop just the color with `NO_COLOR=1`. See [Output prefixing in concurrent runs](https://raidcli.dev/docs/usage/raid#output-prefixing-in-concurrent-runs).

### Confirm

Pause and require explicit confirmation (`y` or `yes`) before continuing. Useful before destructive operations.

```yaml
- type: Confirm
  message: "This will reset the production database. Continue?"
```

Auto-accepts in headless mode (`-y` / `--yes` / `--headless` / `RAID_HEADLESS=1`) — see the [Headless mode](#headless-mode--y----yes----headless) section.

### Git

Perform a git operation in a repository directory.

```yaml
- type: Git
  op: pull          # pull, checkout, fetch, reset
  branch: main      # required for checkout; optional for pull, fetch, reset
  path: ~/Developer/myrepo  # optional, defaults to current directory
```

### Group

Execute a named task group defined in the profile's `task_groups`. Supports optional parallel and retry modifiers.

```yaml
- type: Group
  ref: verify-services
  parallel: true   # optional: run all tasks in the group concurrently
  attempts: 3      # optional: retry the group on failure
  delay: 5s        # optional: delay between retries (default: 1s)
```

### HTTP

Download a file from a URL.

```yaml
- type: HTTP
  url: https://example.com/config.json
  dest: ~/.config/myapp/config.json
```

### Print

Print a message to stdout. Raid applies `color` only when stdout is a terminal and `NO_COLOR` is unset or empty. `--no-prefix` leaves the message color enabled.

```yaml
- type: Print
  message: "Deploying $APP_VERSION to production..."
  color: yellow    # optional: red, green, yellow, blue, cyan, white
  literal: false   # optional: skip env var expansion
```

### Prompt

Ask the user for input and store the result in an environment variable for use by downstream tasks.

```yaml
- type: Prompt
  var: TARGET_ENV
  message: "Which environment? (dev/staging/prod)"
  default: dev     # optional: used when user presses enter with no input
```

In headless mode the `default:` is used directly; a Prompt without a default fails with `HEADLESS_PROMPT_NO_DEFAULT`. See [Headless mode](#headless-mode--y----yes----headless).

### Script

Execute a script file directly.

```yaml
- type: Script
  path: ./scripts/setup.sh
  runner: bash     # optional: bash, sh, zsh, python, python2, python3, node, powershell
```

### Set

Set a variable to a static or derived value, making it available to all subsequent tasks. Values persist across runs in `~/.raid/vars`.

```yaml
- type: Set
  var: DEPLOY_TARGET
  value: production         # supports $VAR and ${VAR} expansion
```

```yaml
# Build a derived value from earlier Prompt input
- type: Prompt
  var: VERSION
  message: "Version to deploy:"
- type: Set
  var: IMAGE_TAG
  value: "myapp:$VERSION"
- type: Shell
  cmd: docker push $IMAGE_TAG
```

**Variable precedence** (highest to lowest):
1. `Set` task values
2. Variables exported by Shell tasks in the current command run
3. OS environment variables

### Shell

Run a command string in a configurable shell.

```yaml
- type: Shell
  cmd: echo "hello $USER"
  shell: bash      # optional: bash (default), sh, zsh, powershell, pwsh, ps, cmd
  literal: false   # optional: skip env var expansion before passing to shell
  path: ~/project  # optional: working directory. Defaults to ~ for profile tasks, repo dir for repo tasks
```

**Shell variable propagation** — variables exported inside a Shell task are automatically captured and made available to subsequent tasks in the same command run. This means you can compute a value in one Shell task and reference it in a later `Set` task or another Shell task:

```yaml
commands:
  - name: release
    tasks:
      - type: Shell
        cmd: |
          VERSION=$(git describe --tags --abbrev=0)
          export VERSION
      - type: Set
        var: RELEASE_TAG
        value: myapp:$VERSION   # $VERSION was exported above
      - type: Shell
        cmd: docker push $RELEASE_TAG
```

Shell-local variables used within the same task (never exported) are resolved by the shell itself and are not visible to later tasks.

Exported variables live only for the duration of the current command run. They are available to every task that follows within the same invocation, but are **not persisted** between runs — the next time the command is invoked, the value is gone. Use a `Set` task if you need a value to persist across runs (values set that way are stored in `~/.raid/vars`).

**Exit code propagation** — when a Shell task exits with a non-zero status, raid stops executing the current command and exits with the same exit code. No additional noise is printed beyond what the shell command itself wrote to stderr.

### Template

Render a file by substituting `$VAR` and `${VAR}` references with environment variable values.

```yaml
- type: Template
  src: ./config/app.env.template
  dest: ~/.config/myapp/app.env
```

### Wait

Poll an HTTP(S) URL or TCP address until it responds, then continue.

```yaml
- type: Wait
  url: http://localhost:8080/health  # or TCP: localhost:5432
  timeout: 60s                       # optional, default: 30s
```

---

## Commands Configuration

Custom commands are defined in the `commands` array of a profile or repository `raid.yaml`. They become first-class `raid <name>` subcommands at runtime.

```yaml
commands:
  - name: deploy
    usage: "Build and deploy all services"   # shown in raid --help
    tasks:
      - type: Confirm
        message: "Deploy to production?"
      - type: Shell
        cmd: make deploy
    out:                   # optional — defaults to full stdout+stderr when omitted
      stdout: true
      stderr: false
      file: $DEPLOY_LOG    # also write all output here; supports $VAR expansion
```

**`name`** (required) — the subcommand name; e.g. `name: deploy` is invoked as `raid deploy`. Cannot shadow built-in names (`profile`, `install`, `env`, `doctor`, `context`, `help`, `version`, `completion`).

**`usage`** (optional) — short description shown next to the command in `raid --help`.

**`tasks`** (required) — the task sequence to run. All standard task types are supported.

**`out`** (optional) — controls output handling. When omitted, stdout and stderr behave normally. When present:
- `stdout` — show task stdout (default: `true` when `out` is omitted; set explicitly when using `out`)
- `stderr` — show task stderr (default: `true` when `out` is omitted; set explicitly when using `out`)
- `file` — additionally write all output to this path; supports `$VAR` expansion

**Priority** — when a profile and one of its repositories define a command with the same name, the profile's definition wins.

**Arguments** — any arguments passed after the command name are exposed as environment variables `RAID_ARG_1`, `RAID_ARG_2`, etc. and are available to all tasks in the command.

```yaml
commands:
  - name: deploy
    usage: "Deploy a service to an environment"
    tasks:
      - type: Shell
        cmd: ./deploy.sh $RAID_ARG_1 $RAID_ARG_2
```
```bash
raid deploy staging v1.2.3   # $RAID_ARG_1=staging, $RAID_ARG_2=v1.2.3
```

**Repo metadata** — every repository in the active profile is auto-exposed as `RAID_REPO_<NAME>_URL`, `RAID_REPO_<NAME>_PATH`, and `RAID_REPO_<NAME>_BRANCH`. The name is uppercased with non-alphanumerics replaced by `_` (so `my-api` becomes `RAID_REPO_MY_API_URL`).

```yaml
- type: Shell
  cmd: gh pr create --repo $RAID_REPO_MY_API_URL --base $RAID_REPO_MY_API_BRANCH
  path: $RAID_REPO_MY_API_PATH
```

---

## Best Practices

**Commit `raid.yaml` to each repo.** The command for running tests, applying a patch, or starting the proxy belongs in the repo — not in a wiki, a Slack thread, or someone's memory. Anyone with raid picks it up automatically.

**Use `commands` to codify team workflows.** Repeated operational tasks — patching, proxying, deploying, verifying — belong in `commands`. Anyone on the team can run `raid deploy` without knowing the steps. Use `task_groups` for reusable internal sequences that commands compose from.

**Gate destructive steps with `Confirm`.** Any task sequence that resets data, force-pushes, or modifies production should begin with a `Confirm` task to prevent accidental runs.

**Use `Print` to structure long sequences.** Clear section headers make install and deploy output readable at a glance.

**Keep profiles in a dotfiles repo.** Profile files reference your repos and environments. Storing them in a private dotfiles repo keeps them version-controlled and accessible across machines.

**Never commit secrets.** Use environment variable references or keep sensitive values in private profiles — never hardcode credentials in a committed raid file.

---

## FAQ

### What is Raid?

Raid is an open-source, cross-platform CLI tool that orchestrates development tasks, environments, and workflows across multiple Git repositories. Configuration lives in YAML files committed alongside the code, so every developer on the team runs the same commands the same way — no wiki archaeology, no setup scripts living on one person's laptop.

### How is Raid different from Make, Taskfile, or Just?

Make, Taskfile, and Just run tasks inside a single project. Raid is designed for **multi-repo** development environments: it clones repositories, merges a top-level profile with per-repo `raid.yaml` files, switches environment variables across every repo at once, and exposes custom `raid <cmd>` subcommands that anyone on the team can run. See [Why Raid?](#why-raid-vs-make-taskfile-just-and-docker-compose) above for a side-by-side comparison.

### Does Raid work on Windows?

Yes. Raid builds for macOS, Linux, and Windows (amd64 and arm64 where applicable). See [Installation](#installation) for platform-specific instructions.

### Where does Raid store its configuration?

Profiles are registered in a [Viper](https://github.com/spf13/viper)-managed config file. Persisted variables from the `Set` task live in `~/.raid/vars`. Per-repo `raid.yaml` files live at the root of each repository and are committed to version control alongside the code they describe.

### Can I use Raid with a monorepo?

Raid is optimized for multi-repo setups, but it works for a single repo too — commit a `raid.yaml` at the repo root and register it as a single-repo profile with `raid profile add ./raid.yaml`. No wrapping profile file required; the profile is named after the raid.yaml's `name` field and behaves like any other profile.

### How do I share profiles across my team?

Commit a `raid.yaml` in each service repository to share per-repo workflows — that's the primary mechanism. For team-wide profiles that span multiple repos, store them in a dotfiles repo or an internal shared repo and register them with `raid profile add <file>`.

### Does Raid support JSON Schema autocomplete in VS Code?

Yes. Raid's profile and repo schemas are published to [SchemaStore](https://www.schemastore.org/), so any editor that uses the schemastore catalog — VS Code with the [Red Hat YAML extension](https://marketplace.visualstudio.com/items?itemName=redhat.vscode-yaml), JetBrains IDEs, Neovim with `yaml-language-server`, Helix, and others — automatically associates `*.raid.yaml` and `raid.yaml` files with the correct schema. No manual `$schema` comment required.

### Is Raid production-ready?

Raid is in **active development toward v1.0**. Core functionality is stable enough to use today; a handful of v1-milestone refinements still ship additively before the v1 tag. See [Development Status](#development-status).

### How is "Raid" pronounced, and where does the name come from?

It's pronounced like the English word *raid* — as in a coordinated, objective-driven operation. The name reflects the tool's purpose: coordinating a group of repos to accomplish a single goal.

---

## Contributing

Contributions are welcome. See [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md) for details.

## License

Licensed under the **GNU General Public License v3.0**. See [LICENSE](LICENSE) for the full text.
