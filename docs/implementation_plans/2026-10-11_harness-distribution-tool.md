# Harness Distribution Tool — Task Board

> Created 2026-10-11. The harness distribution tool: one tool that holds four levels of agent
> configuration (organisation, team, project, personal), validates every change, and writes each
> level into the files an agent tool reads inside the repository. It records the architecture
> discussion of 2026-10-11 and the decisions that came out of it, so the next session does not
> restart it.
> Companion ADR: [compiler and linter, not a runtime](../decisions/2026-10-11_harness-tool-compiler-and-linter.md).
> References: [harness-management.md](../harness-management.md)
> (Q1, Q2, Q6), the [toolkit board](2026-10-10_agent-toolkit.md) (its D6), the
> [toolkit ADR](../decisions/2026-10-10_personal-toolkit-open-formats.md),
> [cmd/rein](../../cmd/rein/).
> Markers per the `implementation-plan` skill: 💬 discussed · 🟢 ready · 🔨 in progress ·
> ✅ done · ⏸️ deferred.

## The proposal as stated

A Go service on the developer's machine. `init` deploys the files an agent needs into a
repository (for Claude Code, `CLAUDE.md` and the `.claude/` tree) from four levels of
preferences — organisation, team, project, personal — merged into one file. A server holds the
levels; machines register with it; an update is pushed down to every relevant repository; a
workflow validates each request (rules, workflows, MCP servers, …). Every generated agent file is
gitignored and never enters the repository.

The assessment below keeps the four levels, the central validation and the generated files
inside the repository, and changes three mechanics: pull instead of push (D2), review as a
pull request on the source instead of a tool-native workflow (D3), and the project level
committed instead of gitignored (D4).

## Terms

- **Agent**: the program that reads the settings and acts, Claude Code, Codex and the like.
  Agents Rein is agent-agnostic; Claude Code is the first agent it writes for.
- **Harness**: everything an agent reads before it acts, instructions, rules, skills, tool
  servers, hooks, permissions and provider settings. The harness is what rein manages; the
  research document defines it the same way.
- **Agents Rein** (`agents-rein`, command `rein`): the product's name, decided 2026-10-15; it
  replaced `reins` (2026-10-12) because two AI projects on GitHub already carried that name,
  one with the same pitch. The thing you hold to steer a harnessed team. Domains
  `agents-rein.com`, canonical, and `agent-rein.com`, a redirect, both bought 2026-10-15.
  Module `github.com/Danidani23/agents-rein`, binary `cmd/rein`, home `~/.rein`, env
  `REIN_HOME`.
- **Product repository** (`ProductRepository`): the repository where this tool's own source lives
  and is built and released from. Nothing from any organisation ever goes there. Decided
  2026-10-12: this repository.
- **Org repository** (`OrgRepository`): the git repository an organisation links the tool to at
  setup. It holds the `declarations/` tree, with the organisation, team, project and user
  declarations, the labels and the exceptions. Every configuration change is pushed there, and
  the tool checks everything against it. For the pilot, a GitHub repository that the tool
  itself creates with `org create` (P2.7, P3.1).
- **Project repository** (`ProjectRepository`): any repository that holds software and has a
  project record in the org repository. It carries a manifest (organisation, project, pinned
  org-repository version) and the files the tool writes for it. The agent reads its instructions
  from this working tree, so the compiled output has to land here (D4). For the pilot, the
  siblings under `~/GitHub/dani`.

## Decisions

- ✅ **D1 — Who the tool is for.** Decided 2026-10-11 by the
  [ADR](../decisions/2026-10-11_harness-tool-compiler-and-linter.md): an organisation with many
  teams, with the personal toolkit in this repository as the pilot. The symlinks of
  [install.sh](../../toolkit/install.sh) stay the delivery on this machine; the tool adds the
  lint (B1) and the bake (B4) for repositories that leave it (the toolkit board's D6). Amended
  2026-10-14: P2.10 moves the links into `rein config`, which retires `install.sh`.
- ✅ **D2 — Pull at session start, not push from a daemon.** Decided 2026-10-11 (ADR, N1 and
  N2). A CLI run by a `SessionStart` hook or by hand; the org repository is git and
  "registering" is cloning it. Why: the root `CLAUDE.md` is read at launch and again only after
  `/compact` ([memory docs](https://code.claude.com/docs/en/memory#instructions-seem-lost-after-compact)),
  so a push into a running session is not seen until then, while settings files reload live
  ([settings docs](https://code.claude.com/docs/en/settings)), leaving a session half old and
  half new. A daemon also writes into every working tree and must be installed, kept alive,
  updated and secured. Every vendor pulls: managed settings at startup and hourly, marketplaces
  on update, Goose's allowlist on restart ([Q1](../harness-management.md#q1--how-dev-teams-receive-the-harness)).
  Amended 2026-10-28 by D47 and then D50: an app that stays resident owns the machine's state
  and, between sessions, pulls for the projects the developer chose; nothing pushes into a
  session.
- ✅ **D3 — A change to a level is reviewed as a pull request.** Decided 2026-10-11 (ADR, N3).
  The org repository is git; the approval is a pull request routed by CODEOWNERS, which the tool
  opens from `rein propose`. Review, history and blame come free; a tool-native workflow
  would re-implement them. The diagram [Propose a change to a level](#propose-a-change-to-a-level)
  shows it.
- ✅ **D4 — The generated files are gitignored in the project repository and regenerated by
  `sync`.** Decided 2026-10-11, option (b). The agent reads its files from the project
  repository's working tree, so the compiler's output must exist there on every machine; `sync`
  writes it and git ignores it. Committed, by `init`: the manifest, the `.gitignore` entries for
  the generated paths, and `.claude/settings.json` carrying the `SessionStart` hook that runs
  `sync` and the org plugin's marketplace and `enabledPlugins` entries. Organisation and team
  content travels as a plugin through managed settings and needs no file in any project
  repository. Consequences: a cloud session or a CI job needs the tool installed and network
  access to the org repository (O2), through a setup script or the committed hook; a client
  outside the organisation receives nothing but what the bake (B4) copies in, so the bake is the
  one deliberate exception to this decision; and the first session on a fresh clone depends on
  O1, whether a file the `SessionStart` hook writes is read in that same session. Option (a),
  committing the generated files, was the recommendation and was not chosen: derived files in
  every project's history, and churn on every project-level change.
  Amended 2026-10-15: a project repository carries no rein file at all, since agent settings
  are not repository settings. The manifest is gone; a clone is matched to its project record
  by fingerprint. The only footprint is a marked block that `sync` keeps in `.gitignore`, naming
  the generated paths and `.claude/settings.local.json`, which the user commits. The block opens
  with a comment saying that rein wrote it, that agent settings live outside this repository,
  and that the block is to be committed and not edited by hand. The
  `SessionStart` hook, the project-level hooks, permissions and plugin keys live in
  `.claude/settings.local.json`, written by `sync` and never committed, so they exist only in
  registered clones; rein owns the keys it writes and never removes the approvals Claude Code
  saved there. A fresh clone needs one explicit `rein sync`, which identifies the project by
  fingerprint and writes the rest. The personal level is delivered per project the same way, so
  two organisations on one machine never collide in `~/.claude/`; the placement `rein config`
  makes today is the interim until then (P3.1).
- ✅ **D5 — The tool merges guidance only; policy stays in the vendor's lock.** Decided
  2026-10-11 (ADR, N4). Permissions, bypass mode, MCP and model allowlists live in managed
  settings at the root-owned policy path, delivered by MDM, the admin console or the Claude apps
  gateway; the tool generates the drop-in file, or acts as the `policyHelper`, and never writes
  the policy path ([managed settings](https://code.claude.com/docs/en/managed-settings)). On a
  vendor switch the tool regenerates the guidance into the new tool's format and the policy into
  that tool's equivalent where one exists ([Q4](../harness-management.md#harness-portability-across-tools)
  lists what is portable and what is not).
- ✅ **D6 — Provider and gateway settings are declarations, not machine config.** Decided
  2026-10-15: the organisation level sets the default and a team or a project overrides it,
  unless the organisation marked it `required`. Which provider or gateway a project talks to,
  the model aliases and the allowed providers are policy of a level, so they belong in the org
  repository as a `providers`
  declaration kind at organisation, team or project level, `required` or `default` like any
  other, compiled into the vendor's `env` and model keys by P2.5. Never a token: the gateway URL
  travels, the credential stays in the user's keychain or environment. `rein config` holds
  nothing about providers, because a machine is not a level. Switching provider is then one
  change in the org repository that every project receives at its next sync; the routing itself
  stays the gateway's job (ADR, N5). The address grammar gains `providers`.
- ✅ **D7 — Public repository under Apache-2.0.** Decided 2026-10-15. The source is public so
  that the tap, the bucket, the install scripts and `go install` all point at one place and
  companies can adopt it without legal friction; `LICENSE` holds the Apache-2.0 text. Timing:
  after the pilot's first end-to-end run, so the first visitor sees something that works.
  Until then the repository stays private and `go install` serves its one user.
- ✅ **D8 — GitHub is the host; git stays host-neutral.** Decided 2026-10-16. Identity is the
  GitHub login, read from `gh` and never typed: the record keeps it exactly, `github:
  Danidani23`, for CODEOWNERS and pull requests, and the slug is its lowercase form, because
  macOS and Windows file systems are case-insensitive and GitHub logins are unique regardless
  of case, so no two accounts can share a slug. A proposal is a GitHub pull request, `review`
  runs in GitHub Actions with a GitHub secret, `org create` makes a GitHub repository, and
  `gh` is a prerequisite checked before any command that acts for a user. Amended
  2026-10-16: the host is a property of an organisation, `host: github` in its record, chosen
  at `org create` from a selector that lists the supported and the planned hosts, mirrored
  into the machine state per organisation so the right adapter is picked, and identity is
  per host; nothing about the host is configured on a machine (D10). What stays host-neutral
  is plain git, cloning
  and fetching, and the declarations, so a GitLab adapter can be added behind one interface
  later. Visibility follows GitHub's unit of access, the repository: everyone who can read an
  org repository sees every level, every proposal and every user level in it, so nothing
  private belongs in a user level, which `config` says; between organisations nothing leaks;
  a team that must hide its declarations from other teams would need its own repository.
- ✅ **D9 — No local config; the local state is a rebuildable cache.** Decided 2026-10-16.
  Identity comes from `gh` each time; the agent belongs to the user, so it lives in the user
  record in the org repository, defaulting to the agent found installed; the connected
  organisations are the clones under `~/.rein/orgs/`; a placement in the agent's home is
  rein's when its target is under `~/.rein/`, a copy on Windows carrying a marker file; the
  proposal ledger is `gh pr list --author @me`. What remains local is `state.yaml`, the
  active organisation when there are several and the project registrations for `sync --all`,
  both rebuildable from the clones and from `sync`. `connect`, `propose` and `org create`
  need the remote and fail without it; `sync` works offline from the clone and warns that it
  could not fetch. Until the org repository exists (P2.7), `config` stays as the bridge: it
  shows the identity from `gh`, places the user level from a remembered folder, and confirms;
  it is deleted when `org connect` can place the user level, so P2.7 moves ahead of P2.5.
- ✅ **D10 — No `config` command at all.** Decided 2026-10-16, finishing D9 at once instead of
  at P2.7. Identity comes from `gh` on every command that acts for a user, and a logged-out
  `gh` is the refusal, naming `gh auth login`. Which agents a project allows is a declaration
  of its levels, `agents`, allowed at organisation level and narrowed by a team or a project
  (P2.4); which of them a machine has is detected by their command on the PATH, so nobody
  configures an agent anywhere, and a person with two agents gets both. Content reaches the
  agent's home through `rein import <zip or folder>` into `~/.rein/imports/`, and from P2.7
  on from the org repository's clone, both in the home folder; a folder inside a git checkout
  is never remembered. `config.yaml` is gone; `state.yaml` is the one local file and holds
  the connected organisations, the active one, the clones, the projects, the placements and
  the imports. `rein reset` removes everything rein placed and `--all` forgets the machine.
  A placement may be replaced only by the same command from the same source, so re-importing
  an edited folder refreshes it and a different level that claims the same id is refused.
- ✅ **D11 — Import and export go through the org repository; existing settings are
  snapshotted, never adopted blindly.** Decided 2026-10-16. `rein import <zip or folder>` adds
  a level to an org repository, the user's own level by default, a team or project level when
  named, and goes through `propose`, so it is reviewed like everything else; `rein export`
  writes a level out of an org repository as a zip. Nothing reaches an agent except through
  `sync`, so the local import of 2026-10-15 is removed, and until `org create` and `sync`
  exist nothing of rein's reaches an agent, which is also today's state. At `org connect` rein
  snapshots the agent's home, and at `init` a clone's `.claude/` and `CLAUDE.md`, into
  `~/.rein/snapshots/<agent or project>-<time>.json`, path to content, harness paths only,
  never transcripts, memory or plugin caches: the record of what was there before rein, and
  the raw material for `rein migrate`, which later turns a snapshot into declarations with an
  agent's help and offers them through `propose`. Connect places nothing (D4). Order: P2.4,
  then P2.7 with the snapshot, then P2.5.
- ✅ **D12 — The mutation ledger, `restore` and `reset`.** Proposed 2026-10-16 from the user's
  model, reworded and confirmed 2026-10-19 with its storage: rein records every mutation it makes on
  this machine, in an agent's home (`~/.claude/`) and in a project clone, the working copy of
  a project repository where `sync` writes files; the org repository clone under
  `~/.rein/orgs/` is rein's own cache and not a mutation of anything the user owns. It records
  what it moved out, kept only in `~/.rein/snapshots/` as path to content and never in any
  repository, and what it placed in. `restore` removes everything rein placed and puts the
  moved-out files back, machine as before rein; `reset` restores first, then deletes the
  ledger, the snapshots, the clones and the registrations, so no placed file is ever
  orphaned. Storage, by the user: the ledger lives under `~/.rein/`; the removals, what rein
  moved out of an agent's home or a project clone, in one file with a section per agent, their
  contents in `~/.rein/snapshots/`; the inserts, what rein placed, in one file per
  organisation, so disconnecting or destroying an organisation takes its inserts with it.
- ✅ **D13 — The organisation's owner writes records directly.** Proposed 2026-10-16, confirmed
  2026-10-19. Teams
  and projects are records; the account that ran `org create` writes them to `main` while
  setting the organisation up, and branch protection exempts the owner for records only, since
  a pull request approved by its own author is ceremony. Declarations always go through
  `propose`. In `org create` it is the protection of `main` with administrators not enforced.
- ✅ **D14 — `init` commits the move-out itself.** Proposed 2026-10-16, confirmed 2026-10-19,
  reversing the
  "commits nothing" part of D4 for this one case. After the move-out the deleted paths are
  still tracked in `HEAD`, a `.gitignore` entry does not ignore a tracked file, and the
  generated files `sync` writes at those paths would show as modifications and could be
  committed by a careless `git add .`; a `git checkout .` would resurrect the old files. So
  `init` stages exactly the paths it touched, commits with a fixed message, verifies the
  commit, offers `--no-commit`, and on a failed commit reports, leaves the paths staged and
  records the clone as not committed; `sync` refuses to write at tracked paths until then.
  Pushing stays the user's.
- ✅ **D16 — Gateway, orchestration, services: one modular monolith behind interfaces.**
  Decided 2026-10-16, on D15. The gateway depends on the orchestration through one interface
  per area, `Organizations` and `Machine` today, `Projects`, `Review` and `Distill` to come,
  held by an `Orchestrator`; every method takes and returns plain data and never asks or
  prints, so a remote implementation can stand in for the local one if a backend ever
  exists, and the host is a port so leaving GitHub is an adapter. Interfaces for services
  only where an implementation is swapped or faked; the rest are concrete packages. `main`
  is the composition root. The three layers sit under `internal/app/` as `0_gateway`,
  `1_orchestration` and `2_services`, numbered to read in order, with `ports`, `adapters`,
  `architecture` and `version` beside them; Go accepts the names, the package names stay
  plain, and the import paths carry the numbers, which is the one cost accepted for the
  neatness. Refined by D17: the areas are services, and the orchestration keeps only
  workflows and queries. D18 removed the interfaces in front of the orchestration.
- ✅ **D17 — Services hold the single operations; the orchestration holds workflows and
  queries only.** Decided 2026-10-17 on the user's review of D16: `Organizations` and
  `Machine` in the orchestration were services wearing the orchestration's name. Now
  `2_services` has two kinds of package: the libraries (`address`, `declaration`, `lint`,
  `exchange`, `machine`), pure and stateless, and the services (`identity`, `organizations`,
  `clones`, `placements`), each owning one piece of state or one kind of side effect behind
  the ports and never importing another service. `1_orchestration` keeps what spans
  services: workflows, a list of steps each with its compensation, run by a saga runner of
  fifty lines that undoes the completed steps in reverse when one fails, Temporal's shape
  without Temporal, since a workflow engine brings a server and rein has none (ADR, N1); and
  queries, reads across services that change nothing. The gateway calls a service directly
  for a single operation (`org list`, `org use`) and a workflow for several (`org connect`,
  `org disconnect`, `reset`), and still sees interfaces only, held by
  `Orchestrator{Workflows, Queries, Organizations}`. The architecture test enforces the new
  rule: a service imports the ports and the libraries, never a sibling; the gateway imports
  no service package. The rules and where a new piece goes are written out in
  [docs/architecture.md](../architecture.md), with a local `architecture` skill pointing at
  it, so the document travels with the repository and the skill with rein.
- ✅ **D18 — One concrete orchestrator, no interface in front of it.** Decided 2026-10-18 on
  the user's question of 2026-10-17 why a `local` implementation exists when the orchestrator
  will never run anywhere else. The interfaces of D16 bought one thing, fakes for the
  gateway's tests, and nothing for a backend: if one ever exists the gateway calls it, and Go
  lets an interface be drawn around the concrete type that day with no change to it. So
  `Orchestrator` is a struct embedding `Services`, built by `orchestration.New`; the gateway
  calls `orchestrator.ConnectOrganization` for a workflow and `orchestrator.Organizations.List()`
  for a single operation. The identity gate moves to the gateway, `requireIdentity` in front
  of every command that acts for a user, like authentication at a gateway, and the workflows
  stop checking it themselves. The fakes for the ports become an adapter,
  `internal/adapters/fake`, shared by the tests of the services, the orchestration and the
  gateway, which now drive real code over a scratch home. Refusals become one library,
  `2_services/refusal`, that every layer raises and the gateway maps to exit 1 in one place,
  replacing the orchestration's `Refusal` and the gateway's own `commandRefusal`. The
  one-workflow-per-file test reads the methods of `Orchestrator`: each lives in `queries.go`
  or in `workflow_<name>.go`.
- ✅ **D19 — The machine state stays a YAML file that rein owns.** Decided 2026-10-18 on the
  user's question whether an easily editable file is common practice for state. It is, for
  config and for small single-writer state; the tools that chose a database did it for
  concurrent writers, size or integrity (the survey is [State storage](#state-storage)).
  Rein's state is small, has one writer, and `status` is its human view, so it stays
  `~/.rein/state.yaml`. With the ledger (D12) it stops being a rebuildable cache and becomes
  the only record of what rein moved out and placed, so from P2.15 on it is treated as the
  tool's file, not the user's: a header comment saying so, a `version` field for migrations,
  validation on load that refuses with a reason instead of misbehaving, atomic writes through
  a temporary file and a rename, a lock file against two rein processes, the previous copy
  kept before each write, and snapshot contents as files on disk indexed from the state,
  never inline. An embedded database is the fallback if concurrent writers appear, such as
  sync hooks from several agent sessions, or the ledger outgrows one file; that is a
  dependency decision against the cobra-and-yaml.v3 rule and gets its own ADR then.
  Superseded 2026-10-28 by D51: the state, the ledger and the snapshots move into an encrypted
  store that only the owner of D50 opens.
- ✅ **D20 — Every record rein writes carries the time it was written.** Decided 2026-10-19 by
  the user: a clean record is kept whether or not anything reads it yet, because a timestamp
  not stored when the work is done is history lost. First case: `connected_at` on the
  organisation in the state, set by `Register` from the service's clock; the ledger's entries
  (D12) follow. A time is stored as a time, never as a flag: `BecameActive` on the connect
  result stays a bool, because it answers whether this connect made the organisation active,
  which is what the gateway prints on.
- ✅ **D21 — Every generated file lives in the project clone; the agent's home holds nothing
  of rein's.** Confirmed 2026-10-19 when the hooks format seemed to put scripts into the
  home. `sync` writes `CLAUDE.md`, `.claude/rules/`, `.claude/skills/`, `.claude/hooks/<id>/`,
  `.claude/settings.local.json` and `.mcp.json` into the clone, gitignored and rewritten, the
  user level delivered the same way per project; the settings reference a hook script
  through the clone's own path, which Claude Code hands to hook commands as
  `CLAUDE_PROJECT_DIR`. Two organisations therefore never meet on a machine: each clone
  belongs to one project and each project to one organisation. The eleven links still in the
  user's `~/.claude/` are the removed `config`'s, which `reset` takes away.
- ✅ **D22 — Secrets by reference, told and checked, never asked or stored.** Decided
  2026-10-19. A declaration never holds a secret: a tool server's `env` and `headers` carry
  `${REIN_...}` references to variables of the developer's shell, every referenced variable
  starts with `REIN_` so a profile shows what rein's declarations need and nothing collides,
  and each is described under `variables` so the lint can demand it. The need is known per
  project, so `sync` ends by naming the variables that are not set and `rein status` repeats
  it per project as the health check. Rein never asks for a value: asking means storing or
  writing a shell profile. Rein itself holds no token either: it acts as the user through the
  `gh` login and the git credentials the user has, with exactly the user's access, so there
  is nothing per organisation to issue or revoke; a second account is `gh auth switch`, an
  enterprise host `gh auth login --hostname`. Consent is rein's own confirmations and the pull
  request review, not an SSH passphrase prompt. The judge's key follows the rule,
  `REIN_JUDGE_API_KEY` from the shell locally and from a repository secret in CI.
- ✅ **D24 — What sync owns, what it merges, what it leaves; imports per level.** Decided
  2026-10-20 from the user's two questions. Imports are a Claude Code and Gemini CLI thing,
  not a standard, so they are the Claude Code emitter's choice and an agent without them
  gets the same levels concatenated. Sync owns `CLAUDE.md`, `.claude/rein/`, `.claude/rules/`,
  `.claude/skills/`, `.claude/hooks/`, `.mcp.json` and the `hooks`, `permissions.deny` and
  `permissions.ask` keys of `.claude/settings.local.json`; every owned file is recorded with
  its hash and verified before `sync`, `restore` and `reset` and in `status`, a hand edit
  stops `sync` unless `--force` after a snapshot, and is kept by `restore`. Sync merges
  `permissions.allow`, keeping the developer's own entries unless a `deny` covers them, since
  Claude Code appends there on "always allow". Sync leaves `CLAUDE.local.md` alone, neither
  moved out by `init` nor generated, since it is the personal, uncommitted file the memory
  shortcut writes to. An initialised clone is a project clone, in code and in prose.
  Superseded in part 2026-11-28 by D80: `capture` takes `CLAUDE.local.md` in, distill places
  its sections at the developer's user level, and the agent may no longer write it.
- ✅ **D25 — Rein is a GitHub App; a login is the device flow and a token in the keychain;
  `gh` is no prerequisite.** Decided 2026-10-21 over three exchanges with the user, replacing
  the earlier "act through `gh`" direction. The app "Agents Rein" is registered once, under
  the user's account today, with the permissions rein needs on repositories: administration,
  contents and pull requests read and write, metadata read; its client ID,
  `Iv23liA2ozfi2MzGuobI`, is public and compiled in. `rein login` runs GitHub's device flow,
  shows a code and an address, and stores the token GitHub hands back, with its refresh token,
  in the operating system's keychain under the login, never in a file of rein's: macOS through
  the `security` command today, Linux and Windows later; a token file exists for tests and is
  chosen only by `REIN_KEYCHAIN_FILE`. No environment variable carries a token for a person;
  inside a GitHub Actions job rein accepts the job's own `GITHUB_TOKEN`, the one exception.
  Rein talks to GitHub's REST API itself and authenticates its git pushes and clones through
  its own credential helper, `rein git-credential`, which answers with the login's token and
  ignores the machine's git credential setup and any editor's askpass. The token acts as the
  user, so commits and pull requests are theirs and GitHub shows the app beside them. Several
  logins live side by side, one keychain entry each; every organisation remembers the login
  that connected or created it and acts with it, and `org create` and `org connect` ask which
  when several are logged in. The app must be installed on an account or organisation to
  reach its repositories; `org create` names the installation address when GitHub refuses.
  A GitHub Enterprise has its own registration, so the addresses and the client ID are
  overridable. `gh` is no longer required anywhere.
- ✅ **D29 — A release needs GitHub's check green on the commit it releases; the release
  commit is not checked again.** Decided 2026-10-24 by the user (Q6 S1, Q7 o). The tests on
  Linux, macOS and Windows gate a release instead of following it, and the release commit,
  which changes only `CHANGELOG.md`, is skipped by the check's path filter. P2.8 stands:
  the release is cut on the machine, with no release workflow and no secret on GitHub. A
  release workflow on the host waits for signing or a second maintainer; a `dev` branch
  promoted to `main` was declined: one branch, and the tags mark the releases.
- ✅ **D30 — Six package channels before rein is advertised.** Decided 2026-10-24 by the user
  (Q8 q): the Homebrew tap, the Scoop bucket, `.deb`, `.rpm` and `.apk` on every release,
  the AUR, winget and Nix through a NUR repository, each recognised by `rein update`. Later,
  when someone asks: `pkg` and `msi` for MDM, which need GoReleaser Pro
  ([MSI](https://goreleaser.com/customization/package/msi/), [Pro](https://goreleaser.com/pro/)),
  and Chocolatey, which needs the `choco` tool on the releasing machine
  ([docs](https://goreleaser.com/customization/chocolatey/)). Homebrew core once its
  notability bar is met: 75 stars, 30 forks or 30 watchers, three times that for a
  submission by the owner, and a repository at least 30 days old
  ([policy](https://docs.brew.sh/Acceptable-Formulae)).
- ✅ **D31 — The next agents: GitHub Copilot, OpenAI Codex, Cursor.** Decided 2026-10-24 by the
  user (Q9 t). With Claude Code they are the top four of the Stack Overflow 2026 survey and of
  JetBrains' 2026 survey ([findings](../harness-management.md#which-agents-developers-use)).
  Google's agents and OpenCode follow them. Each is designed on its item and approved before
  it is built.
- ✅ **D47 — A check the operating system schedules tells what changed between sessions.**
  Decided 2026-10-28 by the user (Q19 S1, Q20 M1, Q21 a), after three gaps they named: a long
  session receives a change only at `/clear`, the session-start sync tells nobody, and rein's
  checks wait for a session. Every minute the system's scheduler (launchd, a systemd user
  timer, Task Scheduler) starts a short `rein` run. It compares the clones' rein folders and
  the agent's home with the ledger, asks every few minutes whether each organisation's main
  branch moved, syncs only the projects the developer chose, and tells each new finding once
  as a notification of the operating system. Automatic sync is off until the developer turns
  it on, for every project or chosen ones, from the CLI or the page. Nothing calls the run,
  so it is not the daemon D2 turned down; it amends D2. The
  [ADR](../decisions/2026-10-28_a-scheduled-check-between-sessions.md). P5.
  Superseded 2026-10-28 by D50: the check runs inside the app, every minute while it runs, and
  tells its findings as the app's notifications; the system's scheduler is not used.
- ✅ **D48 — The automatic-sync setting is kept in the machine's state, per project clone.**
  Decided 2026-10-28 by the user (Q22 a). It concerns this machine's clones, and a change
  applies at once. Turned down: the developer's user level in the organisation's repository,
  which would follow them to every machine but make each change a pull request, at a level
  that holds the agent's settings, not rein's. P5.2. Amended 2026-10-28 by D51: kept in the
  encrypted store with the rest of the machine's state.
- ✅ **D49 — The check is turned on and off by a command the developer runs.** Decided
  2026-10-28 by the user (Q23 a). rein writes nothing into the system's scheduler unasked.
  Turned down: turning it on at `rein login` or the first `rein init`. P5.3. Superseded
  2026-10-28 by D50: the check runs while the app runs, and the app starts at login when the
  developer turns that on.
- ✅ **D50 — An always-running app owns the machine; the CLI, the hook and the tool server ask
  it.** Decided 2026-10-28 by the user (Q26, Q29 a), who holds that the best experience is
  worth an app: an icon in the menu bar or tray, notifications with buttons, a window of its
  own, a start at login. Wails v3.0.0, released 2026-10-26, makes the pages of `rein ui` that
  window without a frontend build. One owner per machine opens the store and holds its key,
  and serves the `Orchestrator` on a Unix socket in rein's home. Clients send HTTP with JSON,
  progress comes back as server-sent events, the questions stay in the CLI, and every request
  carries the protocol's version. The check of D47 runs inside the app. The app is built and
  signed on each operating system; `rein` stays one build without cgo. Turned down: each
  program opening the store itself, since the CLI would then need a key an agent can fetch the
  same way; a native app per operating system; a system service under an account of its own.
  Supersedes D47 and D49, amends D2 and D45. The
  [ADR](../decisions/2026-10-28_an-always-running-app-owns-the-machine.md). P6.
- ✅ **D51 — The machine's state lives in an encrypted bbolt store that only the owner opens.**
  Decided 2026-10-28 by the user (Q28 c, Q33 a, Q34 b), to keep agents and people from writing
  into it. An embedded database has no users of its own, so the key is the protection: every
  value is encrypted with AES-GCM from the standard library. On macOS the key lives in the
  app's own keychain section, readable by the signed app alone; elsewhere it lives where rein
  keeps secrets today, which stops accidents, not a program set on reading it. The state, the
  ledger and the snapshots move in; the organisations' clones, the proposals and the files sync
  writes stay files. On macOS the GitHub tokens and the providers' keys move into the app's
  keychain section too, since today any program that asks `security` for the token gets it.
  Supersedes D19. The [ADR](../decisions/2026-10-28_the-machine-state-in-an-encrypted-store.md).
  P6.2, P6.6.
- ✅ **D52 — Without the app, `rein` itself is the owner, without a window.** Decided
  2026-10-28 by the user (Q30 a, Q32 a). Over SSH, in a dev container or in a cloud session
  the app cannot run, since on Linux it needs GTK and WebKit. There the CLI starts `rein` in an
  owner mode at its first request, and it exits when idle. It runs no check, so on those
  machines the session-start sync stays the trigger. Turned down: a third program for those
  machines. Same ADR as D50. P6.1.
- ✅ **D53 — What removes or overwrites, asked from the command line, is confirmed in the
  app.** Decided 2026-10-28 by the user (Q31 a): a reset of a project or of the machine, and a
  sync with `--force`. An agent can type the command but cannot confirm it. Without the app,
  the terminal question asks as today. Whether Touch ID or Windows Hello can stand behind the
  confirmation is checked when it is built. Turned down: confirming every change, or none.
  Same ADR as D50. P6.4.
- ✅ **D54 — The owner, the store and the app come before the rest of P4.** Decided 2026-10-28
  by the user (Q35 a). P4.3 and P4.9 first, then P6.1 to P6.4, then P4.4 to P4.8 as the app's
  pages, so the pages move to the owner once, not twice. Placed by the agent with it: P5's
  remaining items go with the app, whose check they are, and the release (P6.5, P6.6) follows
  once the app works. Amended 2026-10-28 by the user (Q39 a): P4.9 moves after P6.3, with the
  rest of P4, since nothing in P6 needs it.
- ✅ **D55 — The owner runs the whole command; `rein`, the hook and the tool server relay it.**
  Decided 2026-10-28 by the user (Q38 a), who wants every command to run in the background
  process so that it decides when an agent and a person collide. The client sends the command
  line, its folder, its environment and whether it runs in a terminal, relays input and output
  and Ctrl-C, and ends with the owner's exit code, as `ssh` does. Each command's code and tests
  stay as they are; what is shared by the whole process today becomes per command: the folder,
  the environment and what Ctrl-C stops. Turned down: one call per operation, 47 call sites
  rewritten, which would let the owner see only pieces of a command. Amends D50 and its
  [ADR](../decisions/2026-10-28_an-always-running-app-owns-the-machine.md). P6.1.
- ✅ **D56 — When commands collide, the owner decides by four rules.** Decided 2026-10-28 by the
  user (Q40 a). R1, reads never wait. R2, changes run one at a time in the order they arrive,
  and a waiting command says what it waits for. R3, a request identical to the running one
  joins it and receives its result. R4, what removes or overwrites waits for the app (D53).
  Turned down: today's wait of 5 seconds, then a refusal. P6.7, P6.4.
- ✅ **D57 — `rein` and the owner talk HTTP over the socket, from the standard library.**
  Decided 2026-10-28 by the user (Q41 a). The command travels as JSON; the owner answers
  `101 Switching Protocols`, and the connection carries the two-way stream as frames. Turned
  down: gRPC, which needs a code generator outside Go, a module that lists 22 direct
  requirements, and its own way to reach a Unix socket on Windows, while every client is rein
  itself. Same ADR. P6.1.
- ✅ **D58 — A command the page offers is the CLI's workflow, its progress the shared view.**
  Decided 2026-10-29 by the user (Q46 a), asking that the page and the CLI call the same thing.
  Login is a workflow whose first step reports GitHub's code and page as a detail, which the
  terminal prints and the run page shows with a button; the page adds only the button that
  starts it. Turned down: a login page of its own, which repeats the glue, and the page
  running `rein login` and showing its terminal output. P4.8.
- ✅ **D59 — A command that waits for the developer waits without the machine lock.** Decided
  2026-10-29 by the user (Q47 a). The wait for GitHub's approval at login takes minutes and,
  since D56, every change would queue behind it; the lock is taken only to keep the token.
  P4.8.
- ✅ **D60 — Every page follows one rule, and what both sides say lives in one package.**
  Decided 2026-10-29 by the user (Q48 a). What a command will do is a query returning data,
  the run a workflow reporting through progress, and every sentence the CLI and the page both
  show lives in `internal/app/0_gateway/wording`; the reset's and the sync's moved there
  first. [architecture.md](../architecture.md) rule 15. P4.4 to P4.9.
- ✅ **D61 — An account is a host account rein acts as, and it stays when logged out.**
  Decided 2026-10-30 by the user (Q52 a, Q54 a), from the first start of the app: before
  anything else, a developer adds an account, choosing its host and logging in. "Account",
  not "user", since a user is a level of an organisation's declarations (D27). The state
  keeps each account with its host, its login there and when it was added; its token stays in
  the keychain under the login (D25). Logging out deletes the token and keeps the account,
  shown as logged out; logging in again renews it. Removing an account is refused while an
  organisation acts with it, naming each one and `rein org disconnect`. The host is chosen
  from the list `org create` shows: GitHub, and GitLab listed as planned and refused. The
  flag that names one becomes `--account`. P7.2.
- ✅ **D62 — Every account is shown at once, and the account is a filter.** Decided 2026-10-30
  by the user, replacing the profile of Q55 b after Q56 a, Q57 a and Q58 a. There is no
  active account: the window and the commands show every account's organisations and
  projects, and each list can be narrowed to one account, the choice travelling in the
  page's address as the organisation's does. The folder or the organisation decides which
  account acts (D25); where nothing decides, as at `org create` and `org connect`, the only
  account acts or rein asks which. The app's check covers every account. Turned down: a
  profile that hides the other accounts, which the CLI has no counterpart of and which would
  leave the session hook of another account's projects refused. P7.2, P7.3.
- ✅ **D63 — What needs you is one list, and the red count is its length.** Decided 2026-10-30
  by the user (Q53 a). An account logged out, a confirmation waiting, a new release of rein
  and each open finding of the check; each item names its account, or none for the machine,
  and leaves the list once resolved. One query feeds the Notifications page and `rein
  notifications`; the menu bar shows the count in red, and the window's menu beside
  Notifications. Turned down: counting unread notifications, which stay counted after the
  thing is fixed. P7.3, P7.4.
- ✅ **D64 — rein starts at login, always, and its menu bar menu is Open and Quit.** Decided
  2026-10-30 by the user. The app registers itself as a login item at its first start;
  macOS lists it under System Settings, General, Login Items, where it is turned off
  ([SMAppService](https://developer.apple.com/documentation/servicemanagement/smappservice)).
  P7.1.
- ✅ **D65 — Every page has an action bar.** Decided 2026-10-30 by the user, the bar in place
  of a dropdown the same day (Q60 a), its actions as squares the same day (Q62 a). A bar under
  the top bar, in view while the page scrolls, holds the page's title and, under it, what can
  be done on the page as a whole, each the workflow or service method the CLI calls (D58,
  D60): a square with an icon and a short name, the longer hint shown on hover and on
  keyboard focus; one that undoes work, such as a reset, drawn apart. A page without an
  action of its own shows its title alone, so every page has the same frame. What concerns
  one row, such as Sync on one project, stays on the row. Turned down: an Actions dropdown
  beside the title, which hides what can be done until it is opened; an icon alone, which
  some actions here have none people read the same way for, and whose hint a touch screen
  never shows. The icons are [Lucide](https://lucide.dev)'s, ISC licence, kept beside them.
  P7.5.
- ✅ **D66 — An Agents page lists every coding agent rein knows of.** Decided 2026-10-30 by
  the user (Q67 a, Q68 a, Q69 a). Claude Code, whose settings rein writes, and the five planned
  in [concepts](../concepts.md), Codex, Cursor, GitHub Copilot, Gemini CLI and OpenCode, each a
  small pill with its logo, the installed ones highlighted; installed means its command is on
  the PATH, as its maker's documentation names it. The logos are Simple Icons', each its
  maker's trademark, used only to name the agent; Codex, which Simple Icons does not carry,
  shows a terminal and its name. `rein agent list` prints the same list. Turned down: a filter
  by agent in the top bar, since an agent decides nothing about who acts and a machine has
  few. Writing the settings of another agent is its own phase, not this page. P7.6.
- ✅ **D67 — Organisations get a page of their own.** Decided 2026-10-30 by the user (Q63 a). A
  menu entry lists the connected organisations under the account filter, each with its
  repository, the account it acts with, whether it is the active one and its projects; its
  action bar creates and connects one, each row uses or disconnects it, and each leads to its
  own page with its teams, projects and labels, later its declarations (P4.5). The table
  leaves This machine. P4.7, reshaped.
- ✅ **D68 — Home first, and nothing else until an account is logged in.** Decided 2026-11-01
  by the user (Q70 a, Q71 a, Q72 a). Home is the first menu entry and where the logo leads;
  This machine moves to its own address. While no account of this machine is logged in, none
  added or every one logged out, Home shows only the way in, a login per host for the first
  account or one per account to log in again, every other menu entry is inactive and every
  other page leads back to Home; only what a login and a waiting command need stay open, the
  run that shows the host's code and the window's confirmations. With one account logged in
  and another logged out, the window works and Notifications names the logged-out one (D63).
  Logged in, Home counts what rein knows, each count leading to the page that lists it, under
  the account filter (D62): what needs you, the accounts, the organisations, their teams and
  projects, the declarations their repositories hold by kind, the proposals waiting and the
  agents installed. Every count reads this machine's state and the organisations' clones as
  they are, never the network. Turned down: counting what sync wrote into the clones (Q72 b),
  which This machine shows per project; keeping This machine and Agents open while logged out
  (Q71 b), since `rein status` and `rein reset machine` stay in the terminal. P7.7.
- ✅ **D69 — The next release is v2.0.0, cut once the six items waiting for your check are in.**
  Decided 2026-11-18 by the user (Q77 a, Q78 b). `org create` and `org connect` took `--login`
  until v1.3.0 and take `--account` since the accounts (D61); the rename is marked as breaking
  in a commit of its own, so `reinctl release` raises the major version. Turned down: keeping
  `--login` as a hidden deprecated alias for a v1.4.0 (Q78 a); releasing main now, the six
  items in a later release (Q77 b). The release waits for P7.5, P4.9, P7.6, P4.7, P4.10 and
  P7.7 to be checked in the app and committed, and for an upgrade from v1.3.0 tried in a
  scratch home, since the first start moves the state, the ledger and the snapshots into the
  encrypted store (P6.2) and v1.3.0 reads none of them afterwards. It ships the CLI alone;
  the app follows with P6.5. P7.8.
- ✅ **D70 — The login's code is a step of its own, and a running step turns.** Decided
  2026-11-18 by the user (Q83 a, Q84 a, Q85 a), after a login whose code went unseen: it stood
  in a small grey sentence under the first step. On the page, the code GitHub gives is its own
  step between asking for it and waiting for the approval, shown large with Copy and Open
  GitHub and how long it holds, and only once it has come, so nothing leads to GitHub's page
  before there is a code to type there; the first step's sentence and its Open go. Every
  running step shows a spinner in place of its dots. `rein login` in a terminal keeps its line
  with the code. Turned down: a box above the steps (Q85 a chose the step); the spinner on the
  login alone (Q83 b). It goes into v2.0.0 (Q84 a). P7.9.
- ✅ **D71 — The menu holds pages only; a running action shows as a bar.** Decided 2026-11-19
  by the user (Q86 a), after the menu's entry for the last action read as a second login
  beside Accounts and, named by a repository's address, ran past the menu. While an action
  runs, every page but its own shows a slim bar under the top bar, its name, "is running" and
  a link to its steps; once it has ended the bar is gone, and Notifications keeps what still
  needs you. A long name ends in an ellipsis and shows whole on hover; Connect is named by
  the repository alone. Turned down: the entry set apart below a line and labelled as an
  action (Q86 b); leaving it (Q86 c). P7.10.
- ✅ **D72 — A slug and a status are columns of their own, and every value has a planned
  length.** Decided 2026-11-19 by the user (O1, O2, answering Q87), after the Organisations
  page showed `dani` twice, its name over its slug, and a repository ran past the table. A
  table gives the slug and the status (active, or connected) columns of their own, so each
  reads as a value; the organisation's page does so for its teams and projects. Every value a
  page shows has a planned length, 32 characters for a name, a slug, an account, a team, a
  project or a label, 48 for a folder, a file, an address or a repository, 64 for a
  description; a longer one is cut with an ellipsis, a path at its start so its own folder or
  file stays in view, and shown whole on hover. A message, such as a warning, a step or an
  outcome, stays whole. A repository shows its owner and name, its host left to the link.
  P7.11.
- ✅ **D73 — `rein lint` leaves out what git ignores.** Decided 2026-11-19 by the user (Q88 a),
  after `task app:try`'s scratch home under `.tmp/` held a clone of an org repository whose
  skills read as duplicates of this repository's own: 20 warnings. Inside a git repository,
  lint skips each path git ignores, a folder ignored whole at once; a folder outside one is
  linted whole, as before. Turned down: moving the scratch home out of the repository (Q88
  b); leaving the warnings (Q88 c). P7.12.
- ✅ **D74 — Rein reads the project settings of Antigravity, Devin Desktop and Windsurf, and
  `AGENTS.md`.** Decided 2026-11-22 by the user (Q90 a), after `init` in a product
  repository's clone found nothing to move out of its `.agents/` and `distill` had no
  snapshot to work on. Besides Claude Code's paths, rein reads in a project Antigravity's
  `.agents/` with the legacy `.agent/`, `_agents/` and `_agent/`; Devin Desktop's `.devin/`
  and Windsurf's `.windsurf/`, which Devin Desktop still reads and whose rule and workflow
  format Antigravity shares; and `AGENTS.md` with Devin Desktop's `AGENT.md`,
  `AGENTS.local.md`, `.devin/global_rules.md` and the legacy `.windsurfrules`. Each tool
  family is a read-only source naming its files for `init` and `capture` and its converter
  for `distill`; rein still writes only Claude Code's files. The agents' homes follow
  through `org connect`'s snapshot. The makers' layouts:
  [findings](../harness-management.md#antigravitys-and-devin-desktops-settings). Turned down:
  Antigravity's `.agents/` alone (Q90 b); Cursor's and Copilot's folders now, each a format of
  its own (Q90 c). P8.1, P8.11.
- ✅ **D75 — Other agents' settings become rules and skills by their trigger.** Decided
  2026-11-22 by the user (Q91 a). `always_on` becomes an always-on rule and `glob` a rule
  with `paths` from its `globs`. `model_decision` and `manual`, and a rule with a
  `description` but no `trigger`, become skills with that description, since a skill is what
  Claude Code loads when its description fits or runs as `/name`. A rule without frontmatter
  becomes an always-on rule, with a note that Antigravity never loaded it. A workflow becomes
  a skill under its own name, so `/name` still works, its description written by the
  distiller or taken from its first heading or paragraph; `.claude/commands/` become skills
  the same way. `trigger`, `globs` and every other field outside the specification are
  removed with a note naming it and its value, as for skills today. Turned down: everything
  as rules, which would load `model_decision` and `manual` into every session (Q91 b). P8.2.
- ✅ **D76 — `init` moves out every known agent's files, and refuses an agent rein cannot
  write for.** Decided 2026-11-26 by the user (Q95 a, Q100), as the layout already said:
  `init` moves out every known agent's files committed in a repository, whichever agent is
  chosen ([one agent per clone](#one-agent-per-clone)). Rein is where all of an
  organisation's agent settings live; someone who keeps using Antigravity gets its files from
  rein once rein writes them, after Copilot, Codex and Cursor (D31). When the clone's agent,
  the one the project pins, the one installed or the one the developer picks (D32), is one
  rein cannot write for yet, `init` and `sync` refuse before their first change, naming it,
  so nothing is moved and nothing needs undoing; sync's note "no compiler for … yet" becomes
  that refusal. A source rein only reads (D74) never makes sync refuse. Turned down:
  snapshotting another agent's files and leaving them in place (Q89 a); bringing
  Antigravity's writer forward (Q95 b). P8.3, P8.4.
- ✅ **D77 — `rein capture` takes in the settings rein did not write.** Decided 2026-11-26 by
  the user (Q97 a, Q98 a, after Q92). In an initialised clone, `capture` finds the files in
  every known layout that rein did not write, judged by sync's record of what it wrote rather
  than by folder, since rein itself will write `.agents/skills/` for Codex (P2.41); it
  snapshots them, moves them out and commits that once, then goes on into `distill` when it
  took anything in and stops where you review the proposal, since `propose` refuses while a
  conflict is open. In a clone not yet initialised it refuses and names `rein init`, which
  binds and then runs it, so a fresh clone gets from one command to a proposal ready for
  review. On an initialised clone it replaces `reset project` and `init` again, which cost two
  commits. `rein status` and the app's check (D50) report "N agent settings outside rein in
  <project>" as a notification leading to it. Turned down: `init` taking them in on a bound
  clone (Q92 a); `reset project` then `init` (Q92 c); the names `collect`, `adopt`, which
  already means adopt or build in this repository's question, and `scan`, which reads as
  look-only (Q97 b to d); stopping at the snapshot (Q98 b); a third command up to the pull
  request (Q98 c). P8.3.
- ✅ **D78 — Settings are found by their layout, by simple signs, and by the distiller's look
  at the file names.** Decided 2026-11-26 by the user (Q96 a). The known layouts are a table,
  one row per agent's files, and each layout rein learns is a row (F1). Simple signs flag what
  no row covers, listed as "looks like agent settings, not recognised" and never moved:
  Markdown whose frontmatter has a key agents use, such as `trigger`, `globs`, `alwaysApply`
  or `applyTo`, and folders named `rules`, `workflows`, `commands` or `skills` inside a
  dot-folder (F2). The distiller, which already receives the names of the files the
  repository tracks and never their contents, names the ones it takes for agent settings,
  reported and never moved (F3). Turned down: no model (Q96 b); a model reading the
  repository's contents, which would send them to its provider, cost more as the repository
  grows, answer differently between runs and still need a layout to convert what it found
  (Q96 c). P8.1, P8.2.
- ✅ **D79 — Sync refuses settings files rein did not write.** Decided 2026-11-26 by the user
  (Q101 a). Sync stops, as for a hand edit, when a file in a known layout that rein did not
  write is in the clone, committed or not, naming the files and `rein capture`; at session
  start that is one line and the session runs on the last sync's settings, since the hook
  never fails a session. Files found only by the simple signs (D78) stay warnings, so a guess
  never blocks sync, and `--force` no longer keeps such files in place in a snapshot. Built
  after `capture`, since the refusal is only fair once one command clears it. Turned down:
  `--force` syncing past them as today (Q101 b); a line and a notification only (Q101 c).
  P8.5.
- ✅ **D80 — A developer's settings for one project: `onlyForProjects` at the user level,
  and `CLAUDE.local.md` taken in.** Decided 2026-11-28 by the user (Q102 b, Q105 a, Q106 a,
  Q110 a). Every setting goes through rein, personal ones included: a developer keeps them,
  moved to their own user level, where the organisation sees them and only they load them,
  since resolve adds a user level only for the developer who syncs. A user-level declaration
  may carry `onlyForProjects`, beside `applyIf` and `doNotApplyIf`, naming the projects it
  holds in; it ranks as the user level, so the organisation, the team and the project still
  win over it. Lint refuses the field at any other level, where the project level does that
  job, and refuses a project that does not exist. `capture` takes in `CLAUDE.local.md`, and
  Devin Desktop's `AGENTS.local.md` alike (Q111 a); distill places each of their sections at
  the user level under `onlyForProjects` with the project by default, at the project level
  when it helps everyone, or drops it; strict sync (D79) counts both files. The agent may no
  longer write them: the deny list covers them as it does rein's other files, the `rein`
  skill says a personal setting for one project is proposed with `onlyForProjects`, and the
  hand-edit refusal stops pointing at `CLAUDE.local.md`. Supersedes D24's
  leaving `CLAUDE.local.md` alone. Turned down: leaving the file the developer's (Q102 a); a
  folder per project under the user's folder, a new level through resolve, lint, the layout
  and propose (Q105 b, Q106 b); such settings on the machine only, unchecked against required
  rules and lost with it (Q105 c); leaving the file writable for the agent (Q110 b). P8.6.
- ✅ **D81 — `init` creates the project without a terminal too.** Decided 2026-11-22 by the
  user (Q93 a), after a run needed `rein project create` before `rein init`, since `init`
  without a terminal can only bind to a project that exists. `init` takes `project create`'s
  flags, `--name`, `--team`, `--label` and `--description`, and creates and binds in one go
  when no project record carries the repository's fingerprint, as it already offers on a
  terminal and as init from the page (P4.6) plans. Turned down: leaving it, with a word in the
  help (Q93 b). P8.7.
- ✅ **D82 — The git state of rein's clones: uncommitted and unpushed, local only.** Decided
  2026-11-26 by the user (Q99 a). For each registered project clone, the Projects page and
  Notifications show uncommitted changes and commits not yet pushed, from a local `git status`
  in the app's check (D50), with no fetch and no network. Rein's own commits not yet pushed,
  such as the move-out of `init` or `capture`, and the files it left for you to commit, such
  as a document from `propose`, are called out, since until they are pushed the teammates
  still get the old files. Behind, commits on the remote the branch lacks, is not shown: it
  needs a fetch per clone over the developer's key. Turned down: the general form with a
  regular fetch (Q99 b); leaving it to a tool such as [gita](https://github.com/nosarthur/gita)
  (Q99 c). P8.8.
- ✅ **D83 — `rein project remove` takes the developers' settings for the project with it.**
  Decided 2026-11-27 by the user (Q107 a, Q108 b). Removing a project is a command of its own,
  which rein lacks so far: `project create` and `project edit` exist, and `reset project`
  only reverses `init` on one clone. Its pull request removes the project's record and its
  declarations, deletes each user-level declaration whose `onlyForProjects` names only that
  project and takes the name out of a longer list; CODEOWNERS asks each developer concerned to
  review the change to their own folder, and nobody has to write anything. Lint keeps a
  project that does not exist an error. Turned down: refusing while a developer's setting
  names the project, as `label remove` refuses a value a project carries (Q107 b); leaving
  the settings to load nowhere, lint only warning (Q107 c); building the removal later (Q108
  a). P8.9.
- ✅ **D46 — The page offers every command a person runs, through one pattern.** Decided
  2026-10-27 by the user (Q14 R1, Q15, Q16 G2). Each command becomes a form asking what the
  CLI asks, a preview of what will change, a confirmation, its steps as they run with a
  Cancel that undoes, and the result. Left out are the commands no person runs: `mcp`, `ui`,
  `git-credential` and `sync --hook`. `key set` stays in the terminal, so a key never enters
  a page. The commands are grouped by page: This machine, Projects, Organisation,
  Declarations, Proposals. Init finds its folder through a folder browser rein serves, since
  a browser does not tell a page where a chosen folder lives. The verb for undoing `init` is
  `reset project` (D36). P4.2 to P4.8.
- ✅ **D45 — `rein ui`: a third gateway in the binary, served to the browser.** Decided
  2026-10-27 by the user (Q6, Q8, Q9 B1). Members with rein see one organisation at a time,
  switch between the connected ones, and run commands from the page, resolving a
  distillation's conflicts among them; reviewers stay on GitHub (D3). The page calls the one
  `Orchestrator` as `cli` and `mcp` do. It is not a daemon (D2), and it does not run the CLI
  in the background, which would mean parsing text written for a person, with no way to
  answer a command's questions. It opens in the browser rather than a native window, which
  would need a C toolchain and a frontend build on every operating system. Standard library
  only. A Mermaid diagram of a change's reach in each pull request was offered and declined;
  the bulk sync asked for in the same conversation is `rein sync --all`, which exists. The
  [ADR](../decisions/2026-10-27_rein-ui-a-gateway-served-to-the-browser.md). P4. Amended
  2026-10-28 by D50: the pages become the window of the app, which is the resident process
  this decision turned down; the gateway stays for the browser.
- ✅ **D44 — A provider's key lives in the developer's keychain.** Decided 2026-10-26 by the
  user (Q59 KS1). `providers.yaml` names the variable, never the key (D22, D42); the key itself
  goes into the operating system's keychain with `rein key set`, through standard input, beside
  the GitHub token (D25), so it lies in no shell profile. The distiller reads the keychain first
  and the environment second, where CI's secret store puts it. The keychain is macOS's until
  Linux and Windows follow, as for the tokens. P2.55.
- ✅ **D43 — Kimi Code CLI is the fifth agent.** Decided 2026-10-26 by the user (Q47 q), after
  the three of D31. Its instructions are `AGENTS.md`, its skills `.kimi/skills/` or
  `.agents/skills/`, and it reads tool servers only from `~/.kimi/mcp.json` and hooks only
  from `~/.kimi/config.toml`, both the user's
  ([docs](https://moonshotai.github.io/kimi-cli/llms-full.txt),
  [MCP](https://moonshotai.github.io/kimi-cli/en/customization/mcp.md),
  [hooks](https://moonshotai.github.io/kimi-cli/en/customization/hooks.md)), so a project's
  tool servers and hooks have no place in a clone. P2.53.
- ✅ **D42 — Kimi and DeepSeek serve as the distiller's provider, through the `api` backend.**
  Decided 2026-10-26 by the user (Q47 p). Both offer an endpoint speaking Anthropic's Messages
  API ([DeepSeek](https://api-docs.deepseek.com/guides/anthropic_api); Moonshot's
  `https://api.moonshot.ai/anthropic` documented only by third parties so far,
  [apidog](https://apidog.com/fr/blog/kimi-k2-5-claude-code-integration)), which is the `api`
  backend D23 named. The organisation's `providers` declaration and that backend are built
  ahead of `rein review`, which keeps P2.13; the README says which providers the distiller
  can use. DeepSeek has no agent of its own to support
  ([Verdent](https://www.verdent.ai/guides/deepseek-coding-plan-2026)). P2.52.
- ✅ **D41 — `rein status` starts with the project you are in.** Decided 2026-10-26 by the user
  (Q48 s, Q51 x for its load line). Run inside a clone it shows that project first: its address
  and team, labels, the agent `sync` writes for, its settings counted by kind with the rules
  split into always on and by path, the size of what loads into every session and of the
  skill listing, sync's files, and its proposals; then the machine, the organisations and the
  other projects. P2.50.
- ✅ **D40 — Labels say what a project uses, and a lift says whom it reaches.** Decided
  2026-10-26 by the user (Q51 x). The website's distillation lifted a skill and a rule to the
  whole organisation without labels, so the Go CLI resolves them, and `opentofu` could never
  reach the website: its label is `kind:infrastructure` and `kind` takes one value. So: a
  `stack` category of several values names what a project uses, seeded for a new
  organisation; the distiller may add a category and says whether it takes several values; a
  lift to the organisation or a team names its `applyIf` or says in `everywhere` why it holds
  for every project; a lift keeps reaching the project it came from, which carries its label;
  the brief lists the organisation's projects with their labels; `distill` and the pull
  request name the projects each lifted declaration reaches. OpenTofu and Terraform are one
  (the user): `stack:opentofu` covers both, and the `opentofu` skill holds the rules of both.
  P2.49.
- ✅ **D39 — Whatever is committed to the org repository arrives as a pull request; what a
  person writes, as a proposal first.** Decided 2026-10-24 by the user (Q31, Q33, Q34 R1).
  Settings, their moves and removals, and the team, project and label records are written
  into a `proposal-<id>/` folder the developer can edit, and `rein propose` sends it: no more
  pull requests opened straight from `declaration edit` and `declaration remove`, and no more
  unreviewed pushes to `main` from `team create`, `team edit`, `project create`,
  `project edit` and the label registry. What `rein` writes for itself, `init`'s binding,
  is a pull request it opens directly; the clone works at once, other clones find the
  project once it is merged. A protected `main` that requires pull requests then refuses
  nothing. `org create`'s first commit stays direct: before it there is no `main`. P2.46 to
  P2.48.
- ✅ **D38 — Apache 2.0 stays; the name is what is protected.** Decided 2026-10-24 by the user
  (Q27 K2). Anyone may use, change and sell `rein`, a fork included, but not under the names
  "rein" or "Agents Rein": the licence grants no use of the licensor's names beyond describing
  where the work comes from ([LICENSE](../../LICENSE), section 6). FSL-1.1-ALv2 and PolyForm
  Shield were weighed and declined: either would end the open-source licence and with it
  Homebrew core and the easiest path through a company's legal review.
- ✅ **D37 — A breaking change raises the major version, before 1.0 too.** Decided 2026-10-24
  by the user (Q23 U2). `reinctl`'s rule stands, so the scoped reset (D36) makes `rein` v1.0.0.
- ✅ **D36 — One reset verb with an explicit scope.** Decided 2026-10-24 by the user (Q22 Z1).
  `rein reset project`, this clone or `--path`, replaces `rein restore`; `rein reset machine`
  replaces `rein reset`; `rein reset` alone refuses and names the two, no silent default for a
  destructive command. `rein org destroy` stays under `org`. P2.45.
- ✅ **D35 — Every agent knows its settings come from `rein`, in four layers.** Decided
  2026-10-24 by the user (Q18 G1): a plain always-on line in every generated instructions
  file; the `rein` skill for every agent; a mechanical block on editing the generated paths
  where the agent has one, Claude Code's deny rules and the Cursor CLI's, while Codex's
  sandbox already keeps `.codex` and `.agents` read-only
  ([docs](https://learn.chatgpt.com/docs/agent-approvals-security)) and Copilot has none; and
  `sync` naming every file under the settings folders that `rein` did not write. P2.43.
- ✅ **D34 — `distill` cuts a harness into units of one concern, and the distiller shapes
  each.** Decided 2026-10-24 by the user (Q13 M1, Q17 E1, Q14, Q16, Q19 J1). `CLAUDE.md` and
  rule files are cut at their `##` headings, a path-scoped rule's paths going with every part;
  a skill stays whole unless the distiller splits one that mixes concerns into well-defined
  skills, as the user put it (corrected 2026-10-24); the model, called the distiller in `distill`, may
  cut further and regroup, by whole verbatim lines only, adding no text but a name, a
  description, a heading, a line naming what a unit replaces and a line pointing at a
  document. `rein` checks that every source line is kept, moved to a document, dropped as a
  repeat of a named declaration, or held in a conflict. The distiller selects and never writes
  a setting's text, so there is no `merge` (Q28): a unit that would add to an existing setting
  is marked `overlaps` and points at it, and changing that setting is the developer's own
  edit. A unit becomes a rule, always on or
  path-scoped, a skill, or a document for the project's repository. A conflict blocks
  `propose` until it is resolved: `drop`, `override`, refused against a `required`
  declaration, or `amend` the existing one. A document is knowledge a human contributor needs
  too, such as architecture or a style guide: it belongs in the project's repository, versioned
  with the code, not in the org repository. It is a candidate of kind `document` with its
  content and a path the distiller proposes from the repository's tracked Markdown, which the
  developer may change; `propose` writes it into the clone uncommitted, never over an existing
  file, and says what to commit. Each document comes with a rule pointing at it, always on or
  path-scoped, so every agent learns of it through its own instructions file; `sync` warns
  when a pointer names a file the clone lacks. P2.44.
- ✅ **D33 — Codex's TOML through a module, its ADR first.** Decided 2026-10-24 by the user
  (Q12 T1). `rein` writes `.codex/config.toml` and reads Codex's trust records from
  `~/.codex/config.toml`; reading another tool's file by scanning lines would break on its
  first unusual formatting. Built with P2.41.
- ✅ **D32 — One agent per clone at a time, chosen by the developer.** Decided 2026-10-24 by
  the user (Q11, Q15 V1). Each agent gets its own native files, and no clone holds two
  agents' generated files, so no agent reads anything twice. A project or the organisation
  may pin the agent or restrict the allowed ones; with none set, the one installed agent is
  used, and `rein` asks when several are. A switch is one `sync`, which removes the previous
  agent's files and writes the new one's: nothing generated is committed. A second agent in
  the same clone gets nothing from `rein`, only what it reads of the chosen agent's files on
  its own. The [layout](#one-agent-per-clone).
- ✅ **D28 — `rein mcp` on the official Go SDK, the first module beyond cobra and yaml.v3.**
  Decided 2026-10-23 by the user (R52 b). A dual-era MCP server by hand would chase a
  specification that changed its shape within a year; the SDK tracks it. Every further module
  is an ADR first. The [ADR](../decisions/2026-10-23_mcp-gateway-on-the-official-sdk.md).
- ✅ **D27 — One organisation per repository, so its folders leave it out; a user level is a
  level of the organisation.** Decided 2026-10-22 by the user on the first look at the org
  repository on GitHub. The layout is `declarations/organization.yaml`, `labels/`, the
  organisation's own declaration folders, `teams/<slug>/`, `projects/<slug>/` and
  `users/<slug>/`, with no `organizations/<slug>/` folder, since `org connect` refuses a
  repository with more than one organisation anyway. Addresses keep `organizations.<slug>` in
  front, since a machine connected to several org repositories must read every address
  unambiguously, and the user level moves under it, `organizations.<org>.users.<user>`,
  because it lives in that organisation's repository and a person with two organisations has
  one in each. The address library maps between the two: `Path` drops the first pair,
  `FromPath` adds it back from the record at the root. No migration: the pilot started again
  on the new layout; `rein migrate` stays on the board for repositories that will exist.
- ✅ **D26 — Rein never deletes a repository.** Decided 2026-10-21 by the user. Deletion is the
  one irreversible act, so rein never asks for the scope and never calls it: a failed `org
  create` leaves the empty repository and says so, a rerun with the same name adopts an empty
  repository, and `org destroy` (P2.9) becomes "disconnect, forget, and print the deletion
  command for you to run". The clones under `~/.rein/orgs/` stay rein's to delete.
- ✅ **D23 — The judge's backends, and the organisation's provider wins.** Decided 2026-10-19.
  One judge port with two backends: `api`, an endpoint speaking Anthropic Messages or OpenAI
  Chat Completions, which covers vendors, gateways and private inference, with the model and
  the key's variable name in the `providers` declaration, and the only backend CI can use;
  `agent-cli`, the agent a developer already has run headless, `claude -p` today, other
  agents' CLIs later as adapters of the same port, on the developer's subscription. An IDE
  without a headless command is not a backend; such an organisation declares an API. An
  organisation that declares a provider gets it used everywhere, locally and in CI, so
  verdicts are comparable and the data goes where it decided; one without gets the
  developer's `agent-cli` locally and a refusal in CI that names what to declare. Distill
  follows the same rule, with `--judge agent-cli` as the local override. Two wire formats are
  enough for now.
- ✅ **D15 — Hexagonal layout now.** Decided 2026-10-16: a pure core and replaceable adapters,
  with a port only where a second implementation is plausible: the host (GitHub, later
  GitLab), the agent (Claude Code, later the planned ones), the repository (git), state and
  snapshots, the prompter, the judge. `cmd/rein`, `internal/cli` as the driving adapter,
  `internal/app` for the use cases, `internal/domain` with no I/O, `internal/ports`,
  `internal/adapters/{github,git,claudecode,localstate,terminal}`. Distill is a pure domain
  function, snapshot in, declarations out, with the model-assisted pass behind the judge port.
  Nothing is a service in the process sense (ADR, N1). The move is mechanical and happens
  before P2.4 so no use case is written against the wrong seams.

## Design

Decided in the 2026-10-11 discussion unless marked open. The ADR's B1 and B2 are built from this.

### Address and context path

- An **address** says where a declaration is stored: `organizations.{org}.skills.{id}`,
  `organizations.{org}.teams.{team}.skills.{id}`,
  `organizations.{org}.projects.{project}.skills.{id}`, `users.{user}.skills.{id}`. The last
  two segments are the kind and the id. Ids are lowercase letters, digits and hyphens, so an
  address splits on dots without ambiguity.
- A **context path** says what to resolve for one repository on one machine: the organisation
  and the project from the nearest manifest, found by walking up from the working directory as
  git finds `.git`, the user from the machine, the teams from the project record. It is
  assembled at sync time and never committed as a whole.
- A **declaration** is the unit: a skill, a rule, an MCP server, a hook, a permission set, a
  label category, an exception, a project record or a user record. Each has an address, a kind
  and a schema; the schema is what the lint checks.

### Identity and naming

Decided 2026-10-12 for organisations, teams, projects and users. An entity that can be renamed
carries three things:

- **`id`**, a UUID, generated at creation and never changed. It is the identity for every
  reference that lives *outside* the org repository and cannot be rewritten by a commit there:
  the manifest in a project repository, the local state on a machine, telemetry.
- **`slug`**, the address segment and folder name, lowercase letters, digits and hyphens, for
  instance `dani`. It is the identity for every reference *inside* the org repository: addresses,
  skip lists, exceptions, CODEOWNERS. A slug stays readable in paths, diffs and reviews, which a
  UUID would not. Renaming a slug is a tool verb, like `label rename`: the tool rewrites every
  reference in one commit, and the UUID lets a manifest or a machine that still carries the old
  slug resolve the entity anyway.
- **`name`** and **`description`**, free text, changed at will. Renaming here breaks nothing.

The manifest in a project repository therefore carries the organisation's and the project's
`id` and `slug`; the tool resolves by `id` and shows the `slug`. Declarations such as skills,
rules and MCP servers keep a slug only: every reference to them lives inside the org repository,
so a rename rewrite is always complete.

### Storage tree of the org repository

Projects sit beside teams, not under them: a project record references its teams, so a team can
be added or removed without moving files, and several teams can work on one project.

```text
declarations/
  organizations/<org>/
    organization.yaml               id, name, description, minimum_rein_version
    providers.yaml                  the distiller's endpoint and key variable (D42), optional
    labels/<category>.yaml          one file per category, listing its labels
    exceptions/<id>.yaml
    skills/  rules/  mcpservers/  hooks/  permissions/
    teams/<team>/
      team.yaml                     id, name, description
      skills/ ...
    projects/<project>/
      project.yaml                  id, name, description, teams, labels, fingerprint, path
      skills/ ...
  users/<user>/
    user.yaml                       id, name
    skills/ ...
```

Users keep their declarations here too: everyone is part of the organisation, every change is in
one history, and the lint can see a personal declaration shadowing a required one. A person
in several organisations keeps one user level per organisation (C1, decided 2026-10-15), so
each organisation lints it against its own rules; `export` and `import` copy a user level
across. CODEOWNERS
makes each user the reviewer of their own folder and the referenced teams the reviewers of a
project folder; the tool can emit that file from the records.

### Labels

- Labels are a registry, not free text. A category is a declaration,
  `organizations.{org}.labels.{category}`; a label is referenced as `category:value`, for
  instance `language:go`. Categories are seeded with defaults (`language`, `kind`, `data`, and
  `stack` for what a project uses, of several values, since D40) that the organisation edits. Organisation level only to start.
- `label create`, `label rename` and `label delete` edit the category files. Rename rewrites
  every reference in one commit; delete is refused while a reference exists.
- A project's effective labels are its own plus those of its teams and of its organisation.
- Detecting labels from repository contents is parked: [F1](../future-ideas.md#L8).

### Selectors, enforcement, skip lists and exceptions

- A declaration carries `applyIf` and `doNotApplyIf`, lists of labels. `doNotApplyIf` wins;
  `applyIf` means any of the listed labels; no `applyIf` means everywhere (P2.4, 2026-10-20).
  The fields live in a rule's frontmatter, in the YAML of a tool server, a permission set and
  a hook, and in a skill's `metadata` as `rein-apply-if`, `rein-do-not-apply-if` and
  `rein-enforcement`, string-valued as the Agent Skills specification demands.
- Every declaration has an enforcement, `required` or `default`; unmarked means `default`. A
  lower level may skip a `default` declaration or replace it with one of the same id. It cannot
  skip or redeclare a `required` one.
- A team or project may keep a skip list, `skip` on its record, the addresses of declarations
  above its level. It is honoured for `default` declarations. For a `required` declaration it
  is honoured only through an exception.
- An exception is a declaration at the owner's level, `organizations.{org}.exceptions.{id}`
  or a team's, `exceptions/<id>.yaml` with `declaration`, `grantee` (a team or a project),
  `reason`, `until` and `created_at`. An expired exception is a lint error and the
  declaration applies again. `rein resolve --project <slug>` shows what a project resolves,
  what was skipped and through which exception, and the problems that would make `sync`
  refuse.

Contradictions between levels, and what guarantees what (2026-10-15):

- **Structured policy is proven, not read.** Permissions, hooks, tool servers and providers are
  data, so the compiler and the lint decide contradictions mechanically: a team `allow` that an
  organisation `deny` covers, a provider outside the organisation's allowed list, a hook that
  replaces an organisation hook, a lower redeclaration of a `required` id are all errors, and
  the harness is not written until they are gone. What the organisation must hold at any price
  goes into the vendor's own lock, managed settings, where no level below can touch it (D5).
- **Prose is ordered, not proven.** Two rules in words under different ids can still disagree,
  and no lint reads meaning. The compiler writes the resolved instructions in level order,
  organisation first, each level under its own heading, with a generated preamble that tells the
  agent the precedence: a higher level's `required` rule wins over anything below it. Claude
  Code's `/doctor prompt-audit`, which looks for contradictory instruction files, is the review
  tool for the rest, and a model-judged consistency check in CI is a later option (Q6, evals).

### Declaration formats: tool servers, permissions, hooks

Decided 2026-10-19 with P2.18. Every declaration carries the selector fields above,
`description`, `applyIf`, `doNotApplyIf` and `enforcement`; these three kinds add their own.
Built in `declaration` (`ParseToolServer`, `ParsePermissionSet`, `ParseHook`) and checked by
the lint with their addresses.

A tool server, `mcpservers/<id>.yaml`, mirrors the `.mcp.json` entry Claude Code, Cursor and
VS Code share, so the compiler copies it. `transport` is `stdio` with a `command` and `args`,
or `http` or `sse` with a `url`. Secrets never appear: `env` and `headers` values reference
variables of the developer's shell as `${REIN_...}`, each described under `variables` (D22);
a literal that looks like a token, an unprefixed reference or an undescribed one is an error.

```yaml
description: GitHub through the official MCP server
applyIf: []
enforcement: default
transport: stdio
command: npx
args: ["-y", "@modelcontextprotocol/server-github"]
env:
  GITHUB_PERSONAL_ACCESS_TOKEN: ${REIN_GITHUB_TOKEN}
variables:
  REIN_GITHUB_TOKEN: a fine-grained token with contents:read, made at github.com/settings/tokens
```

A permission set, `permissions/<id>.yaml`, names the agent whose rule syntax it uses, since
permission strings are an agent's own and no translation exists; the compiler emits it for
that agent alone. `format: claude-code` is the one this build knows; its rules are `Tool` or
`Tool(specifier)`, and an allow a deny in the same set covers is dead and an error, as in a
settings file.

```yaml
description: Never rewrite history or force-push
enforcement: required
format: claude-code
deny:
  - "Bash(git push --force*)"
  - "Bash(git reset --hard*)"
allow:
  - "Bash(go test*)"
```

A hook runs code on every developer's machine, so it is a folder like a skill,
`hooks/<id>/hook.yaml` with its script beside it, and `run` names a file in that folder,
never a path. `sync` places the folder into the project clone under `.claude/hooks/<id>/`
and the settings it writes point at the placed script (D21); the review flags hooks first.
`event` is one Claude Code fires; `matcher` and `timeout_seconds` are optional.

```yaml
description: Format Go files before each commit
applyIf: [language:go]
enforcement: default
format: claude-code
event: PreToolUse
matcher: "Bash(git commit*)"
run: run.sh
timeout_seconds: 30
```

### Review of prose policies

Decided 2026-10-15. Prose contradictions are semantic, so no lint reads them; a judge model is
the gate, before merge. Four rules make it precise and affordable:

1. **Judge the compiled harness, not the tree.** A contradiction can only exist between
   declarations that reach the same project at the same time. For a change, `rein review`
   resolves every affected project and gives the judge, per project, the text an agent would
   read, with each declaration's level, id and enforcement marked. A team change affects that
   team's projects; an org change affects every project, which covers the downstream direction
   at no extra cost. Identical resolved texts are deduplicated.
2. **The rubric is the hierarchy, and every finding names the structured fix.** A lower rule
   may add to or narrow an upper rule, never widen or negate it. Against a `default` upper
   rule the fix is to redeclare that id at the lower level, an explicit override; against a
   `required` rule the fix is an exception at the owner's level. The judge says which applies
   and quotes both sentences, so conflicts move out of prose into mechanisms the lint proves.
3. **Two severities.** A contradiction is a required status check and blocks the merge. A
   tension, two rules a reader might misread together, is advisory and never blocks. On any
   cross-level finding the CI requests review from the upper level's owners, whom CODEOWNERS
   would not involve since the change touches only the lower level's paths.
4. **Keep the judge honest.** Findings are structured and quoted. A fixture set of known
   contradictory and compatible pairs runs against the judge whenever the rubric changes. The
   judge's model and provider are an organisation setting under D6, so it runs through the
   organisation's gateway, never with a token in CI.

`rein propose` runs the review locally before opening the pull request; the org repository's
CI runs it as the required check (P2.13). At runtime the compiled harness keeps its precedence
preamble, and `/doctor prompt-audit` per clone is a later drift check.

### Resolution order

1. Read the organisation and the project from the manifest, the user from the machine, the
   teams from the project record.
2. Collect declarations from the organisation, each referenced team, the project and the user.
3. Drop those whose selectors do not match the project's effective labels.
4. Apply skip lists, checking exceptions and their end dates.
5. Resolve the same kind and id across levels: a lower `default` replaces; a lower redeclaration
   of a `required` is an error; the same id from two teams is an error unless the project
   resolves it.
6. Emit per vendor (ADR, B3).

### Project record, identity and init

- Identity is the address. Since 2026-10-15 no manifest is committed: a clone is matched to its
  project record by fingerprint across the connected organisations (D4 as amended).
- The fingerprint is the set of root commit hashes reachable from the default branch, sorted.
  It matches a clone that has no manifest yet and feeds the inventory. Several roots occur when
  unrelated histories were merged. A project record also carries its `path` inside the
  repository, `.` for the root, so several projects can share one monorepo: two records with
  one fingerprint and one path are a lint error, and identity falls back to the manifest.
- A changed fingerprint, after a merged history or a rewrite, is reported by `sync` as drift
  with an offer to update the record through `rein propose`.
- A clone whose fingerprint matches a project record in two connected organisations is refused
  by `sync`, which names both; `rein init --org <slug>` binds it to one, recorded in local
  state, never silently to the active organisation (C2, decided 2026-10-15).
- `init` refuses a folder without `.git` and, since 2026-10-15, commits nothing: it creates or
  matches the project record, records the fingerprint once a root commit exists, extends
  `.gitignore` with the marked block and reports that change for the user to commit, writes
  `.claude/settings.local.json`, and runs the first sync. Re-running init is safe.
- `localPath` is per machine and lives in local state, never in the record.

### Slot map for Claude Code

Where each kind of declaration lands, by level. Facts from the Claude Code docs read on
2026-10-11: a plugin carries skills, commands, agents, hooks, MCP and LSP servers, output styles
and only two settings keys, `agent` and `subagentStatusLine`; it never loads a `CLAUDE.md`
([plugin components](https://code.claude.com/docs/en/plugins/components)). Plugins declared in a
project repository's settings do not install in cloud sessions, while plugins from server-managed
settings do ([cloud environments](https://code.claude.com/docs/en/cloud-environments#what-carries-over-from-your-setup)).
So organisation and team content travels as plugins enabled by managed settings, and project
content is written as plain files into the working tree, which every kind of session reads.
Everything in the "Project" column is gitignored and written by `sync` (D4 as amended
2026-10-15); the one committed trace is the marked block in `.gitignore`.

| Kind | Organisation | Team | Project | User |
|---|---|---|---|---|
| Always-on prose rule | managed `claudeMd` key, or the managed `CLAUDE.md` at the policy path | a section of the generated `CLAUDE.md` | a section of the generated `CLAUDE.md` | `.claude/rein/user.md`, imported by the generated `CLAUDE.md` (D24); `CLAUDE.local.md` is taken in by `capture` (D80) |
| Path-scoped rule | `.claude/rules/org-<id>.md` with `paths:` | `.claude/rules/<team>-<id>.md` | `.claude/rules/<id>.md` | `~/.claude/rules/<id>.md` |
| Skill | baseline plugin `skills/<id>/` | team plugin `skills/<id>/`, invoked as `/<team>:<id>` | `.claude/skills/<id>/` | `~/.claude/skills/<id>` (the toolkit's links today) |
| Subagent | baseline plugin `agents/` | team plugin `agents/` | `.claude/agents/<id>.md` | `~/.claude/agents/` |
| Hook | managed settings `hooks` | team plugin `hooks/hooks.json` | `.claude/settings.local.json` `hooks`, uncommitted | `~/.claude/settings.json`, not touched by the tool |
| MCP server | `managedMcpServers` in the drop-in, HTTPS only, OAuth or header auth | team plugin `.mcp.json` | `.mcp.json`, with `${VAR}` for secrets; interactive sessions ask once per server (O3) | `~/.claude.json` user scope, not touched by the tool |
| Permission rule | managed drop-in `permissions`, with `allowManagedPermissionRulesOnly` when locked | `.claude/settings.local.json` `permissions`, uncommitted | same file | `.claude/settings.local.json`, Claude Code's own, not touched by the tool |
| Model and provider | managed drop-in `env` and `availableModels` | not applicable | `.claude/settings.local.json` `env`, uncommitted | not applicable |
| Plugin enablement | managed `extraKnownMarketplaces` and `enabledPlugins` | same keys, the team plugin | `.claude/settings.local.json`, the `SessionStart` hook that runs `sync` | not applicable |
| Label, exception | not emitted; they decide what the other rows contain | | | |
| Project record | | | the manifest, committed; file name decided in P2.4 | |

Three rules the table implies:

- No generated file is committed (D4 as amended 2026-10-15). The hook, the plugin keys and the
  team and project hooks, permissions and `env` live in `.claude/settings.local.json`, which
  `sync` writes and Claude Code keeps out of git; the only committed trace is the marked block
  `sync` keeps in `.gitignore`.
- The policy drop-in (`managed-settings.d/<org>.json`) is emitted for the MDM and holds the
  "Organisation" column's managed keys. For cloud sessions the same keys go into server-managed
  settings, since the policy path does not reach them.
- A project in a subdirectory of a monorepo gets the "Project" column under its `path`; Claude
  Code loads that `CLAUDE.md` on demand and discovers `.claude/rules/` recursively.
- A file written by the startup hook is read only from the next session on (O1). So on the run
  that creates the files, `sync` also prints the always-on content to stdout, which Claude Code
  adds to that session's context ([hooks docs](https://code.claude.com/docs/en/hooks)). Later
  runs print nothing, because the files are already there when the session starts.

### Exchange format

Decided 2026-10-15. Agent settings travel between people and machines as a zip in rein's own
layout, never in an agent's: one level in the declarations layout, `rules/<id>.md` and
`skills/<id>/`, later `mcpservers/`, `hooks/`, `permissions/` and `providers/`, with no owner
baked in, because the receiver places it as their own level. A manifest, `rein-export.yaml`,
carries the format version, the kind of level, whose it was, the source, the time, the tool
version and a hash per file. The export's identity is the hash over its files, so the same
content has the same identity whenever it was written. From the toolkit layout, the global
instructions become `rules/global.md`, a rule without `paths:` that loads in every session.

`rein import` verifies the manifest and every hash, lints the level, and adds it to the org
repository through `propose` (D11); nothing is placed on the machine. The placement rule that
`sync` inherits, decided 2026-10-15 after an import silently re-pointed a link another command
had made: a command replaces only what the same command placed before from the same source,
and reports `replaced`; anything else at a target is refused.

### Where each thing is stored

| Store | Holds | Rule |
|---|---|---|
| Org repository | every declaration: labels, exceptions, project and user records included | shared truth, reviewed, with history |
| Project repository | committed: only the marked block in `.gitignore`; present but ignored: every generated file and `.claude/settings.local.json` (D4 as amended) | about this repository; `sync` rebuilds everything from the org repository and the fingerprint |
| Local state on the machine | user identity, clone paths, a cache of the org repository, last sync, drift cache | about this machine; no tokens, git's credential helper does auth |

### Commands and local state

Decided 2026-10-14. The verbs of `rein`, and the two files it keeps on a machine.

- There is no setup command (D10). Every command that acts for a user reads the active GitHub
  account from `gh` and refuses when it is logged out. Exempt, because they run where no user
  exists: `lint`, which CI runs on the org repository, `status` and `version`.
- `rein org create` (interactive, P2.7), `org connect <remote>`, `org list`, `org use <slug>`,
  `org disconnect`, `org destroy`. Disconnect removes the local registration and clone without
  touching GitHub; destroy deletes the repository after an explicit confirmation, which only an
  owner should ever do.
- The active organisation decides only where commands without a repository context go: `init`
  for a new project, `propose`, `label`. An initialised project is bound to the organisation its
  manifest names, so `sync` never depends on which organisation is active.
- `rein init` binds the current repository to a project record of the active organisation,
  creating the record when it is new, with the clone's fingerprint; then it runs the first sync.
  Agents Rein commits nothing; the marked block it adds to `.gitignore` is the user's commit.
- `rein sync` syncs the current repository: it matches the clone to its project record by
  fingerprint across the connected organisations, writes the hook and the project settings into
  `.claude/settings.local.json`, keeps the marked block in `.gitignore`, headed by a comment
  that says rein wrote it and asks for it to be committed, reporting when it changed it, and
  rewrites the generated files. Refused with "run rein init" when no record matches. `--all`
  syncs every project registered on this machine; `--project <slug>`, repeatable, a selection;
  `--report` prints drift. A fresh clone is registered on its first sync, which is how the
  inventory fills.
- `rein propose` delivers a change to the org repository as a pull request, which is the
  proposal itself (D3): its creation time orders proposals, its state is the status, its thread
  holds the review. Every value has a flag; without flags and with a terminal it asks, in
  order: the level, listed from the active organisation's clone; the kind; the id, validated
  and unique at that level; the enforcement and the selectors, chosen from the label registry;
  the content, in `$EDITOR` on a template with the frontmatter pre-filled, or from `--file`.
  Then it lints, runs `rein review`, and if nothing blocks: a branch named
  `propose/<level>/<kind>/<id>-<hash>`, one commit, a push, and the pull request through `gh`,
  with the lint and review summary in its description. The result is the pull request URL.
  The hash is the content hash of the declaration. `rein propose list` shows the ledger with
  each proposal's state read through `gh`. No proposals folder and no status file exist in the
  org repository: those would be a second pull request system (decided 2026-10-15).
- `rein review` takes a diff and judges it per the [review design](#review-of-prose-policies);
  a resolved harness whose hash it already judged is not judged again.
- `rein import <zip or folder> [--level <address>]` adds a level to the active organisation's
  repository through `propose`, the user's own level by default (D11); `rein export <address>
  [--out <path>]` writes a level of an org repository as the [exchange format](#exchange-format).
  Both wait for P2.7.
- `rein reset` removes every placement rein ever made in an agent's home; `--all` also forgets
  the organisations, deletes their clones and the project registrations, leaving the machine
  as before rein.
- `rein lint <path>`, `rein label create|rename|delete`, `rein uninstall`, `rein reset`,
  `rein version`, `rein update`.

One file under `~/.rein/`, the folder overridable with `REIN_HOME` (D10):

- `state.yaml`, a rebuildable cache (D9): the connected organisations (UUID, slug, git remote)
  and which one is active, the clone path of each org repository under
  `~/.rein/orgs/<uuid>/`, the registered project repositories on this machine with clone path,
  address, fingerprint and last sync, every link or copy placed into `~/.claude/`, so
  `reset` removes exactly those, and the imports. Never a secret: git's credential helper
  and `gh` hold the tokens. The proposal ledger is `gh pr list --author @me` on the org
  repository.

### State storage

Decided as D19, superseded on 2026-10-28 by D51. What comparable tools do with their config and
state, read 2026-10-18:

| Tool | File | Format | Hand-edited? | Source |
|---|---|---|---|---|
| gh | `~/.config/gh/config.yml`, `hosts.yml` | YAML | yes, and by `gh config` | [gh config](https://cli.github.com/manual/gh_config) |
| kubectl | `~/.kube/config` | YAML | yes, and by `kubectl config` | [Organizing cluster access](https://kubernetes.io/docs/concepts/configuration/organize-cluster-access-kubeconfig/) |
| Docker CLI | `~/.docker/config.json` | JSON | yes | [docker CLI reference](https://docs.docker.com/reference/cli/docker/) |
| Claude Code | `~/.claude/settings.json`, `.claude/settings.json` | JSON | yes | [Claude Code settings](https://code.claude.com/docs/en/settings) |
| cargo | `.crates.toml`, `.crates2.json` in the install root | TOML, JSON | managed by cargo | [cargo install](https://doc.rust-lang.org/cargo/commands/cargo-install.html) |
| Terraform | `terraform.tfstate` | JSON | no: `serial` and `lineage` guard it, a lock, `terraform state` for surgery | [State](https://developer.hashicorp.com/terraform/language/state), [locking](https://developer.hashicorp.com/terraform/language/state/locking), [state push](https://developer.hashicorp.com/terraform/cli/commands/state/push) |
| Nix | `/nix/var/nix/db/db.sqlite` | SQLite | no | [Nix glossary](https://nixos.org/manual/nix/stable/glossary) |
| chezmoi | `~/.config/chezmoi/chezmoistate.boltdb` | BoltDB | no: `chezmoi state` inspects and resets it | [chezmoi state](https://www.chezmoi.io/reference/commands/state/) |
| git | `.git/config`; `.git/index` | INI; binary | config yes; index no | [index format](https://git-scm.com/docs/index-format) |

The pattern: config, the user's intent, is text and hand-edited; state, the tool's record of
what it did, is text while it is small and has one writer, and becomes a database for
concurrent writers, size or integrity. Rein's `state.yaml` is state, and once the ledger
(D12) lives in it, the only record of what rein did to a machine. The consequences are D19
and P2.23: it stays YAML, rein owns it, and it is guarded like Terraform's rather than
edited like gh's.

### What the lint checks

Schema per kind; skill name equals folder; description length; unique id within a level; every
`applyIf`, `doNotApplyIf` and project label a registered label; every skip list entry resolving
to an address; every skip of a `required` backed by a live exception; no exception without a
reason, a warning without an end date; no `allow` matching an organisation `deny`; MCP server
URLs on the allowlist; no `CLAUDE.md` inside a plugin; no personal declaration shadowing a
`required` one; two project records with one fingerprint and one path; every organisation, team,
project and user record carries a valid, unique UUID `id`, and a rename keeps it.

### One agent per clone

Decided 2026-10-24 (D32) for P2.40 to P2.42. A clone holds the generated files of one agent at
a time, in that agent's own format, so no agent reads anything twice. Which agent: the one the
project or the organisation pins; else the developer's choice among the allowed ones,
remembered with the clone in the state; else the one installed agent, and `rein` asks when
several are, refusing without a terminal and naming the flag. A switch is one `sync`: the
previous agent's files come out, as recorded when they were written, the new agent's go in,
and the `.gitignore` block follows. `init` moves out every known agent's files committed in a
repository, whichever agent is chosen. CC is Claude Code, CP Copilot (the CLI and VS Code's
default Copilot harness, which share a runtime), CX Codex, CU Cursor.

| Piece | CC, as today | CP | CU | CX |
|---|---|---|---|---|
| Instructions | `CLAUDE.md` importing a file per level | `.github/copilot-instructions.md`, the levels inline | `.cursor/rules/rein-<level>.mdc`, `alwaysApply: true` | `AGENTS.md`, the levels inline |
| Path-scoped rules | `.claude/rules/<id>.md`, `paths` | `.github/instructions/<id>.instructions.md`, `applyTo` | `.cursor/rules/<id>.mdc`, `globs` | stated in `AGENTS.md` under their globs |
| Skills | `.claude/skills/` | `.github/skills/` | `.cursor/skills/` | `.agents/skills/` |
| Tool servers | `.mcp.json` | `.github/mcp.json` | `.cursor/mcp.json`, `${env:NAME}` | `.codex/config.toml`, `[mcp_servers.<id>]` |
| Hooks | `.claude/settings.local.json` | `.github/hooks/rein.json` | `.cursor/hooks.json` | `.codex/hooks.json` |
| Permissions | `.claude/settings.local.json` | none | `.cursor/cli.json`, the CLI only | `.codex/rules/rein.rules`, shell prefixes only |

What each translation costs or leaves open:

- **Hooks change their event names** for Copilot and Cursor, which spell them in camelCase,
  and Cursor names a prompt hook `beforeSubmitPrompt`; Codex keeps Claude Code's. A blocking
  decision is read from a different field in Copilot
  ([migration](https://code.visualstudio.com/docs/agent-customization/migrate-customizations)),
  so a hook script that blocks in Claude Code may not block in Copilot: checked in the pilot
  before a `required` hook is trusted there. Every agent gets the session-start sync.
- **No place:** permissions in Copilot, which takes them only as flags or managed settings;
  a deny list in Cursor's editor; Codex permissions beyond shell command prefixes, where `ask`
  becomes `prompt`; path-scoped rules in Codex, which only states them. Each is a note in
  `sync`'s report.
- **Codex trusts per project:** its `.codex/` configuration, hooks and rules load only in a
  trusted project, recorded in `~/.codex/config.toml`, and every hook is trusted once more by
  its hash ([config](https://learn.chatgpt.com/docs/config-file/config-basic),
  [hooks](https://learn.chatgpt.com/docs/hooks)). Codex's project instructions stop at 32 KiB
  by default ([AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md)).
- **A second agent in the clone** gets only what it reads of the chosen agent's files on its
  own: with Claude Code chosen, Copilot and Cursor still read `CLAUDE.md`, its skills and its
  hooks; Codex reads none of them.

Sources, read 2026-10-24: Copilot
([CLI](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference),
[config folder](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-config-dir-reference),
[hooks](https://docs.github.com/en/copilot/reference/hooks-reference)); Codex
([AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md),
[skills](https://learn.chatgpt.com/docs/build-skills), [MCP](https://learn.chatgpt.com/docs/extend/mcp?surface=cli),
[rules](https://learn.chatgpt.com/docs/agent-configuration/rules)); Cursor
([rules](https://cursor.com/docs/context/rules), [skills](https://cursor.com/docs/context/skills),
[MCP](https://cursor.com/docs/context/mcp), [hooks](https://cursor.com/docs/agent/hooks),
[Claude Code hooks](https://cursor.com/docs/reference/third-party-hooks),
[CLI permissions](https://cursor.com/docs/cli/reference/permissions)); Claude Code
([skills](https://code.claude.com/docs/en/skills)).

## Dependency graph

```mermaid
flowchart TD
  D4[D4 decided, generated output gitignored] --> P1[P1 design]
  P1 --> P2[P2 build the CLI]
  P2 --> P3[P3 pilot]
  P2 --> P4[P4 rein ui in the browser]
  P4 --> P6[P6 the app that owns the machine]
  P6 --> P5[P5 the check, inside the app]
  P6 --> P7[P7 accounts and what needs you]
  P7 --> P8[P8 every agent's settings through rein]
```

## How the tool works

Three diagrams: where each level lands, how a repository is brought up to date at session
start, and how a change to a level is reviewed. Drawing conventions are the
[mermaid-diagrams rule](../../.claude/rules/mermaid-diagrams.md). There is no renderer in this
repository; the diagrams are verified by opening the file.

### Place each level

```mermaid
graph TD
  O["Organisation level"] --> S["Org repository, one git repo under review"]
  T["Team level"] --> S
  U["Personal level"] --> H["Home folder, the toolkit linked into ~/.claude"]
  P["Project level, its teams referenced on its record"] --> S
  S --> X["rein sync, run at session start"]
  H --> X
  X --> CM["Committed, only a marked block in .gitignore that sync keeps, naming the generated paths"]
  X --> CL["Generated and kept out of git (D4), CLAUDE.md, .claude rules and skills, .mcp.json, CLAUDE.local.md and settings.local.json with the hook, rewritten by sync on every machine"]
  X --> MS["managed-settings.json, generated for the MDM to deliver, never written by the tool"]
  X --> OT["Other agent tools, AGENTS.md and the Codex or Cursor formats"]
```

### Sync a repository at session start

```mermaid
sequenceDiagram
    box Developer
        participant D as Developer
    end
    box Agent runtime
        participant CC as Claude Code
    end
    box Tool
        participant HS as rein CLI
    end
    box Sources
        participant SR as Org repository (git)
        participant HF as Home folder
    end
    D->>CC: start a session
    CC->>HS: SessionStart hook runs rein sync
    HS->>SR: fetch the organisation and team levels at the pinned version
    SR-->>HS: files
    HS->>HF: read the personal level
    HF-->>HS: files
    HS->>HS: merge for this repository, validate, write the local overlays (D4)
    HS-->>CC: exit 0 and a drift report as additionalContext
    CC->>CC: load CLAUDE.md, CLAUDE.local.md, rules and settings
    CC-->>D: session ready
```

### Propose a change to a level

```mermaid
sequenceDiagram
    box Developer
        participant D as Developer
    end
    box Tool
        participant HS as rein CLI
        participant CI as CI rein lint
    end
    box Source
        participant SR as Org repository (git host)
    end
    box Reviewers
        participant RV as Owners of the level (CODEOWNERS)
    end
    D->>HS: rein propose, a team rule
    HS->>HS: validate locally, frontmatter, unique names, no allow against an organisation deny
    HS->>SR: branch, commit, open a pull request
    SR->>CI: run rein lint
    CI-->>SR: green or findings
    SR->>RV: request review
    RV-->>SR: approve and merge (D3)
    Note over SR,D: the next rein sync in every repository of that team picks the change up
```

## What Claude Code reloads mid-session

The question from the discussion: can Claude be forced to re-read `CLAUDE.md` mid-session? No
command does that. The table says what is read when; every row is from the official docs read on
2026-10-11.

| What | When it is read | Source |
|---|---|---|
| Root `CLAUDE.md`, `CLAUDE.local.md`, rules without `paths:` | At launch; again after `/compact`, which re-reads the root file from disk | [memory docs](https://code.claude.com/docs/en/memory#instructions-seem-lost-after-compact) |
| Rules with `paths:`, `CLAUDE.md` in subdirectories | When Claude reads, writes or edits a matching file | [memory docs](https://code.claude.com/docs/en/memory#organize-rules-with-claude/rules/) |
| Settings files (permissions, hooks, credential helpers) | Watched; most edits apply to the running session | [settings docs](https://code.claude.com/docs/en/settings) |
| Hook-injected context | `SessionStart` (matchers `startup`, `resume`, `clear`, `compact`, `fork`) and `UserPromptSubmit` on every prompt, through `additionalContext` | [hooks docs](https://code.claude.com/docs/en/hooks) |

Consequences for the tool:

1. A change to the root `CLAUDE.md` lands at the next session, or after `/compact` or `/clear`.
   This is why D2 recommends syncing at session start rather than pushing into a running one.
2. The one way to land guidance mid-session is a `UserPromptSubmit` hook that injects it on every
   prompt. It costs tokens on each turn and is for small, urgent content only.
3. Permissions and hooks do land mid-session, so a policy change in a settings file is live at
   once. That is the vendor's enforcement layer doing its job; the tool does not need to add to it.

## What reaches a cloud session

From the [cloud environments docs](https://code.claude.com/docs/en/cloud-environments#what-carries-over-from-your-setup),
read on 2026-10-11. A cloud session starts from the git clone, so:

| Reaches the cloud session | Does not |
|---|---|
| The repository's `CLAUDE.md`, `.claude/rules/`, `.claude/skills/`, `.claude/agents/` | `~/.claude/CLAUDE.md`, `~/.claude/skills/`, user settings and user-enabled plugins |
| The repository's `.claude/settings.json` hooks and permissions (single-repository session) | `.claude/settings.local.json` and any other gitignored file |
| `SessionStart` hooks from the repository's settings | `SessionStart` hooks from `~/.claude/settings.json` |
| An environment setup script, which may write `~/.claude/CLAUDE.md` | Plugins and marketplaces declared in the repository's settings |

So the committed project level is the only level that reaches the cloud on its own. A
`SessionStart` hook committed in the repository could run `rein sync` there too, if the
environment's network allowlist admits the org repository's host (open point O2).

## Value

### For a single developer

Until 2026-10-16 the toolkit reached the agent through symlinks placed by hand and later by
rein: a symlink is a filesystem entry that points at another path, so `~/.claude/skills/commit`
*was* `toolkit/skills/commit` and an edit in the toolkit was seen by every repository on this
machine at its next session. From the pilot on, `rein sync` delivers it per project. The tool
adds:

- **V1 — Agent settings handed from person to person.** A client, a cloud session or a CI
  agent sees none of the symlinked files. `rein export` writes what the agent would see as a
  zip, and `rein import` or a plain unzip into `~/.claude/` brings it to another machine. This
  answers the toolkit board's D6; the bake, a committed copy, was deferred on 2026-10-15.
- **V2 — One source for several agent tools.** The same levels generated into the formats of
  Claude Code, Codex and Cursor. Worth it only when a second tool is in real use (the toolkit
  ADR deferred this).
- **V3 — Drift report.** Which repository's committed files differ from what the levels would
  generate.
- **V4 — One-command init** for a new repository.

For one developer, one tool and one machine, V3 and V4 are conveniences. V1 and V2 are the
real value, and both can be a short script before they are a tool.

### For an organisation

- **V5 — One vendor-neutral source for four levels, generated per tool.** The vendor layers
  (managed settings, marketplaces, plugins) are each vendor's own; switching tools means
  rebuilding them. With the source outside any vendor format, the tool regenerates guidance and
  the policy file for the new tool. This is the point accepted as D5.
- **V6 — A validation gate before distribution**, over everything a level can carry: rules,
  skills, subagents, hooks, permissions, MCP servers, model and provider settings
  ([the layer table](../harness-management.md#0-the-harness-layer-by-layer)).
- **V7 — Reviewed changes per level**, with owners (D3).
- **V8 — Inventory and drift across the fleet.** Which repository runs which version of which
  level. Only the Backstage AI Coding Rules plugin offers this today
  ([Q6](../harness-management.md#q6--adopt-existing-solutions-or-build)).
- **V9 — Guidance and policy kept apart** (D5): the tool generates the managed settings file for
  the MDM and never pretends a prose file is enforcement.

### What it does not replace

The vendor's enforcement (managed settings), the LLM gateway (Q4, Q5), the MCP registry (Q3),
and the plugin marketplace where a team wants one. The tool can generate a plugin as one of its
output formats; it does not need to be the marketplace.

## P1 — Design

Gate: the manifest, the merge rules and the slot map are written on this board and approved.

- ✅ **P1.1 — A repository manifest names its organisation, its project and the pinned version
  of the org repository.** [EXECUTED] Written in [Design](#design), approved 2026-10-11.
  Deviation from the ADR's B2: the manifest names no team; teams are referenced on the project
  record, so several teams can share a project and be added or removed without moving files.
  Deviation 2026-10-15: the manifest is dropped altogether; identity is the fingerprint matched
  against the project records (D4 as amended).
- ✅ **P1.2 — The merge rules per level are written.** [EXECUTED] Selectors, enforcement, skip
  lists, exceptions and the resolution order in [Design](#design), approved 2026-10-11.
- ✅ **P1.3 — The slot map per agent tool is written.** [EXECUTED]
  [Slot map for Claude Code](#slot-map-for-claude-code) written 2026-10-11; gate O1 answered
  2026-10-12 for `-p` runs, the interactive case assumed equal. Other tools follow when D1
  names them.
- ✅ **P1.4 — The validation rules are written.** [EXECUTED]
  [What the lint checks](#what-the-lint-checks), approved 2026-10-11.

## P2 — Build

In the ADR's order. Gate per item: tests green and the item run against this repository.

- ⏸️ **P2.1 — `rein init`, `sync`, `validate` and `propose` exist as a Go CLI with tests.**
  [DEFERRED] Split into P2.2 to P2.6 in the ADR's order.
- ✅ **P2.2 — The lint (B1) runs against [toolkit/](../../toolkit/) and this repository's
  `.claude/`.** [EXECUTED] 2026-10-12. Module `github.com/Danidani23/agents-rein`,
  binary `cmd/rein`, packages `internal/address`, `declaration`, `lint` and `cli`; cobra and
  yaml.v3 only; standard `testing`. Checks: the Agent Skills frontmatter fields, name grammar
  and directory match, description and compatibility lengths, rule `paths` lists, allow rules a
  deny rule makes dead, skills sharing a name, and the address of every file in a declarations
  tree. Gate ran green: gofmt, `go vet ./...`, `go test ./...` over four packages;
  `rein lint toolkit/skills` clean; `rein lint .claude` reports the one real error, the
  `argument-hint` field in the older `adr` skill; `rein lint .` adds four warnings, `adr` and
  `commit` existing in both `.claude/` and `toolkit/`. Both are the toolkit board's P2.4, the
  migration of this repository's `.claude/`, done 2026-10-14. The plugin checks wait for P2.5,
  where plugins first exist.
- ✅ **P2.10 — `rein config`, the org verbs, and the user level into `~/.claude/`.** [EXECUTED]
  2026-10-15. Packages `local` (config.yaml, state.yaml), `execute` (the one shell-out helper),
  `placement` (links or copies, refusals, recording), the organisation record in `declaration`;
  commands `config`, `org connect|list|use|disconnect`, `version`; exit code 3 for a failed
  program. Gate ran green: gofmt, vet, tests over seven packages including `org connect`
  against a scratch repository; the real `rein config --user danielmolnar --user-level toolkit`
  made eleven links and left `synced` alone, a second run reported `ok`; `rein lint .` clean.
  `install.sh` deleted. As approved 2026-10-14: `config`
  writes `config.yaml`; `org connect`, `list`, `use` and `disconnect` manage the organisations
  in it and their clones in state; the user level is placed into `~/.claude/` as links on macOS
  and Linux and copies on Windows, refusing any target that is not its own, with every
  placement recorded in state. `install.sh` is deleted in the same change and the toolkit
  board's P2.2 becomes "run rein config". Source of the user level until P3.1: `toolkit/`,
  given explicitly, never a silent default.
- ⏸️ **P2.3 — The bake (B4) copies the overlays into a repository that leaves the machine.**
  [DEFERRED] Replaced on 2026-10-15 by P2.11 (export): agent settings are not repository
  settings, so nothing of them is ever committed into a project repository, not even as a copy
  for someone who leaves the machine. The toolkit board's D6 is answered by export instead.
- ✅ **P2.11 — `rein export` writes the agent settings as a zip, so people can hand them to
  each other.** [EXECUTED] 2026-10-15, in the [exchange format](#exchange-format) rather than
  an agent's layout, as the user decided the same day. Packages `exchange` and `version`,
  `PlanLevel` in `placement`, the `agent` field in config, the `owner` on placements. Gate:
  gofmt, vet and tests over eight packages ran green, including an export of a scratch source
  and its import into throwaway homes. The real export of this machine's toolkit and its
  import were declined from the agent session and are left for the user, after `rein config`
  is rerun with the new toolkit path. Today the content is the user level; inside a registered
  project it will be everything the agent sees there, after `sync`.
- 🟢 **P2.12 — `docs/rein.md`, the user guide.** [PENDING] Approved 2026-10-15. Install,
  `config`, `org`, `init`, `sync` with "getting back on track on a fresh clone", `export`,
  `reset`; written as each command lands, starting with what exists.
- 🟢 **P2.13 — `rein review` judges a change against the levels it meets.** [PENDING]
  Approved 2026-10-15, after P2.5 because it needs resolution. Takes a diff, resolves the
  affected projects, builds the judge prompts per the [review design](#review-of-prose-policies),
  prints structured, quoted findings; a contradiction exits 1. Run by `propose` locally and by
  the org repository's CI as the required check, with the fixture set as its own test. The
  judge is one model call, not an agent loop, reached through one of two backends named in
  the `providers` declaration: `api`, a Messages-compatible endpoint with the key from the
  environment or the CI secret, and `agent-cli`, the installed agent in non-interactive mode,
  `claude -p` first, which uses the developer's own subscription locally. The pilot's default
  is `agent-cli` locally and `api` in CI. A resolved harness is cached by hash and not judged
  twice (amended 2026-10-15). Confirmed 2026-10-21: `org create` asks nothing about the
  judge until this item exists; then it asks "your agent's CLI, or an API endpoint" and, for
  an endpoint, the URL, the model and the key's variable name, written as the organisation's
  `providers` declaration into the first commit. Never the key itself (D22).
- ✅ **P2.14 — Questions explain themselves: the `prompt` package and `rein status`.** [EXECUTED]
  2026-10-16. Gate: gofmt, vet and tests green over nine packages, the prompts driven by
  scripted input and `config` end to end both interactively and with flags; `rein status` on
  this machine listed the eleven placements as `missing`, which is the state the move left.
  One deviation found by the tests: without a terminal the agent is assumed to be
  `claude-code`, the one supported value, rather than demanded as a flag. The real interactive
  `rein config` run is the user's (you), since this session cannot type into a terminal.
  Approved 2026-10-16, before P2.4 so that `init`, `org create` and `propose` are built on it.
  One package behind every interactive command: a text question and a selector, each with a
  title, a one-line description under it, a default shown in brackets, a validator that
  re-asks with the reason, and `?` as an answer that prints the long explanation. A selector
  is a numbered list answered by number or name, the default marked, planned-but-unsupported
  choices listed and refused; a multi-select takes several numbers. Every interactive command
  opens with one paragraph saying what it does, ending "Enter keeps the value in brackets; ?
  explains a question", and ends with a summary of what it will change and a confirmation,
  skipped by `--yes`. Without a terminal it refuses and names the flags, as today. Dim and
  bold through plain ANSI codes, off when the output is not a terminal; no library. A
  cursor-driven menu was considered and declined on 2026-10-16 as too much for now: it needs
  raw-mode key reading, a plain fallback for CI, and a TUI library against the
  minimal-dependency rule. `config` is rewritten on the package; `rein status` shows what the
  tool has done on this machine, user, agent, placements, organisations, projects; every
  command's help text becomes an explanation. Tests drive each question with scripted input:
  `?`, an invalid answer, Enter for the default, a number and a name for the selector.
## The pilot path

Decided 2026-10-16 as the order of work, each item planned before it is built: P2.19, P2.4
first half, P2.7, P2.16, P2.17, P2.18, P2.15, then P2.5. Its gate is the user's list: `org
create` creates an organisation; the first team and project exist in it; `init` binds a new
project, moves its agent settings into a snapshot and commits the move-out; `distill` runs
from that project's snapshot.

- ✅ **P2.19 — The hexagonal layout (D15).** [EXECUTED] 2026-10-16. `internal/domain` holds
  `address`, `declaration`, `lint`, `exchange` and the new `machine`, the ledger model moved
  out of the state adapter; `internal/ports` the interfaces for host, repository, agent,
  state and prompter, with the question types; `internal/adapters` has `github` (identity
  over gh), `git` (clone), `claudecode` (the agent: name, detection, unplacing, and the
  placement code kept for sync), `localstate` (a store), `terminal` (the prompter) and
  `execute`; `internal/app` the use cases `OrgConnect`, `OrgList`, `OrgUse`,
  `OrgDisconnect`, `Status`, `PlanReset` and `ApplyReset`, returning results and refusals,
  never printing or asking; `internal/cli` reads flags, asks, calls and prints, and maps a
  refusal to exit 1, a failed program to 3, anything else to 2. The snapshots port waits for
  P2.7, where it is first needed. Gate: `task rein:check` green with every test moved and
  new use-case tests on fakes for each port; `status`, `--help`, `lint .` and the refusals
  unchanged on this machine.
- ✅ **P2.20 — The orchestrator interfaces and the final layout (D16).** [EXECUTED]
  2026-10-16. `internal/app/0_gateway/cli` reads flags, asks and prints against
  `orchestration.Orchestrator`; `internal/app/1_orchestration` holds `Organizations` and
  `Machine` with `NewLocal` over the ports; `internal/app/2_services` the pure packages;
  `cmd/rein` wires the adapters. The repository port gained `Preflight`. Tests: the gateway
  on a fake orchestrator, the orchestration on fakes for every port, `cmd/rein` end to end
  over a stubbed `gh` and `claude`, and the architecture test with the new rules. Gate:
  `task rein:check` green; `status` and `lint .` unchanged on this machine.
- ✅ **P2.21 — Services, workflows and the saga runner (D17).** [EXECUTED] 2026-10-17. New
  under `2_services`: `identity` (who, from the host), `organizations` (register, use,
  forget, restore, forget all, projects, over the state port, with `ErrNotConnected` and
  `ErrAlreadyConnected`), `clones` (temporary clone, verify, place, remove), `placements`
  (list, unplace through the agent, keep). In `1_orchestration`: `saga.go` with `Step`,
  `run` and `CompensationError`; `ConnectOrganization` as clone, verify, register, place,
  where a second connect of the same organisation now refuses before touching the existing
  clone, which the old code removed first; `DisconnectOrganization` as forget then remove,
  restored on failure; `ResetMachine` without compensation, deletions ordered files first;
  the queries `Status` and `PlanReset`. By the user's rule of 2026-10-17, every workflow is
  its own file, `workflow_<name>.go`, the queries share `queries.go`, and the architecture
  test checks the naming. Gateway and `main` rewired; output and exit codes unchanged. Tests: the saga runner on scripted steps including a failing undo, the
  workflows on the real services over fake ports including one compensation, the
  organisations service, the gateway on fake workflows, queries and service, `cmd/rein` end
  to end, and the architecture rules tightened. Documented in
  [docs/architecture.md](../architecture.md). Gate: `task rein:check` green, `rein lint .`
  clean including the new skill.
- ✅ **P2.22 — The concrete orchestrator, the identity gate at the gateway, the fake adapters
  and the refusal library (D18).** [EXECUTED] 2026-10-18. `Orchestrator{Services}` with
  `New`; `Workflows`, `Queries`, `OrganizationsService`, `local`, `guarded` and `NewLocal`
  deleted; `requireIdentity` in the gateway in front of the `org` commands;
  `internal/adapters/fake` with `Host`, `Repository`, `Agent` and `State`, which fails a load
  or a save on demand; `2_services/refusal` with `ErrRefused`, `Refusal` and `New`, matched
  by `organizations.ErrNotConnected` and `ErrAlreadyConnected` through `Is`;
  `placements.InstalledAgents` so `Services` carries no raw port. The gateway tests rewritten
  on the real orchestrator over the fakes and a scratch home, the orchestration and
  organisations tests on the same fakes; the architecture test lets test files import the
  fakes and checks the one-workflow-per-file rule on the methods of `Orchestrator`. Output
  and exit codes unchanged. Gate: `task rein:check` green.
- ✅ **P2.26 — `e` at the confirmation, and the steps in colour with their duration.**
  [EXECUTED] 2026-10-21 on the user's two questions. Moving back and forth between questions
  is not how command-line tools work and would need a terminal UI library; instead the
  confirmation of `org create`, `team create` and `project create` takes `e`, which asks
  every question again with the earlier answers as the defaults, so Enter keeps each and
  only the changed one is retyped. The saga runner reports each step's start, outcome and
  duration; on a terminal the step's line appears dim when it starts and is rewritten green
  with its duration when it is done, red with the error when it fails, yellow when undone,
  and warnings are yellow; in a file or the session hook only the outcome lines appear,
  uncoloured. Clock timestamps were declined as noise; the duration is what a step's line
  should say.
- ✅ **P2.25 — Visible, interruptible, bounded, and GitHub through the app.** [EXECUTED]
  2026-10-21, after the first real `org create` hung silently on an editor's sign-in dialog
  during the push and was cancelled, leaving a repository and a scaffold behind. Every
  workflow step now reports as it starts, "creating the repository on the host", "pushing
  the first commit", and every undo as it runs, through a reporter the gateway gives the saga
  runner; the session-start hook stays quiet. Every external program has a time limit, sixty
  seconds by default and five minutes for a clone, a pull or a push, and is killed when it
  passes, with "timed out, it was probably waiting for input" as the error. Ctrl-C kills the
  running program, the step fails, the runner undoes the completed steps while the user
  watches, and rein exits 130; a second Ctrl-C quits at once. Git never sees an editor's
  askpass again and authenticates through `rein git-credential` with the login's token
  (D25). `org create` asks for the host first, `github` available and `gitlab` planned and
  refused, so every later question names the host; then the account when several are logged
  in, logging in inline when none is; then the owner from the account and the organisations
  the app reaches, or another name; its intro says the snapshot stays on this machine and
  names the host as "the version control host (GitHub, GitLab and others)". It adopts an
  empty repository of the chosen name and never deletes one (D26). Stale `.create-*` and
  `.connect-*` folders older than an hour are removed by the next run. New: the `credentials`
  service in place of `identity`, the `Keychain` and the token-bearing `Host` port, the
  `github` adapter over the REST API, the `keychain` adapter, `rein login`, `rein logout`,
  the hidden `rein git-credential`, `--login` on `org create` and `org connect`, logins on
  `status`. Arrow keys at a prompt stay as they are, by the user's choice. Tests: the
  credentials service, the GitHub client against a local server, the file keychain, and the
  end-to-end run against a fake GitHub over HTTP whose repositories are bare git repositories
  real git pushes into, with a device-flow login first. Gate: `task rein:check` green.
- ✅ **P2.24 — The machine lock spans a command.** [EXECUTED] 2026-10-20, on the user's
  decision, before the pilot run. A `MachineLock` port, the state store behind it: every
  command that changes the machine, `org create`, `connect`, `use`, `disconnect`, `team` and
  `project create`, `init`, `sync`, `distill`, `propose`, `restore` and `reset`, takes
  `~/.rein/state.lock` with its pid when it starts and releases it when it ends, waiting up
  to five seconds for another rein, so two sessions whose start hooks fire together queue
  instead of failing; a lock older than ten minutes counts as left behind. `status`,
  `resolve`, `lint` and `version` read without it. A held lock is a refusal naming the pid.
  No resident process: a lock file gives the guarantee, and rein stays a compiler and a
  linter (ADR, N1). The save-time lock of P2.23 is gone, the command lock covers it.
- ✅ **P2.23 — The state file hardened (D19).** [EXECUTED] 2026-10-19 with P2.15: `state.yaml`
  opens with a header saying it is rein's, carries `version: 1`, is decoded with unknown
  fields refused and a newer version refused by name, a file from before the field counting
  as version 1; every save keeps the previous copy as `state.yaml.previous`, writes through a
  temporary file and a rename, and holds `state.lock` with the writer's pid, a lock older
  than ten minutes counting as left behind. Amended 2026-10-20 after the user's `reset`
  refused their own file: the keys of earlier builds, `clones` and `projects`, are read as
  `org_clone_paths` and `project_clones` and rewritten at the next save, since a stricter
  reader must still read what its predecessors wrote. The lock spanned a save at first; P2.24
  made it span the command. Snapshot contents were files already.
- ✅ **P2.16 — `team create` and `project create`.** [EXECUTED] 2026-10-19. Records written by
  the owner to the org repository (D13): `team.yaml` with id, slug, name, description;
  `project.yaml` with the same plus teams, labels chosen from the seeded registry, and path;
  committed and pushed. Built as the workflows `CreateTeam` and `CreateProject` over the new
  `records` service: pull the organisation's clone fast-forward only, check the tree (slug
  free; for a project, the teams exist and the labels are registered, with the record's own
  checks from `ParseProject`), write the record, commit it alone and push to `main`; a rejected
  push puts the clone back to the remote's state. Every record now carries `created_at`
  (D20), the organisation record included. The gateway: `rein team create` and `rein project
  create`, interactive on the prompt package, with the project's teams offered as a
  multi-select over the existing teams and one optional multi-select per label category,
  the new `ChooseMany` of the prompter; the same as flags, `--team` and `--label` repeatable,
  with `--yes`. `DescribeOrganization` is the query the questions are built from. A project
  without a team is refused, and so is `project create` in an organisation without teams.
  Tests on the fakes, whose repository now remembers origins, commits and pushes, and end to
  end with real git into the stub's bare remote, three commits after the two creates. Gate:
  `task rein:check` green.
- ✅ **P2.17 — `init` binds, snapshots and moves out.** [EXECUTED] 2026-10-19, as planned the
  same day with the user's addition: when no record carries the fingerprint, `init` offers
  the unbound projects of the active organisation and the creation of a new one on the spot,
  with the questions of `project create`. The workflow `InitializeProject`: locate the
  repository and fingerprint it (the root commits, sorted; the project's path is the folder
  under the root, `.` at it); bind, by the record that carries fingerprint and path, by the
  record named with `--project`, which gets the fingerprint written and pushed, or by
  creating the record with the fingerprint in it; per agent, snapshot the project harness
  paths (`CLAUDE.md`, `CLAUDE.local.md`, `.claude`, `.mcp.json` for Claude Code) into
  `~/.rein/snapshots/<project>-<agent>-<time>.json`, delete them, and record each removal in
  `~/.rein/removals.yaml`, the ledger's removals file with a section per agent (D12), written
  through a temporary file and a rename (D19); write the marked block into the project
  folder's `.gitignore`; register the clone in the state with `initialized_at` (D20); then
  commit exactly the tracked removed paths and `.gitignore` (D14), `--no-commit` leaving them
  staged, a failed commit reported with everything else standing. A failure before the commit
  puts every file back, removes the snapshot, forgets the removals, takes the block out and
  unregisters. Refusals: outside a repository or without a commit, an initialised clone, a
  record bound to another repository, a fingerprint matched in two organisations (C2). New:
  the `workingcopy` and `ledger` services; `Root`, `RootCommits`, `TrackedPaths`,
  `StagePaths`, `HasStagedChanges` and `CommitStaged` on the repository port;
  `ProjectHarnessPaths` on the agent port; `LocateProject` as the query the gateway decides
  on. Tests on the fakes, whose repository now fakes a project clone through marker files,
  and end to end with real git: a clone with tracked and untracked agent files, the move-out
  committed, the tree clean, the binding pushed. Gate: `task rein:check` green.
- ✅ **P2.60 — A candidate's file says what the distiller's suggestion is.** [EXECUTED]
  Approved 2026-10-27 (Q3), after `suggestion: keep` beside a conflict read as a resolution
  that does not exist. The header of every candidate file says that `distiller:` is advice
  already applied to `include` and `level`, and what `keep`, `drop` and `lift` do; the note
  of a candidate in conflict names the resolution its suggestion amounts to, `keep` being
  `override` and `drop` being `drop`, a lift none. Gate: `task rein:check` green.
- ✅ **P2.59 — The distiller runs without the developer's tool servers.** [EXECUTED]
  Approved 2026-10-27 (Q2). `--tools ""` turns the tools off but leaves the tool servers'
  definitions in the prompt: each distiller call of `housing-app-website` carried about
  323,000 input tokens for a brief of about 95,000 characters, and a model with a context of
  200,000 tokens refused even a tiny prompt. `claude -p` now runs with `--strict-mcp-config`,
  so no tool server starts for it; the developer's own sessions keep theirs. Gate: `task
  rein:check` green.
- ✅ **P2.58 — `distill` sends a rejected answer back into its conversation, and says it
  did.** [EXECUTED] Approved 2026-10-27, after a distillation of `housing-app-website` lost
  three minutes to one field: the distiller gave a document unit the shape `always`, which
  the brief never ruled out, and the retry judged everything anew in a fresh conversation,
  11 of its 26 entries different and a lift to the organisation gone. The brief names the
  pairing, a unit of kind `documents` and shape `document`. The judge port gains `Reply`: the
  problems go into the conversation the brief started, through `claude -p --resume <id>`,
  which keeps the id, or with the brief and the first answer sent again for the Messages
  API, and the distiller is asked to change only what they need. `proposal.yaml` keeps them
  under `distiller.rejected`, and the distiller line says "answered, after its first answer
  was sent back for: …". Gate: `task rein:check` green.
- ✅ **P2.57 — `distill` hands over candidates that pass the lint, and `propose` names the
  file to mend.** [EXECUTED] Approved 2026-10-27, after `rein propose` on
  `housing-app-business` was refused for Claude Code's `argument-hint` in a distilled skill and
  named a path only its scratch tree had. `distill` removes from a skill's `SKILL.md` every
  frontmatter field the Agent Skills specification lacks, the rest as written, with a note
  naming the field and its value (you chose this over a note alone); then it lints the
  candidates at their levels as `propose` will, notes each error on its candidate and lists
  them after the conflicts, each with the candidate file's full path. `propose` names the file
  to mend by its full path, `…/skill_<id>.yaml  in SKILL.md`, or the file itself in a level
  folder. The distiller line names a declaration it quotes twice once. Gate: `task rein:check`
  green.
- ✅ **P2.56 — The keychain on Linux and Windows (D25, D44).** [EXECUTED] Approved
  2026-10-26. Linux keeps a secret in the desktop's keyring through `secret-tool`, the secret
  on standard input; Windows in Credential Manager through `CredWriteW`, `CredReadW` and
  `CredDeleteW` of `advapi32`, reached through the standard library; macOS as before; all
  three behind one backend under the encoding of tokens and keys. `task rein:test-keychain`
  round-trips a token and a key through the real keychain, and CI runs it on all three
  systems, GNOME Keyring unlocked in a D-Bus session of its own on Linux. Gate: that CI
  step green on the three systems.
- ✅ **P2.55 — `rein key` keeps the distiller's key in the keychain (D44).** [EXECUTED]
  Approved and built 2026-10-26 (Q59 KS1). `rein key set [NAME]` reads the key from standard
  input, refusing it typed at a terminal, and keeps it under the account `key:<NAME>` of the
  keychain's `agents-rein` entries; `rein key remove` takes it out; without `NAME`, the active
  organisation's `key_variable`. The `api` backend finds its key in the keychain, then the
  environment.
- ✅ **P2.54 — `distill` says what the distiller does and how far it has come.** [EXECUTED]
  Approved and built 2026-10-26 (Q50 w). The step names who answers, "claude with your
  default model"; a line above it says what is judged against what and how long it usually
  takes; its spinner shows "thinking", then "writing its answer, 12 judgements so far",
  from Claude Code's streamed answer (`--output-format stream-json --verbose
  --include-partial-messages`, [docs](https://code.claude.com/docs/en/headless#stream-responses)).
- 🟢 **P2.53 — Kimi Code CLI as an agent (D43).** [PENDING] Approved 2026-10-26 (Q47 q), built
  after P2.40 to P2.42. Detected by `kimi` on the PATH; home `~/.kimi`. Writes `AGENTS.md`
  with the levels inline and the path-scoped rules stated under their globs, as for Codex,
  and `.kimi/skills/`. No place in a clone: tool servers and hooks, which Kimi reads only
  from the user's `~/.kimi/mcp.json` and `~/.kimi/config.toml`; the session-start sync goes
  into the latter once, as a placement in the agent's home. Init moves out `AGENTS.md`,
  `.kimi/AGENTS.md` and `.kimi/skills/`. Trust is undocumented, so the adapter answers
  trusted. `kimi --print` may later serve as a distiller backend. Gate: a Kimi session in a
  synced clone shows the instructions and the skills, and starts with a sync.
- 🔨 **P2.52 — The `providers` declaration and the `api` backend: Kimi and DeepSeek distil
  (D42).** [IN PROGRESS] Approved 2026-10-26 (Q47 p), the part of P2.13 that `distill` needs.
  The organisation declares its distiller's endpoint, protocol, model and the name of the
  variable that holds the key, never the key (D22); the `api` adapter speaks Anthropic's
  Messages API over the standard library, one request, no tools, the same fifteen minutes;
  an organisation's provider wins over `agent-cli` (D23) and `--distiller none` still skips.
  The README names the providers the distiller can use: the developer's `claude`, or any
  Messages endpoint, Anthropic's, DeepSeek's or Moonshot's for Kimi. Gate: a distillation of
  this repository through DeepSeek or Kimi with a real key.
- ✅ **P2.51 — `distill` ends with the command that opens its conversation.** [EXECUTED]
  Approved and built 2026-10-26 (Q49). Claude Code keeps `claude -p` runs out of its session picker,
  and `claude --resume <id>` finds one from any folder
  ([docs](https://code.claude.com/docs/en/sessions#loop-p-agent-sdk-and-background-sessions)),
  so the last line names that command, from the backend that ran.
- ✅ **P2.50 — `rein status` shows the project you are in first (D41).** [EXECUTED] Approved
  and built 2026-10-26 (Q48 s). The layout of D41; outside a clone the first line says so and names
  `rein init`. The load line: the characters of what loads into every session, the rules
  without `paths` and the instructions, and of the skill listing, which Claude Code budgets
  at 1% of the context window and cuts beyond it
  ([docs](https://code.claude.com/docs/en/skills#skill-descriptions-are-cut-short)).
- 🔨 **P2.49 — Labels say what a project uses; a lift says whom it reaches (D40).** [IN PROGRESS]
  Approved 2026-10-26 (Q51 x). (a) A new organisation's registry has `stack`, of several
  values, `opentofu` among them for OpenTofu and Terraform. (b) A label suggestion that adds
  a category says with `multiple` whether a project may carry several of its values. (c) A
  lift to the organisation or a team without `applyIf` needs an `everywhere` reason, or the
  answer goes back; a lift whose labels leave out the distilled project goes back too,
  unless the same answer assigns the label, which may be one it adds. (d) The brief lists
  the organisation's projects with their labels. (e) `distill` and the pull request name
  the projects each lifted declaration reaches. (f) For the organisation `dani`, a proposal
  the developer reviews: `stack` with `opentofu`, the `opentofu` skill under
  `applyIf stack:opentofu` with the website's Terraform rules merged in, the website
  carrying `stack:opentofu`, and the two unlabelled lifts labelled.
- 🟢 **P2.48 — `init`'s binding is a pull request `rein` opens itself (D39).** [PENDING]
  Approved 2026-10-24. The fingerprint and the path go into the project record on a branch;
  `init` opens the pull request, registers the clone and finishes; `init` in another clone
  of the same repository says the binding waits for that pull request.
- 🟢 **P2.47 — Team, project and label records change through proposals (D39).** [PENDING]
  Approved 2026-10-24. `team create`, `team edit`, `project create`, `project edit` and the
  label registry write a record entry into a proposal folder instead of pushing to `main`;
  `propose` sends it. A project created this way exists once its pull request is merged.
- 🟢 **P2.46 — A setting's text is edited in a proposal.** [PENDING] Approved 2026-10-24
  (Q31). `rein declaration edit <address> --text` writes a `proposal-<id>/` folder holding the
  setting's current files as one candidate at its own address; the developer edits them there
  and `rein propose` sends the pull request, an unchanged candidate left out. This is how an
  `amend` is done. Final shape 2026-10-24 (D39): `declaration edit` moves a setting or changes
  its labels and enforcement the same way, as fields of the candidate in `proposal.yaml`, and
  `declaration remove` writes a removal entry; `propose` applies a move and a removal on its
  branch. After P2.44 step (b), which makes proposals folders.
- ✅ **P2.45 — `rein reset project` and `rein reset machine` (D36).** [EXECUTED] Approved
  2026-10-24, built 2026-10-26. The two subcommands replace `rein restore` and `rein reset`, with what each does
  unchanged; `rein reset` alone refuses and names them; the docs, the next-step hints and the
  `rein` skill follow. A breaking change, so its release is v1.0.0 (D37).
- 🟢 **P2.44 — `distill` cuts into units and the distiller shapes them (D34).** [PENDING]
  Approved 2026-10-24. The answer format goes to version 2: per unit its lines, its
  shape, its verdict and suggestion, a conflict with its resolution; the proposal says `distiller:` where it said `judge:`.
  A `merge`'s rewrite used to be dropped, `placeJudged` acting only on `drop` and `lift`;
  step (a) removes `merge` instead (Q28). Documents as D34 says: the
  distiller sees the repository's tracked Markdown files to propose a path, each document gets
  its pointer rule, `propose` writes the documents into the clone, and `sync` checks the
  pointers. Gate: the website's snapshot distilled again gives units instead of one
  candidate, each repeat dropped against the declaration it repeats, the conflicts blocking
  `propose` until resolved, and its architecture and privacy text as documents with their
  pointer rules; `task rein:check` green. Extended 2026-10-24 (Q24, Q25): the distiller also
  reviews the labels, proposing a registry label a project lacks, a new one with its meaning
  when a unit it lifts needs it and no other, and one that looks redundant, each a candidate
  of kind `label` or a project-label change applied through the pull requests `rein` already
  opens; and a proposal becomes the folder `.rein/proposals/proposal-<id>/`: one YAML file per
  candidate, `<kind>_<id>.yaml`, with its fields and its text, beside `proposal.yaml` with the
  proposal's own (corrected 2026-10-25: the user meant one file per candidate, not one index
  beside the texts). Built in
  steps, each green before the next: (a) `merge` leaves the distiller's answers, and with it the rewrite that was dropped;
  (b) the proposal folder; (c) the cut at `##` headings; (d) the distiller's version 2 answer,
  its line check and its name; (e) conflicts that block `propose`; (f) documents and their
  pointer rules; (g) labels.
- 🔨 **P2.43 — Every agent knows its settings come from `rein` (D35).** [IN PROGRESS] Approved
  2026-10-24; built for Claude Code the same day, the live gate waiting. For Claude Code now and for each agent as P2.40 to P2.42 land: the always-on
  line in the generated instructions file, as text, not a comment; the `rein` skill; deny
  rules on `Edit` and `Write` of `CLAUDE.md`, `.claude/rules/`, `.claude/skills/`,
  `.claude/hooks/`, `.claude/rein/`, `.claude/settings.local.json` and `.mcp.json`, with
  `CLAUDE.local.md` left the developer's; `sync` naming every file under those folders that
  it did not write, with the `distill` command that keeps it. Gate: in a synced clone, Claude
  Code asked to add a skill answers with `rein`'s way and cannot write one by hand, and a
  hand-made file shows in `sync`'s report.
- 🟢 **P2.42 — Cursor as an agent (D31).** [PENDING] Chosen 2026-10-24; designed the same
  day in the layout of [one agent per clone](#one-agent-per-clone) (D32), approved the same day (Q21).
  Detected by `agent` or `cursor-agent` on the PATH
  ([install](https://cursor.com/docs/cli/installation)); home `~/.cursor`, or
  `CURSOR_CONFIG_DIR`. Writes `.cursor/rules/rein-<level>.mdc` with `alwaysApply: true`, one per
  level, and `.cursor/rules/<id>.mdc` with `globs` for a path-scoped rule; `.cursor/skills/`;
  `.cursor/mcp.json`, a variable as `${env:NAME}`; `.cursor/hooks.json`, the events renamed;
  `.cursor/cli.json` with the permissions translated, `Bash(x)` to `Shell(x)`, `Edit` and
  `Write` to `Write`, `WebFetch(domain:x)` to `WebFetch(x)`, a tool server's tool to
  `Mcp(server:tool)`, and `ask` with no place. Init moves out `.cursorrules` and the settings
  files under `.cursor/`. Trust: where Cursor records it is undocumented, so the adapter
  answers trusted. Gate: a Cursor session in a synced clone lists every rule and skill once,
  its tool servers and its hooks.
- 🟢 **P2.41 — OpenAI Codex as an agent (D31).** [PENDING] Chosen 2026-10-24; designed the
  same day in the same layout, approved the same day (Q21). Detected by `codex` on the PATH; home `~/.codex`,
  or `CODEX_HOME`. Writes `AGENTS.md` with the levels inline and the path-scoped rules stated
  under their globs; `.agents/skills/`; `.codex/config.toml` with the tool servers, `rein`'s
  among them, through a TOML module (D33); `.codex/hooks.json`, in nearly Claude Code's schema;
  `.codex/rules/rein.rules`, `prefix_rule` lines from the shell entries, `allow`, `prompt` for
  `ask`, `forbidden` for `deny`. Init moves out `AGENTS.md`, `AGENTS.override.md`,
  `.agents/skills/` and `.codex/`. Trust: `[projects."<path>"] trust_level = "trusted"` in
  `~/.codex/config.toml`; `codex` is the command that asks. Gate: a Codex session in a trusted
  synced clone shows the instructions, the skills and the tool servers, and a forbidden
  command is refused.
- 🟢 **P2.40 — GitHub Copilot as an agent (D31).** [PENDING] Chosen 2026-10-24; designed the
  same day in the same layout, approved the same day (Q21). Detected by `copilot` on the PATH; a VS Code-only
  user is not detected, and chooses Copilot by name. Home `~/.copilot`, or `COPILOT_HOME`.
  Writes `.github/copilot-instructions.md` with the levels inline,
  `.github/instructions/<id>.instructions.md` with `applyTo` for a path-scoped rule,
  `.github/skills/`, `.github/mcp.json` and `.github/hooks/rein.json`, the events renamed;
  never another path under `.github/`. Init moves out those and
  `.github/copilot/settings.json`; `.github/copilot/settings.local.json` is the developer's.
  Trust: `trustedFolders` in `~/.copilot/config.json`; `copilot` is the command that asks. No
  place: permissions. Gate: a Copilot CLI session in a synced clone shows the instructions,
  the path-scoped rules, the skills, the tool servers and the session-start sync.
- 🔨 **P2.39 — Nix, through a NUR repository of the maintainer's (D30).** [IN PROGRESS] Approved
  2026-10-24. GoReleaser writes the derivation on every release; `rein update` names the
  Nix command for a binary in the Nix store. Needs (you) the repository.
- 🔨 **P2.38 — winget (D30).** [IN PROGRESS] Approved 2026-10-24. GoReleaser writes the manifest
  into a fork of `microsoft/winget-pkgs` and opens the pull request Microsoft reviews;
  `rein update` names `winget upgrade` for a winget install. Needs (you) the fork.
- 🔨 **P2.37 — The AUR package (D30).** [IN PROGRESS] Approved 2026-10-24. GoReleaser pushes the
  `PKGBUILD` on every release; `rein update` names the AUR helper's upgrade for an AUR
  install. Needs (you) an AUR account and its SSH key on the releasing machine.
- 🔨 **P2.36 — `.deb`, `.rpm` and `.apk` on every release (D30).** [IN PROGRESS] Approved
  2026-10-24. Built by nFPM beside the archives, with no package repository behind them;
  `rein update` names the download for a package install, which no package manager updates.
- ✅ **P2.35 — The Homebrew tap and the Scoop bucket go live (D30).** [EXECUTED] Approved
  2026-10-24. The two empty repositories (you); the cask's quarantine step runs on macOS
  only, so the same cask installs on Linux. The first release after them fills both.
- 🔨 **P2.34 — A release needs GitHub's check green on its commit (D29).** [IN PROGRESS]
  Approved 2026-10-24. `reinctl release` asks GitHub how `check.yml` ended on `HEAD` and
  refuses when it never ran, is still running, or did not succeed, before anything changes;
  `reinctl publish` does not ask, its commit being the release commit. The check's push
  trigger ignores `CHANGELOG.md`, so the release commit is not checked again.
- ✅ **P2.33 — GitHub checks every push on the three platforms a release builds for.**
  [EXECUTED] 2026-10-23, as approved the same day. [check.yml](../../.github/workflows/check.yml) runs
  `task rein:check` and `task rein:release-check` on Linux and `task rein:test` on macOS and
  Windows, on every push to `main` and every pull request; it only checks, the release stays on
  the developer's machine (P2.8). The README carries four badges: the check, the latest
  release, the Go version and the licence; no coverage service. The tests had only ever run
  on macOS: every failure the first run shows on Linux or Windows is fixed test first
  (`bug-first-test` skill), one commit each. Gate: the first run on `main` green on all three.
  Ran green on the second run, at `d8c8a93`, after the first run's Windows fixes.
- ✅ **P2.32 — `rein mcp`: the queries as MCP tools, through the official SDK.** [EXECUTED]
  2026-10-23 (R51 to R54, D28). A second gateway, `0_gateway/mcp`, offers `status`,
  `resolve`, `declaration_list`, `declaration_describe`, `organization_describe`,
  `proposals_pending` and `lint` as read-only tools over stdio, behind the login gate where
  the command has one; `rein sync` writes the server into `.mcp.json` beside the hook; the
  rein skill names the tools. `distill` and `propose` as tools wait for the pilot, with the
  always-ask marker Claude Code honours. Added 2026-10-23 (R55): sync also approves the server
  in `.claude/settings.local.json`, so Claude Code starts it without its per-project prompt.
- ✅ **P2.31 — The flat layout, the user level under the organisation, `team list`, `team
  edit`, `project list`.** [EXECUTED] 2026-10-22 (R41, R42, D27). Every place that turned a
  level into a folder goes through the address library now; the lint reads the
  organisation's slug from the record at the root of a declarations folder and treats a
  folder outside the layout as plain; the catalogue, the corpus, the resolver and the tree
  take the slug the same way. `team list` and `project list` pull the org clone first and
  print a table of what main holds; `team edit [slug]` changes the description the owner's
  way. The declaration list takes `--level` as an exact level. Known limits: a team's name
  and slug never change; `rein migrate` for repositories on the old layout is not written.
- ✅ **P2.30 — `rein declaration`: what is around a declaration changes by a pull request.**
  [EXECUTED] 2026-10-22 on the user's question how the commit skill moves from the user to
  the organisation (R39, R40). The content of a declaration enters and changes through
  `propose`; everything around it has one command group now: `declaration list` shows every
  declaration with its level, labels and enforcement; `declaration edit <address>` moves it
  to another level, carrying the files and removing the old ones in the same pull request,
  or changes `applyIf`, `doNotApplyIf` and `enforcement`, asked with the current values as
  defaults or given as flags, with the registry, the single-valued categories and the
  target level checked first; `declaration remove <address>` deletes it, unless a skip list
  or an exception names it. The declaration library reads selectors back and sets them
  exactly, dropping an empty frontmatter. Known limits: a rename has no command; a move
  of a required declaration does not check the levels below for a redeclaration that the
  move would turn into a problem, which the lint reports after the merge.
- ✅ **P2.29 — The proposal is one file a person reviews; the judge's conversation is named;
  long steps spin.** [EXECUTED] 2026-10-22 on the user's design (R37, R38). `distill` writes
  one YAML document, the proposal: every candidate with its content inline, whether it goes,
  the level the judge's view resolves to, its labels, the comparison, the judge's verdict and
  reason, and the snapshot it came from, under `.rein/proposals/proposal-<id>.yaml` in the
  project's folder, covered by the rein block of `.gitignore`, or under
  `~/.rein/proposals/pending/` for the agents' homes. The id is the first twelve hex digits
  of the snapshot's SHA-256, so a second distillation of the same snapshot is refused unless
  `--force`. The person edits the file, in an editor rather than at the prompt, and `propose`
  does what it says, no `--as-distilled` or `--team` needed; afterwards the file is marked
  proposed with the branch, the pull request and the time, and moved to
  `~/.rein/proposals/<org>/<time>-<id>.yaml` as the history, which `restore` and `reset`
  respect in their own ways: `restore` removes a clone's `.rein/`, `reset` the home's folder.
  `rein status` lists the pending proposals; `rein propose` without an argument takes the one
  pending in the folder. The `proposal` library holds the format, the checks and the
  translation to the declarations layout; the `proposalfiles` service owns the files and
  replaces `distillations`. The judge's brief opens with a line naming the distillation, and
  claude runs under a session id rein chose, recorded in the proposal, so the conversation is
  found in the agent's history and opened with `claude --resume`. On a terminal a running
  step's line spins with the seconds elapsed. Known limits: a lift to a team the project does
  not decide stays at the project with a note; the home's pending proposals live outside any
  clone; the judge's session id is Claude Code's only.
- ✅ **P2.28 — The creators ask well: required labels, the registry commands, `project edit`.**
  [EXECUTED] 2026-10-22 from the first real `init` of this repository. The intro of `init` is
  four plain numbered lines. The project created on the spot defaults to the repository's
  name from its origin. A description has no default; Enter leaves it empty. A label category
  carries `required: true` in the registry; `kind` is seeded required. The creators ask the
  required categories first, at least one value each, several separated by commas, then every
  optional value in one list, Enter for none; with flags a missing required category is a
  refusal that names the values. The lint warns about a project without a required category,
  so an organisation that requires one later is not blocked. `rein project edit [slug]` asks
  description, teams, labels and path again with the current values as defaults, or changes
  only the flags given, and pushes the record with `updated_at` (D20). `rein label list`,
  `add`, `remove` and `set` change the registry the owner's way; `remove` refuses a value a
  project carries and the last value of a category. Amended 2026-10-22, from the second run:
  a category also carries `multiple: true`, without which one value is the most a project
  carries; `language` is seeded multiple, `kind` and `data` single. A single-valued required
  category is one choice; two values of a single-valued category are refused on the spot in
  the questions, with flags, in the create and edit workflows, and by the lint as an error;
  `label set <category>` takes `--required`, `--optional`, `--multiple` and `--single`, and
  refuses `--single` while a project carries two. Known limits: the name and the slug of a
  project never change; a team record has no edit yet; the registry has no rename.
- ✅ **P2.27 — `propose` applies the judge's placement; the `rein` skill in every clone.**
  [EXECUTED] 2026-10-21 on the user's two questions: a user level proposed as a plain folder
  cannot know which labels apply, and the toolkit should go through `init` and `distill` so
  the judge proposes the level of each piece. `propose` of a distillation now places each
  candidate where the judge said: a lift goes to the organisation, the project's team
  (several teams need `--team`) or the user level, with the `applyIf` labels written into
  the rule's frontmatter, the skill's `rein-apply-if` metadata or the YAML of a hook,
  permission set or tool server; a drop stays out, named in the pull request; a merge stays
  advice. The judge's brief lists the label registry, so a label is never invented. The
  placement is printed before the confirmation through the `PlanProposal` query, and
  `--as-distilled` keeps everything at the distilled level. Every synced clone also gets the
  skill `rein`, written by the Claude Code compiler with the generated files, which tells the
  agent what the generated files are, never to edit them, how a setting is proposed, where
  secrets come from, and which commands it may run itself; a declared skill with the same
  id is not written and is noted. Known limits: a merge is applied by hand on the branch; a
  lift to a team of another project is not offered; a later snapshot that holds the `rein`
  skill distils it like any other, to be skipped.
- ✅ **P2.18 — `distill`, the minimal `propose`, and the judge.** [EXECUTED] 2026-10-19, in
  four steps, the last the judge: the `Judge` port with the `agent-cli` backend in the Claude
  Code adapter (`claude -p --output-format json --max-turns 1`, the brief on its standard
  input), the `judge` service that asks, validates and asks once more with the problems, the
  corpus (`LoadCorpus`: the resolved set whole, other teams' declarations through the label
  and word prefilter, trimmed to a budget with the dropped addresses in the report), the brief
  (`Brief`), the answer (`ParseAnswer`, with or without a code fence, `Validate` for the
  vocabulary, the addresses and the verbatim quotes, `Apply`), the judgements in the
  candidates, the report and the pull request's table, `--judge none` and `--dry-run` on
  `distill`, and an unavailable judge reported as skipped. The `api` backend and the
  `providers` declaration are P2.13's. Planned
  2026-10-19 from the user's model, in four steps that each leave a working tool. (a) The
  declaration formats for tool servers, permissions and hooks with their lint, executed
  2026-10-19 (the [formats](#declaration-formats-tool-servers-permissions-hooks)). (b) The
  mechanical distill, executed 2026-10-19 as the `distill` library (`ConvertClaudeCode`,
  `Identity`, `LoadCatalogue`, `Compare`), the `distillations` service, the workflow
  `DistillHarness` and `rein distill`, which takes the initialised project's folder,
  `--project`, `--home` for the user's level, or `--snapshot`; a literal secret in `.mcp.json`
  becomes a `${REIN_...}` reference with its variable described; agents and unknown files are
  listed as skipped; the candidates pass the lint. (c) The minimal `propose`, executed
  2026-10-19 as the `proposals` service, the workflow `ProposeDeclarations` and `rein
  propose <folder or zip>`: the candidates are linted in a scratch tree, compared with the
  catalogue, the identical ones left out and named in the pull request, the rest written on
  `rein/propose-<level>-<time>`, committed, pushed and opened through `gh pr create` with the
  comparison and the distillation's notes as the body; a user's level gets the user record
  when the org repository has none; a failure after the push deletes the branch on the
  remote too, and the clone ends on main either way. `CreatePullRequest` on the host port,
  branch operations on the repository port. As planned: the project's snapshot, the
  harness it held, becomes candidate
  declarations at the project's level, `CLAUDE.md` and `.claude/rules/*.md` rules,
  `.claude/skills/` skills, `settings.json` permissions and hooks, `.mcp.json` tool servers,
  written to `~/.rein/distill/<project>-<time>/` with a report that compares each candidate
  with the organisation's existing declarations structurally: same command and arguments or
  URL is the same server, same permission string the same rule, same event, matcher and
  command the same hook, same skill name compared by content hash, same rule content a
  duplicate. (c) The minimal `propose`: a folder of candidates, or a user's folder or zip, is
  linted, checked for duplicates against the organisation, refused when an exact duplicate,
  written on a branch `rein/<kind>-<slug>-<time>` of the org clone, committed, pushed, and
  opened as a pull request through `gh pr create` with the report as its body; `propose` is
  the only writer of declarations, and `rein review` in CI judges the pull request. (d) The
  judge port with the `agent-cli` backend through `claude -p`, the distill brief and the
  answer schema: the model gets the candidates and the resolved set in full, the
  organisation level, the project's teams, the project and the user, each with address,
  selector and text, and the other teams' rules through a prefilter on shared labels and
  words under a prompt budget; it answers one JSON entry per candidate, `new`,
  `duplicate`, `overlaps` or `contradicts`, with related addresses, verbatim quotes, a
  suggestion to keep, drop, merge or lift with a level and a selector, a rewrite and a
  reason; rein validates addresses and quotes before believing it, sends a malformed answer
  back once with the errors, then finishes with the mechanical report alone and says so;
  temperature zero where the backend allows; `--dry-run` prints exactly what would be sent.
  The original scope, approved 2026-10-12, had distill mechanical first and `--assist` later;
  the user's model of 2026-10-19 brought the model pass in.
- ✅ **P2.15 — The ledger, `restore`, and `reset` on it (D12).** [EXECUTED] 2026-10-19 with
  P2.23. `rein restore` reverses `init` for one clone through the workflow `RestoreProject`:
  the pending removals of the project come back from their snapshots, a file now in the way
  stops it unless `--force`, the block leaves `.gitignore`, the removals get `restored_at`
  (D20) and stay in the ledger with their snapshots until reset, the clone is forgotten on
  this machine, and the put-back is committed as the move-out was, only the paths that were
  tracked, which the ledger now records per removal, plus `.gitignore`; `--no-commit` leaves
  it staged. `rein reset` is restore for everything, then forgetting: every initialised
  project is put back and its put-back committed, a project whose folder is gone is skipped
  with its registration dropped, a project whose restore fails stops the reset before anything
  is wiped so no snapshot is lost; then the placements in the agents' homes are removed, the
  organisations forgotten and their clones deleted, and the ledger, the snapshots and the
  distillations removed; `--all` is gone, since reset means all. Inserts, what `sync` will
  place, get their file per organisation with P2.5. Supersedes the undo half of P2.9; `org
  destroy` and `uninstall` stay there. Storage as D12 says: removals in one file with a
  section per agent, inserts in one file per organisation, both under `~/.rein/`. Scope
  added 2026-10-19: the
  placement record is generalised, since `sync` places into project clones as well as into
  an agent's home and the ledger treats both the same. It gains the agent whose home or
  clone it is, the scope (agent home or project clone) with the project and organisation it
  belongs to, `placed_at` (D20), and a reference to the snapshot of what was there before,
  so `restore` knows what to put back; its paths get names that say their role,
  `PlacedPath`, `OriginPath` and `SourceLevel`, and `Owner` becomes `PlacedBy`. Today's
  `Placement` in `machine` is the agent-home case only and says so.
- ✅ **P2.4 — The manifest, the label registry and the merge (B2) exist in code, with `init`,
  `label` and `propose`.** [EXECUTED] Second half 2026-10-20: the resolver, the `resolve`
  library with `LoadDeclarations`, `ContextOf` and `Resolve`, and `rein resolve --project`
  as its window. Selectors on every kind: `applyIf`, `doNotApplyIf` and `enforcement` in a
  rule's frontmatter and in a tool server's, a permission set's and a hook's YAML, and for a
  skill under `metadata` as `rein-apply-if`, `rein-do-not-apply-if` and `rein-enforcement`,
  since the Agent Skills specification allows only strings there; `applyIf` means any of the
  labels, `doNotApplyIf` wins. Skip lists as `skip` on team and project records, addresses of
  declarations above that level. Exceptions as `exceptions/<id>.yaml` at the level that owns
  the declaration: `declaration`, `grantee` (a team or a project), `reason`, `until`,
  `created_at`. The resolution order as designed: collect the organisation, the project's
  teams, the project and the user; drop by selectors; apply the skips, a default skipped
  outright, a required one only through an unexpired exception granted to the skipper, else a
  problem; settle each kind and id across levels, a lower default replacing, a lower
  redeclaration of a required one a problem, the same id from two teams a problem on both and
  applying to neither unless the project declares it. Three consequences the tests fixed:
  a team's skip applies to every project of that team; a required declaration skipped through
  an exception leaves the id free for a lower level; the user's level sits below the project
  and replaces defaults like any level. The lint checks the selectors, the skip entries and the exceptions,
  expiry included, and runs the resolution for every project of a tree, reporting each problem
  at the declaration's address; `sync` refuses while one exists. First half executed
  2026-10-16: the records. In
  `2_services/declaration`: `Team`, `Project` (teams, labels, path, fingerprint), `User`
  (github exactly, slug its lowercase form), `LabelCategory` with the seeded registry
  `language`, `kind`, `data`; the organisation record gained `host`, `github` the only value
  this build accepts and `gitlab` listed as planned and refused, plus `minimum_rein_version`;
  `LoadTree` reads a whole org repository and cross-checks it: teams referenced exist, labels
  are registered, no two records share a UUID, no two projects share a repository and a path;
  the lint classifies the record files and runs the cross-checks once per tree, every finding
  with its address. Gate: `task rein:check` green; `rein lint` over a scratch org repository
  clean, then reporting a planned host, a missing team and an unregistered label. The
  manifest in the title is gone since D4; `init`, `label` and `propose` are P2.17, P2.16 and
  P2.18.
- ✅ **P2.5 — `rein sync`: the compiler for Claude Code (B3) and the delivery into the clone.**
  [EXECUTED] 2026-10-20, as the user decided the same day: imports, the ownership split and
  the rename. The `compile` library's Claude Code emitter writes `CLAUDE.md` as a generated
  preamble stating the precedence plus one `@` import per level, each level's always-on rules
  in its own file under `.claude/rein/`, rules with `paths` under `.claude/rules/` with
  rein's selectors stripped, skills and hook scripts under `.claude/`, the hooks and the
  permissions into `.claude/settings.local.json` merged with what is there, your own
  `allow` entries kept unless an organisation `deny` covers them and a note when one is
  dropped, plus the session-start hook that reruns `rein sync --hook` by the binary's
  absolute path, and the tool servers into `.mcp.json` with their `${REIN_...}` references
  kept for Claude Code to expand. The workflow `SyncClone`: pull the org clone, resolve,
  refuse on any problem before writing, compile, verify the previous inserts by hash, refuse
  a hand-edited file unless `--force`, which snapshots it first, remove the stale files,
  write, record every file with its SHA-256 in `~/.rein/inserts/<org id>.yaml` (D12's
  second file), stamp `last_sync`, and name the `REIN_` variables the shell lacks (D22).
  `--all` syncs every initialised clone, a clone that cannot be is reported; `--hook` never
  fails a session and prints the always-on text into a session that started before the files
  existed (O1). `status` shows the drift per clone; `restore` removes the inserts that are
  still as written, keeps and names the edited ones, then puts the originals back; `reset`
  wipes the inserts folder. `CLAUDE.local.md` is the developer's from now on, neither moved
  out nor generated. What is left of the original scope: the plugin and marketplace
  repository and the managed-settings drop-in, which are the organisation's locked column
  (D5) and come with P2.8's release, since both are installed, not written into a clone. The
  state calls an initialised clone a project clone now, `project_clones` in `state.yaml`.
- 🟢 **P2.6 — The drift and inventory report (B5).** [PENDING]
- ✅ **P2.7 — `org create`, interactive (part of B2).** [EXECUTED] 2026-10-19, as planned
  2026-10-19 with two parts moved out: the judge's secret and the `providers` declaration go
  to P2.13, where `rein review` first needs them, and `.github/workflows/rein.yml` with the
  required checks goes to P2.8, where a release exists to install; `minimum_rein_version`
  stays empty until P2.8 too. The workflow `CreateOrganization`: create the repository
  through `gh repo create` (undo: `gh repo delete`, which needs the `delete_repo` scope, so a
  failed run may leave the repository and the printed command), scaffold the first content
  in a temporary folder (the organisation record with a fresh UUID, the three seeded label
  categories, CODEOWNERS with the creator, a README; undo: remove), publish it with git init,
  one commit and a push to `main` over the protocol `gh` is set to, protect `main` with a
  code-owner review required and administrators excepted (D13), reported as a warning when
  GitHub refuses it for the plan, then run `ConnectOrganization`, which now also snapshots
  every agent's home into `~/.rein/snapshots/<agent>-<time>.json` (D11): harness paths only,
  text files only, readable by the user alone. The gateway asks name, repository name, owner,
  visibility (default private) and description with defaults, confirms, and takes the same as
  flags with `--yes`. New: the `hosting` and `snapshots` services, the `scaffold` library,
  `Publish` on the repository port, `GitProtocol`, `CreateRepository`, `DeleteRepository` and
  `ProtectMainBranch` on the host port, `Home` and `HarnessPaths` on the agent port. Tests on
  the fakes for every path including the compensation after a failed push, and end to end
  over a stub `gh` that creates bare repositories for real git to push into. Gate:
  `task rein:check` green. Original scope, approved 2026-10-12 and amended 2026-10-15: asks for
  name, description, GitHub owner and visibility; creates the GitHub repository through the
  `gh` CLI; scaffolds `declarations/` with the organisation record (UUID, slug), the seeded
  label categories, CODEOWNERS and `.github/workflows/rein.yml`, which installs the pinned
  rein release and runs `rein lint` and `rein review` on every pull request, posting findings
  as review comments and a status; sets the judge's key as a repository secret with `gh
  secret set`, read from the terminal and never stored by rein; writes the `providers`
  declaration that names the judge's endpoint and model; protects `main` through the GitHub
  API with the two checks required and a CODEOWNERS review required; commits, pushes, and
  registers the organisation in local state. `org destroy` removes all of it with the
  repository (P2.9).
- ✅ **P2.8 — Release and install on macOS, Linux and Windows.** [EXECUTED] 2026-10-22, as approved 2026-10-12,
  made concrete 2026-10-15, placed right after P2.7 because the workflow `org create` deploys
  installs a release. One GoReleaser workflow on a version tag builds every platform and
  architecture and attaches the archives and a checksum file to a GitHub Release. Doors, all
  pointing at that release: a Homebrew tap, `homebrew-tap` rewritten on each release, for
  macOS and Linux; a Scoop bucket, its twin, for Windows; `install.sh` and `install.ps1` in
  the repository, which detect the platform, download the matching archive, verify the
  checksum and put the binary into `~/.local/bin`, for CI, cloud environments and everyone
  without a package manager; `go install` for Go users; `pkg` and `msi` from the same
  release for MDM rollouts. Later, once used: Homebrew core and winget. Updates: a
  package-managed install is the manager's job and `rein update` prints its command,
  recognising the install from where the binary lives; a script install is updated by
  `rein update` itself, download, checksum, atomic replace; every install gets a daily
  nudge, one line, cached in state. An organisation's `minimum_rein_version` makes the
  update mandatory through `sync`. The hook `sync` writes calls the binary by absolute path.
  No signing yet: package and `curl` installs carry no quarantine flag, and certificates cost.
  Executed as planned with three changes from the day. Everything happens on the machine, as
  in the sibling repository's `dmbizctl release`, and nothing on the host: `reinctl release`,
  the operator CLI under `cmd/reinctl`, reads the conventional commits since the last tag,
  refuses off `main`, on a dirty tree, behind or ahead of `origin` and on an existing tag,
  runs the gate, writes `CHANGELOG.md`, commits, tags, pushes, then builds every platform
  here and publishes the GitHub Release with the token `gh` holds, handed to GoReleaser for
  the run; the cask and the manifest are written when their repositories exist. A GitHub
  workflow on the tag was written first and taken out again on the user's question: a host
  adds a clean build environment and nothing else while nothing is signed, and it would have
  put a secret on GitHub. `reinctl publish` repeats the publish for a release that failed
  there. GoReleaser retired Homebrew formulas for casks, so the tap holds a cask that removes
  the quarantine flag at install. And the daily
  nudge prints after `sync` and `status` rather than after every command, so no command waits
  on the network that did not already use it. `rein update --check` only reports; `update`
  prints the manager's command or replaces a script install after the checksum passed; the
  release tag reaches the binary through `-X internal/version.tagged`, and a developer's build
  keeps its pseudo-version, which counts as older than any release. The `semver` library and
  the `updates` service carry the comparison and the check, the `release` adapter reads GitHub
  Releases without a login. Prerequisites for the first release: the public repository
  `Danidani23/agents-rein` as `origin` with `main` as the branch, `gh` logged in on the
  machine, and, for the two doors, the empty repositories `Danidani23/homebrew-tap` and
  `Danidani23/scoop-bucket`; without them the release still happens and the doors stay shut.
  Corrected 2026-10-24: the `pkg` and `msi` for MDM were never built, and both need
  GoReleaser Pro (D30); `install.ps1` installs into `%LOCALAPPDATA%\Programs\rein`, not
  `~/.local/bin`, which `rein update` learnt to recognise after P2.33's first Windows run.
- ✅ **P2.9 — Everything the tool does can be undone (part of B2).** Required 2026-10-12 so
  the whole experience can be rerun from scratch. [EXECUTED] 2026-10-21, in the shape D26
  gave it: `org destroy <slug>` disconnects the organisation on this machine, the same steps
  as `org disconnect`, and then prints the steps to delete the repository on the host by
  hand, the settings page's address included; it never deletes and never asks for the scope.
  `restore` in a project clone (P2.21) is what `uninstall` was to be: the files come back
  from the snapshot and the put-back is committed. `reset` clears the machine (P2.23). The
  way back to nothing is therefore `rein restore` in each project clone, `rein org destroy
  <slug>`, the deletion by hand, `rein reset`. Gate: after the four, no trace on the machine
  or in `w2going`, and the repository gone by your hand.

## P3 — Pilot

- 🟢 **P3.1 — The pilot: a GitHub org repository created by the tool, `../w2going` as the
  project repository, this repository as the product repository.** [PENDING] Decided
  2026-10-12. The run is the whole user experience: install the tool (P2.8), `org create` with
  slug `dani` (P2.7), `init` in `w2going`, `sync`, a session there, then `restore` in
  `w2going`, `org destroy`, the deletion of the repository by hand, and `reset` (P2.9) back
  to nothing. Amended 2026-10-21: the project repository is this one, whose harness is the
  richer test, with a rule with paths, a skill, permissions and, since the move of the toolkit
  into it, the global instructions and ten skills for the judge to place; `w2going` follows.
  Your user slug is `danidani23`, the lowercase login, as the code derives it. The
  personal level moves from [toolkit/](../../toolkit/) into
  `declarations/users/danielmolnar/` in the org repository and reaches `~/.claude/` by symlinks
  into the org repository's local clone, which replaces `install.sh` (D1). `w2going`'s eight
  committed `.claude/rules/*.md` and the project part of its `CLAUDE.md` become project
  declarations under `declarations/organizations/dani/projects/w2going/`, and the generated
  files replace the committed ones (D4). Fingerprint today: one root commit, `1febe175`. Work
  inside `w2going` happens from a session there or by the user running the tool, never from a
  session here. This repository's own harness, `CLAUDE.md`, `.claude/rules/docs.md` and
  `.claude/settings.json`, was untracked on 2026-10-15, before the first push; at the pilot it
  becomes the project level of `rein` in the org repository, written back by `sync`. Until
  then a fresh clone of this repository has no harness.
  Gate: a session in `w2going` lists the same rules and skills as before the
  migration, `sync --report` shows no drift, and the rollback leaves no trace. Blocked by P2.2
  to P2.5, P2.7 and P2.9.

## P4 — `rein ui`

D45 and its [ADR](../decisions/2026-10-27_rein-ui-a-gateway-served-to-the-browser.md); D46 for
the commands the page offers. Gate per item: `task rein:check` green, and the item's pages
checked by you in the browser before its commit. Order of work, by the user (Q15): P4.1, P4.2,
P4.3, P4.6, P4.4, P4.5, P4.7, P4.8; the items below stand in that order. The phase P5 comes
between P4.3 and P4.6 (Q21 a). P4.9, split from P4.3, follows P4.3 directly.

- ✅ **P4.1 — `rein ui` serves the machine's page in the browser, guarded.** [EXECUTED] A new
  gateway `internal/app/0_gateway/web`, started by the CLI's `ui` command; the gateway table
  of [architecture.md](../architecture.md) and the architecture test's `allowed` map gain its
  row. It listens on 127.0.0.1 on a free port, prints the URL and opens it with the operating
  system's command through `adapters/execute`. The token exchanged for a cookie, and the
  `Host` and `Origin` checks, follow the ADR; Ctrl+C stops it. One page: the machine, from
  `Status`. Templates, script and stylesheet are embedded; no module is added. Tests with
  `httptest` over the fakes, the guards among them.
  Built 2026-10-27 and checked by the user in the browser (Q17). Deviations: `--no-browser` prints
  the address without opening it, for a machine without a browser, and lets the end-to-end
  test run without one; no script yet, since nothing on the
  page needs one before P4.3; the token is 128 bits from `crypto/rand.Text`, the cookie named
  after the port so two runs keep apart; Ctrl-C ends the run with exit code 130, as it ends
  every command that is not running a program.
  Amended 2026-10-27 by the user (Q13) after the first look: every page gets a frame, with
  the logo and the full name, Agents Rein, top left, a menu on the left with This machine,
  and the version at the foot of the menu. The two dropdowns of the top bar arrive with
  P4.2, which gives them something to switch.
- ✅ **P4.2 — The organisation and user dropdowns, and the Projects page.** [EXECUTED]
  Rewritten 2026-10-27 by the user (Q11 C1, Q12 E2, Q13); the views it held before are P4.5;
  Explore project renamed Projects (D46). Reads only, without the lock, behind the login gate:
  - in the top bar, the connected organisations and the logins on this machine, each a menu
    of links. The choice is carried in the URL and changes only what is shown, never the
    active organisation or the login that acts;
  - Projects in the left menu, one project at a time, chosen from a dropdown of every project
    of the chosen organisation's repository, those cloned here marked; its teams and labels;
    how many settings each level gives, how many a skip list took out, and the problems that
    would make `sync` refuse;
  - the resolution as a tree, level, then kind, then setting, each saying why it applies:
    its level's tie to the project, the labels that selected it, required or default, and
    what it replaced; then the skipped settings, each with its skip list and exception;
  - the user level is the chosen login's: `ResolveProject` takes the user, which today is
    always the login that connected the organisation;
  - for a project cloned here, the files `sync` wrote, each as written, edited by hand or
    missing.

  Built 2026-10-28 and checked by the user in the browser, detailed feedback to follow.
  Deviations: a menu with one entry
  shows as plain text; an address naming an organisation, a login or a project this machine
  does not have answers 404 with a notice; the page opens on the first project cloned here,
  else the first project; the projects on This machine lead to their page. A rule carries no
  description, so a rule shows its id, a skill the description of its `SKILL.md`, and a hook,
  permission set or tool server its `description`; a file sync wrote from no declaration shows
  the ledger's `generated`. `ResolveProject` takes the login; `rein resolve` and the MCP tool
  pass none and keep the login that acts. The files come from a new query, `SyncedFiles`.
- ✅ **P4.3 — The way a command runs from the page; sync, reset and propose.** [EXECUTED]
  Extended 2026-10-27 (D46) with the pattern every later action follows and with `reset
  project`.
  - The pattern: a form asks what the CLI asks; a preview says what will change, the summary
    the CLI prints before its confirmation; a confirmation; the steps as they run, with a
    Cancel that does what Ctrl-C does, so the workflow undoes what it did; the result, with
    the next step named. One action at a time, as the machine lock allows one writer.
  - Each action passes the login gate and takes the machine lock for itself alone, with the
    CLI's wait.
  - Progress reaches the page as server-sent events built from `ProgressEvent`, through the
    page's one hand-written script, which also drives Cancel and the dropdowns.
  - On the Projects page, for a project cloned here: sync of it, or of every clone as
    `sync --all` does (`SyncClone`); reset of it, as `rein reset project` does
    (`RestoreProject`); and, when a proposal waits, its candidates with their include, level
    and conflict, which a new operation writes into the candidate files before
    `ProposeDeclarations` runs as today and refuses an unresolved conflict as today.

  Built 2026-10-28 without propose, which moved to P4.9 so the pattern lands checked on its
  own; waiting for your check in the browser. Sync of a clone or of every clone and reset
  project run from the Projects page. Deviations: the preview of sync names the files edited
  by hand, and the page asks before syncing although the CLI does not, as the pattern does
  for every action. Cancel stops the program the action waits for; between two programs
  there is nothing to stop, and the page says so, where the CLI's Ctrl-C would quit and end
  `rein ui` with it. The interrupt is handed to the page by the CLI's `ui` command, so the
  web gateway imports no adapter. A failed action shows no next step; its message names the
  way on. The menu leads to the running or last action. Done 2026-10-28 without the check in
  the browser, which the user waived: the pages become the app's window (D50), where P6.3
  checks them.
- ✅ **P4.9 — Propose from the page, the candidates reviewed there.** [EXECUTED] Split from
  P4.3 on 2026-10-28. When a proposal waits in a clone, the Projects page shows its
  candidates with their include, level and conflict; a new operation writes the choices into
  the candidate files, then `ProposeDeclarations` runs through the pattern of P4.3 as it runs
  today, refusing an unresolved conflict as today. Moved 2026-10-28 (Q39 a, D54): built after
  P6.3, as a page of the app.

  Built 2026-10-30, accepted by you on 2026-11-28 (V1.2: a waiting proposal reviewed from its
  clone on Projects, its choices saved). A clone's section names each proposal
  waiting in it with Review and propose, which opens its review: each candidate with the
  comparison, the distiller's advice and its notes; a box for whether it goes, or for one in
  conflict the resolution drop, override or amend; and its level, among the organisation, the
  project's teams, the project and the user's own (`ReviewProposal`, a query). Save the
  choices writes them into the candidates' files under the machine lock
  (`ProposalFiles.SaveChoices`, through `Proposal.Choose`, which refuses a choice for a
  candidate no longer where the page showed it). Below, what propose will do with the choices
  as saved, the plan `rein propose` prints before it asks, or why it refuses, an unresolved
  conflict among them; Propose runs `ProposeDeclarations` and the outcome leads to the pull
  request. The plan's and the outcome's sentences moved into `wording` (`Propose`,
  `Placement`, `Proposed`), so `rein propose` prints what the page shows. Deviations: the
  plan is made under the machine lock, since it pulls the organisation's clone, as the CLI
  holds it, with a holder of its own so a `rein propose` in line never joins the preview;
  saving rewrites each candidate's file, so a comment a person added there goes, its fields
  and text stay; a proposal of before folders is refused for the page and stays the
  terminal's; the pull request's title is propose's own, without `--title`; applyIf,
  doNotApplyIf, enforcement and the text stay edits in the files. Checked here: the gate and
  the window's tests over the fakes.
- 🟢 **P4.6 — Init from the page.** [PENDING] Added 2026-10-27 (D46, Q15, Q16 G2), built
  before P4.4. "Add a folder…" at the end of the Projects dropdown opens a folder browser
  served by rein over the home folder: folder names only, never a file's content, the git
  repositories marked and those rein already manages set apart, since a browser never tells
  a page where a chosen folder lives
  ([MDN](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/input/file)).
  For the chosen repository, a form picks its project record or creates one, as `rein init`
  asks; then `InitializeProject` moves the harness into a snapshot and commits the move-out
  as it does from the terminal.
- ✅ **P4.4 — Distill from the page.** [EXECUTED] `DistillHarness`, offered on the Projects page
  when the project's snapshot is not distilled yet, with the distiller's progress shown on
  the page over its 5 to 10 minutes. The lock is held for the run, as the CLI holds it.

  Built 2026-10-29 by D60, accepted by you on 2026-10-30: a Distill button on a clone whose
  snapshot is not distilled, its preview, and the run with the distiller's progress; what
  distill did, from the candidates to the distiller's conversation, is `wording.Distilled`,
  which `rein distill` prints too, the conversation still its last line (Q49).
- 🟢 **P4.5 — The organisation's declarations, their reach and its proposals in the page.**
  [PENDING] Split from P4.2 on 2026-10-27; extended the same day (D46) with
  `declaration edit` and `remove` and with `lint`. Reads behind the login gate where the
  command has one; each change through the pattern of P4.3:
  - its teams and projects (`DescribeOrganization`);
  - its declarations by level (`ListDeclarations`, `DescribeDeclaration`), each editable or
    removable as `rein declaration edit` and `remove` do, a pull request each;
  - the reach of one declaration: the organisation's tree drawn as SVG by the gateway, with
    the projects it reaches lit (`resolve.Reaches`);
  - the pending proposals (`PendingProposals`);
  - a declarations folder linted, as `rein lint` does.
- ✅ **P4.7 — The Organisation page.** [EXECUTED] Added 2026-10-27 (D46). Through the pattern of
  P4.3: `org create`, `connect`, `use`, `disconnect` and `destroy`; `team create`, `list` and
  `edit`; `project create`, `list` and `edit`; `label list`, `add`, `remove` and `set`.
  Reshaped 2026-10-30 by D67 (Q63 a): an Organisations entry in the menu with the list under
  the account filter, Create and Connect in its action bar, Use and Disconnect on each row, and
  a page per organisation for its teams, projects and labels; the Organisations table leaves
  This machine. Next after P7.6.

  Built 2026-10-30, accepted by you on 2026-11-28 (V1.4: the Organisations list and an
  organisation's own page). Organisations sits after This machine
  in the menu: a row per connected organisation under the account filter, its name leading to
  its page, its repository, the account it acts with, its projects and the clones of them
  here, with Use, offered for one not active, and Disconnect. Its action bar holds Create and
  Connect. An organisation's page holds what the row says, its teams with their projects, its
  projects with their teams, labels and whether each is cloned here, leading to its Projects
  page, and its label registry, read from its clone as it is; its action bar holds Use and
  Disconnect. Create asks what `rein org create` asks on a terminal, the account when several
  are logged in, the name, the owner with the ones GitHub knows offered, the repository, the
  visibility and the description, each left empty taking the CLI's default
  (`CreateOrganizationRequest.WithDefaults`, which the CLI now uses too); Connect asks for the
  repository and the account. Each runs its workflow under the machine lock; Disconnect's
  preview is the plan `rein org destroy` prints (`PlanDisconnect`, a query the CLI now uses
  too). Every sentence both sides show moved into `wording`: `Connected`,
  `OrganizationCreated`, `Disconnect`, `Disconnected`, `CreateOrganizationIntro` and
  `CreateOrganizationExplanation`; the page's own are `UseOrganization` and
  `ConnectOrganization`. This machine names the organisations in one line leading to the
  page. The action form gained text fields and menus (`formInput`). Deviations: Create's form
  is its confirmation, its answers on the page as they go, where the CLI repeats them in a
  summary before it asks; `destroy`, and changing teams, projects and labels from the page,
  are P4.10. Checked here: the gate and the window's tests over the fakes.
- ✅ **P4.10 — Changes on an organisation's page.** [EXECUTED] Split from P4.7 on 2026-10-30.
  Through the pattern of P4.3, on the organisation's page: `team create` and `edit`, `project
  create` and `edit`, `label add`, `remove` and `set`, and `org destroy`, which disconnects and
  then shows the steps to delete the repository by hand.

  Built 2026-11-01, accepted by you on 2026-11-28 (V1.5: the forms of the changes and
  Destroy's preview). The organisation's action bar holds New
  team, New project and New category beside Use and Disconnect, and Destroy last; each team
  and each project has Edit on its row, each label category Add value, Remove value and
  Change. Each form asks what the command asks on a terminal: a team's name and description;
  a project's name, description, its teams as boxes, a group per label category, one value or
  several as the category takes, with none offered where it is optional, and its path; a
  value and its description, or a new category with its first value and whether it is
  required and takes several; the values to remove, one a project carries or the last of its
  category shown and refused as the workflow refuses it; whether a category is required and
  takes several. Each runs its workflow under the machine lock and its outcome leads back to
  the organisation's page. Destroy previews as Disconnect does, then runs it and shows the
  steps to delete the repository by hand, its settings on GitHub a link. The sentences both
  sides show moved into `wording`: the intros, the explanations of the push, what each change
  did, and destroy's steps (`RepositoryStays`, `DeletionSteps`). The action form gained groups
  of boxes, and an outcome a link back into rein. Deviations: a project's optional categories
  are a group each, where the CLI asks them in one list, so two values of a category that
  takes one cannot be picked; a missing team or required label is refused on the form, before
  anything runs. Checked here: the gate and the window's tests over the fakes.
- ✅ **P4.8 — The machine's actions on This machine.** [EXECUTED] Added 2026-10-27 (D46, Q14
  R1). `login`, its device flow's code shown on the page, and `logout`; `update`, which then
  asks for `rein ui` to be restarted, since it replaces the program serving the page;
  `reset machine`; `key remove`. `key set` stays in the terminal: the key goes from standard
  input to the keychain and never into a page.

  Login and logout built 2026-10-29 (D58, D59), accepted by you on 2026-10-30: Log in on
  This machine runs the `Login` workflow, which reports GitHub's code with a button to its page
  that the window opens in your browser, waits for the approval without the lock, and keeps
  the token under it; Cancel ends the wait. Log out has its preview. `rein login` runs the same
  workflow and prints its steps. Update, reset machine and key remove built the same day, the
  plans as queries (`PlanUpdate`, `PlanReset`) and every sentence from `wording` (D60), so the
  CLI's update and reset machine print what the page shows. Deviations: update is offered by
  `rein ui` in a browser only, since the app's window is a build of its own that a release of
  rein does not replace, and the app's own release is P6.5; the keys listed are those an
  organisation's distiller names and the keychain holds; reset machine from the window is
  confirmed in its preview, the window's own click.

## P5 — The scheduled check

D47 and its [ADR](../decisions/2026-10-28_a-scheduled-check-between-sessions.md). Built after
P4.3, whose Sync the notifications lead to; the rest of P4 follows (Q21 a). Gate per item:
`task rein:check` green; the scheduler and the notifications checked by you on your machine
before the commit. Amended 2026-10-28 by D50 and D54: the check runs inside the app instead of
the system's scheduler, so P5 is built with the app, after P6.1 to P6.3, and the notifications
are the app's.

- ✅ **P5.1 — One run of the check.** [EXECUTED] The command the scheduler starts, named when
  the item is designed. It compares the clones' rein folders and the agent's home with the
  ledger and the placements, time and size first and a hash only for what changed; every few
  minutes it asks whether each organisation's main branch moved; it syncs the projects set to
  automatic sync, under the machine lock as any sync; it records what it found in rein's home
  so each finding is told once, and prints it when run by hand. Tested over the fakes.
  Amended 2026-10-28 (D50): the app runs it every minute while it runs, and the owner keeps
  what it found; run by hand, it still prints.

  Built 2026-10-29 as `rein check`, accepted by you on 2026-10-30: the
  `Check` workflow, the `findings` service, which keeps `check.yaml` in rein's store, and
  `Clones.Moved`, over the new `RemoteHead` and `Head` of the repository port, `git ls-remote
  origin refs/heads/main` against `git rev-parse HEAD`. The app runs it every minute under the
  machine lock, asks the organisations every five, and notifies each new finding with Open.
  Deviations: a clone of a moved organisation that is not set to automatic sync is a finding,
  behind, until its next sync; an automatic sync stays a finding for an hour, so the status
  line can say that `/clear` loads it; every file sync wrote is hashed at each run, rather than
  its time and size first, since the files are few and small; the finding kinds live in the
  `machine` library, which the gateways may name.
- ✅ **P5.2 — The automatic-sync setting, from the CLI and the page.** [EXECUTED] Off, every
  project, or chosen projects (Q20 M1), kept in the machine's state per project clone (D48),
  which is the encrypted store from P6.2 on (D51).

  Built 2026-10-29, accepted by you on 2026-10-30: `rein auto-sync [on|off]`
  with `--path` or `--all`, and a switch per clone on the Projects page, which waits for its
  turn at the machine lock as any change; kept as `auto_sync` on the clone in the state.
- ⏸️ **P5.3 — Turning the check on and off.** [DEFERRED] By a command the developer runs (D49): a
  launchd agent with `StartInterval` on macOS, a systemd user timer on Linux, a Task Scheduler
  task on Windows, written and removed by rein; `rein reset machine` removes it too. Dropped
  2026-10-28 by D50: the check runs while the app runs, and the app starts at login when the
  developer turns that on (P6.3).
- ⏸️ **P5.4 — The notifications.** [DEFERRED] `display notification` on macOS; the Linux and
  Windows mechanisms chosen, with their sources, when the item is designed. Each says what
  synced and that `/clear` loads the rest in an open session, or what changed in which folder.
  Dropped 2026-10-28 by D50: the app's native notifications say the same, with a button that
  opens the page concerned (P6.3).
- ✅ **P5.5 — The findings in the page.** [EXECUTED] This machine and the Projects page show
  what the check found and since when, and the setting of P5.2.

  Built 2026-10-29, accepted by you on 2026-10-30: This machine lists every finding with since when
  and a link to its page, and when the check last ran; a clone on the Projects page shows what
  concerns it beside its files, and its switch.
- ✅ **P5.6 — The findings in Claude Code's status line.** [EXECUTED] Added 2026-10-28 by the
  user (Q24 a, Q25 both). A command prints one line of what the check found, such as the
  organisation having changed and `/clear` loading it, for Claude Code's status line, which
  runs a command and shows its output at the foot of the session
  ([docs](https://code.claude.com/docs/en/statusline)). Two ways in: rein writes the status
  line into a clone's settings when the developer opts in, since it would replace one of
  their own; or the developer's own status line script calls the command.

  Built 2026-10-29, accepted by you on 2026-10-30: `rein check --line`
  prints one line for the clone the folder is in, from what the check last found, and takes
  no lock; `rein status-line on` has the next sync write it as the clone's `statusLine`, never
  over one of the developer's own, which sync names in a note, and `off` takes it out.
- ⏸️ **P5.7 — Notifications from the open page.** [DEFERRED] Added 2026-10-28 by the user
  (Q24 a). While a tab of `rein ui` is open, it shows the check's new findings through the
  browser's notifications, which a page on 127.0.0.1 may ask for, being a secure context
  ([MDN](https://developer.mozilla.org/en-US/docs/Web/Security/Secure_Contexts)). Dropped
  2026-10-28 by D50: the app's native notifications replace them, and a page without the app
  still shows the findings (P5.5).

## P6 — The app that owns the machine

D50 to D54, the [app ADR](../decisions/2026-10-28_an-always-running-app-owns-the-machine.md) and
the [store ADR](../decisions/2026-10-28_the-machine-state-in-an-encrypted-store.md). Built after
P4.3 and P4.9, before P5 and the rest of P4 (D54). Each item is designed and approved before it
is built. Gate per item: `task rein:check` green; the existing tests of every command pass
through the owner; [architecture.md](../architecture.md) and the architecture test change with
the code; what a test cannot reach, such as the window, the tray, the notifications, the
keychain and the signing, is checked by you on your machine before the commit.

- ✅ **P6.1 — The owner and its clients.** [EXECUTED] `rein` gains an owner mode without a
  window (D52): it listens on a Unix socket in rein's home that only the developer's account
  can open, runs each command it receives with today's command code, and exits when idle.
  `rein`, the session-start hook and the tool server relay their command to it and start it
  when none answers (D55, D57): the command line, the folder, the environment and whether a
  terminal is attached go first, then input, output and Ctrl-C as frames, then the exit code.
  An owner built differently from the client, by version or by binary, stops taking commands,
  finishes the running ones and exits, and the client starts a fresh one. `version`, `lint`
  and help run in the client's own process. What is shared by the whole process today becomes
  per command: the folder relative paths resolve against, the environment lookups, the
  environment and PATH of the programs run, and what Ctrl-C stops. Until P6.7 a second change
  waits for the machine lock as it does today. The owner works on today's `state.yaml`, so
  P6.2 changes one adapter. Tested over the fakes and over a real socket in a temporary
  folder, on the three operating systems of CI.

  Built 2026-10-28. The owner mode is `rein owner`, which `runRein` in `main` handles, so help
  does not list it; the gateway is `internal/app/0_gateway/owner`, and `cli.RunFor` runs a
  command for a `Caller`. Deviations: the owner ends after 15 minutes without a command; a
  build is told apart by its version and the size and time of its binary, so two builds of
  one version do not share an owner; a socket path longer than a Unix socket holds goes to the
  system's temporary folder under a name made from the home; on Windows the socket gets no
  mode, the folder's access list protecting it; a caller that disappears counts as Ctrl-C
  twice, and a third Ctrl-C quits the relaying `rein` at once while the command finishes in the
  owner; `rein ui` opens the browser from the owner. Until P6.7 the second of two changes waits
  for the machine lock and names the owner's own process as the one holding it.
- ✅ **P6.2 — The encrypted store.** [EXECUTED] bbolt, every value encrypted with AES-GCM, the
  key made at the owner's first start and kept in the system's keychain (D51). The state, the
  ledger and the snapshots move in at the first start and are read back before the files are
  removed; the organisations' clones and the proposals stay files. A command shows the store's
  content through the owner; `rein reset machine` empties it and removes the key; a store that
  is gone or does not match its key is named, never replaced by an empty one.

  Built 2026-10-29. The store is the `Documents` port and the `vault` adapter, `store.db` in
  rein's home; each document keeps the name its file had, so the ledger's references to
  snapshots by path need no migration, and a snapshot is found by its name alone, which the
  messages now show and `rein distill --snapshot` takes. The view command is `rein store
  [document]`. bbolt v1.5.0 joins the module and raises `golang.org/x/sys` to v0.45.0 and
  `pflag` to v1.0.10, the versions it requires. Deviations: the store is opened for each
  operation and closed after it, one operation of a process at a time, so a background process
  of another build waits only for an operation and Windows can delete a test's home; the key
  is read once per process; the store is made at the first write, or at the first operation
  when there are files to move in, so a read on a new machine writes no key; without a usable
  keychain the key is `store.key` beside the store, readable by the developer alone; each
  value is bound to its document's name, so one moved under another name fails to open as one
  changed does, while the names themselves stay readable in the file; `rein reset machine`
  erases the store and its key, then keeps the logins and the placements it could not remove
  in a new store with a new key, as the reset kept them in `state.yaml` before; the
  `state.yaml.previous` copy lives on as a document; `Ledger.Delete`, `DeleteInserts` and
  `Snapshots.RemoveAll` went, the erase doing their work. Recorded in the store ADR's
  amendment.
- ✅ **P6.3 — The app.** [EXECUTED] A Wails v3 program in this module, built with cgo on each
  operating system, that is the owner plus a window showing the pages of `rein ui` through
  their handler, an icon in the menu bar or tray, native notifications whose button opens the
  page concerned, one instance at a time, and a start at login the developer turns on. Where
  it is installed, the CLI starts it when no owner answers. Checked by you on macOS; Linux and
  Windows when a machine of each is at hand.

  Built 2026-10-29, checked by you on macOS on 2026-10-30 with `task app:try`. The app is `rein`
  built with the `app` tag (`cmd/rein/app.go`), one composition root for both, so `rein`
  without the tag links no Wails and stays without cgo; started without a command, or with
  `rein app`, it is the app. It is the background process of rein's home that never ends when
  idle; a `rein owner` there makes way for it (`owner.Supersede`). It serves the CLI of its
  own version, a different binary, and tells a CLI of another version that it stays, which the
  CLI reports with the update to run (`owner.Server.Stays`, `Accepts`). The window serves the
  routes of `rein ui` through Wails' asset handler without the token guard (`web.Window`),
  since only the app's webview reaches it. Deviations: Wails v3.0.0 joins the module and
  raises `golang.org/x/sys` to v0.48.0 and `golang.org/x/sync` to v0.23.0; the app is found in
  `/Applications/Rein.app` or `~/Applications/Rein.app` on macOS, or where `REIN_APP` names it,
  until P6.5 fixes where the packages install it on Linux and Windows; the icon is a ring drawn
  by the program until the app has artwork; notifications are registered with an Open button
  and their first sender is P6.4; on macOS 13 and later a start at login opens the window,
  since the system's login item passes no arguments; the app's own pages run with the app's
  environment, which an app started from the Finder has without the shell's PATH. Found while
  building it, with its test first: an idle `rein owner` that made way for another build ended
  before its answer left, so the client saw a broken connection; it now answers first. Checked
  here: the gate with `go vet -tags app` on macOS, the build on macOS and a build for Windows
  from this machine, and the built app on a scratch home serving a `rein` of its version
  without a `rein owner`, and quitting on a signal. Not checked: the window, the tray, the
  notifications and the start at login, which are yours; Linux, whose build needs WebKitGTK.

  Found in your check on 2026-10-29, with its test first: Log in turned the window white. Every
  action answers its form with a redirect, and WebKit does not follow a redirect from the app's
  own handler, as Wails' asset server notes. The window's pages now answer a redirect with a
  page that leads on by itself (`web.withoutRedirects`), while `rein ui` in a browser keeps
  real redirects. The run page's script, where its stream of steps fails, now reloads the page
  every two seconds until the action ends. Checked by you on 2026-10-30: the window, the menu
  bar icon and its menu, and Log in through the window. Not checked: the notifications, whose
  senders are P6.4 and P5, and the start at login.
- ✅ **P6.4 — Confirmation in the app.** [EXECUTED] A reset of a project or of the machine, or a
  sync with `--force`, asked from the command line waits for a confirmation in the app's
  window, and the CLI says where it waits (D53). Touch ID and Windows Hello are looked into
  here, with their sources. Without the app, the terminal question asks as today.

  Built 2026-10-29, accepted by you on 2026-10-30. The port is
  `ports.Confirmer`; the window's `web.Confirmations` implements it with a Confirmations page,
  which only the window serves, never `rein ui` in a browser, whose token an agent can read in
  the terminal; the CLI's `confirmChange` asks it for each of the three commands, through the
  `Caller` the app gives each command it runs. A question shows the window at the page and
  sends a notification with Open, the first sender of P6.3's notifications. Deviations:
  `--yes` does not skip the window, since an agent types it as easily as a person; `sync
  --force`, which never asked in the terminal, asks in the window; Ctrl-C while waiting ends
  the command with nothing changed. Looked into: Touch ID through Apple's LocalAuthentication,
  whose policy of the device owner authenticates "in macOS with Touch ID, Apple Watch, or the
  user's password", since macOS 10.11
  ([Apple](https://developer.apple.com/documentation/localauthentication/lapolicy/deviceownerauthentication)),
  evaluated by `LAContext.evaluatePolicy`
  ([Apple](https://developer.apple.com/documentation/localauthentication/lacontext/evaluatepolicy(_:localizedreason:reply:)));
  Windows Hello through `UserConsentVerifier`, which "performs a verification" with "a
  Microsoft Passport PIN, Windows Hello biometric, or fingerprint reader", where a desktop app
  calls `RequestVerificationForWindowAsync` of `IUserConsentVerifierInterop` with its window's
  handle ([Microsoft](https://learn.microsoft.com/en-us/uwp/api/windows.security.credentials.ui.userconsentverifier)).
  Both stand behind a click in the window; not built here, P6.8 holds the choice.
- 🟢 **P6.5 — The app's release.** [PENDING] Waiting for you (Q44, 2026-10-29): the Apple
  Developer Program and a company for Windows' signing come later. Built on GitHub's macOS, Windows and Linux
  runners; signed and notarised on macOS, signed through Artifact Signing on Windows, packaged
  as `.deb`, `.rpm` and AppImage on Linux; released together with `rein`. Needs from you
  (you): enrolling in the Apple Developer Program, 99 USD a year, and an Azure subscription
  with identity validation for Artifact Signing, 9.99 USD a month for the Basic tier, as an
  organisation unless you are in the United States or Canada. You are in Switzerland
  (2026-10-28), where Artifact Signing's public certificates go to organisations only
  ([quickstart](https://learn.microsoft.com/en-us/azure/artifact-signing/quickstart)): a
  company of yours signs, and without one this item starts by researching other sellers of
  code-signing certificates.
- 🟢 **P6.6 — The app's own keychain section on macOS.** [PENDING] The store's key, the GitHub
  tokens and the providers' keys move from the login keychain into the signed app's keychain
  section, which only the app reads (D51). Needs the signed build of P6.5.
- ✅ **P6.7 — The collision rules.** [EXECUTED] Added 2026-10-28 (D56), built after P6.1. Inside
  the owner, R1: a read never waits; R2: changes wait in the order they arrive, and the waiting
  command prints what it waits for, which command, started by whom and since when, instead of
  failing after 5 seconds; R3: a command identical to the running one, same command line and
  folder, waits for it and prints its outcome instead of running twice. R4 is P6.4.

  Built 2026-10-29. The machine lock is `localstate.Queue`, one per process and rein home, in
  front of the lock file, which only the first in line takes, against a rein of another
  build still finishing its commands; the page's actions queue through it too, as the CLI's
  command they do (`rein sync`, `rein sync --all`, `rein reset project`) in the clone's
  folder, so a page sync and a terminal `rein sync` there are identical. Deviations: "by
  whom" is the caller as rein knows it, a terminal, the session-start hook, the page or a
  program without a terminal; "its outcome" is how the identical command ended, its error or
  that it worked, with its exit code, not a replay of its output; the lock goes back with
  the command's outcome when the command ends, not at the command's own release, and a
  command that holds it never asks again; `org list` no longer takes the lock, while the
  `list` commands that pull the organisation's repository still wait, since the pull changes
  its clone; a lock file naming this very process is taken over as left behind, since only
  the first in line asks for it. The waiting has no time limit: Ctrl-C, Cancel on the page,
  or Claude Code ending a hook it waited too long for, leaves the line.

- 🔨 **P6.8 — The confirmation passes the system's own authentication.** [IN PROGRESS] Added
  2026-10-29 from what P6.4 looked into. Confirm in the window asks for Touch ID on macOS and
  Windows Hello on Windows before the command runs, so a program that clicks for the developer
  cannot confirm either. Options: (a) both, through cgo on macOS and Windows' COM interface
  from Go, which the app's Wails already links (`go-ole`); (b) macOS only, the platform
  checked by you; (c) neither, the click stays enough. Recommended: (b), then Windows with
  P6.5's signing. Blocks nothing.

  Chosen 2026-10-29 by the user (Q43 b): macOS only. Built 2026-10-29, waiting for your check
  in the app: `web.Confirmations.Verify`, which the app sets to LocalAuthentication's policy of
  the device's owner through cgo (`cmd/rein/verify_darwin.go`); a Confirm counts once it
  passes, a refused one leaves the question waiting and says why, a Decline needs no check.
  Windows Hello waits for P6.5's signing.

## P7 — Accounts and what needs you

D61 to D65, decided 2026-10-30 after the first look at the app. Built after P6.3, in the order
P7.1, P7.2, P7.3, P7.4, P7.5: the red count is the length of P7.3's list, so it follows it.
Gate per item: `task rein:check` green; what a test cannot reach, the menu bar and the start
at login, checked by you in the app.

- ✅ **P7.1 — rein starts at login.** [EXECUTED] The app registers its login item at its
  first start; the menu bar menu holds Open rein and Quit rein (D64).

  Built 2026-10-30, accepted by you on 2026-10-30. Deviations: Wails tells a login item never
  registered from one turned off in System Settings apart from neither, so the store records
  that the app registered it, `login-item.yaml`, and a reset of the machine lets it register
  again; only an app installed where the CLI finds it, `/Applications/Rein.app` or
  `~/Applications/Rein.app`, registers (`startsAtLogin`), so `task app:try` never adds a dev
  build to your login items; Linux and Windows register nothing until P6.5 fixes where their
  packages install the app; on macOS the login item still opens the window, as P6.3 notes.
  Your check now covers the menu bar menu only (Q59 a, 2026-10-30): a dev build never
  registers, so the login item is checked with P6.5's real install.
- ✅ **P7.2 — Accounts.** [EXECUTED] The state keeps accounts, its version raised so an
  earlier rein refuses it, today's logins moved in as GitHub accounts (D19, D61). `rein account
  add`, `account list` and `account remove`, `rein login [account]` and `rein logout
  [account]`, an Accounts page with Add account, Log in, Log out and Remove; adding and
  removing are workflows that the CLI and the page both run. `--login` becomes `--account`.
  With no account, the window opens on Accounts.

  Built 2026-10-30, accepted by you on 2026-10-30. The state is version 2, `accounts` with
  host, login and the time added; a version 1 file's logins become GitHub accounts as it is
  read (`localstate.migrate`). The workflows are `AddAccount`, `Login`, which logs a named
  account in again, and `RemoveAccount`, with `PlanRemoveAccount` as its query; adding and
  logging in share the device flow's three steps (`deviceFlow`), and a code approved as
  another account than the one named keeps nothing. `credentials.Standing` tells a logged-in
  account from one whose token is gone or cannot be renewed, which `rein status`, `account
  list` and the pages show. Deviations: the keychain keeps a token under the login alone
  until a second host makes the host part of its name; `rein account remove` asks for a
  confirmation, in the app's window when the app runs (D53), as a removal does; `rein login`
  with several accounts and none named is refused and names them; the top bar's User choice
  stays until P7.3 makes it the account filter. Checked here: the gate, and the built binary
  on a scratch home whose `state.yaml` of version 1 moved into the store as an account, then
  logout, list, status and remove. Not checked: the device flow against GitHub and the
  Accounts page in the window, which you accepted on 2026-10-30.
- ✅ **P7.3 — Notifications.** [EXECUTED] The query of what needs you (D63), the
  Notifications page and `rein notifications`, both filtered by `--account` or the page's
  account choice; the check finds an account whose token GitHub refuses and a new release of
  rein. The top bar's User choice becomes Account, with every account as its first entry
  (D62).

  Built 2026-10-30, accepted by you on 2026-10-30. One rule makes the list for both sides,
  `orchestration.NotificationsOf`, and one narrows it, `ForAccount`; `FilterByAccount` narrows
  the status to one account for `rein status --account`, `org list --account` and This
  machine. The status now carries the check's findings and a newer release from the daily
  look at the releases rein already kept. When the check asks the organisations it also asks
  GitHub whose each token is; a 401 is `ports.ErrTokenRefused` and becomes a logged-out
  finding until a login of that account drops it (`findings.Drop`). A confirmation's account
  is the one of the clone its folder is in, and the Confirmer port lists the ones waiting.
  Deviations: the top bar's Organisation choice still lists every organisation and the
  Account choice still picks the user level Projects resolves, so a project can be seen as
  another account, as before; an automatic sync done is told once and not listed, since it
  needs nothing; a release in the window links nowhere, since the window has no Update until
  P6.5. One run of the gate hung for ten minutes in the architecture test, which passed alone
  in half a second and in the next full run; not reproduced since. Checked here: the gate and
  the tests of each layer. Not checked: the page in the window, which you accepted on 2026-10-30.
- ✅ **P7.4 — The red count.** [EXECUTED] In the menu bar beside the icon, and in the
  window's menu beside Notifications, refreshed after the check, a confirmation, and each
  command and action (D63).

  Built 2026-10-30, accepted by you on 2026-10-30. The window's menu counts on every page,
  built with P7.3. In the menu bar, macOS shows the count as the tray's label, white on red,
  through Wails' replaceable label parser (`countLabel`), so the icon stays a template the
  system tints; the app counts again at its start, after each check, when a confirmation is
  asked, after each command it serves and after each action of its window
  (`web.WindowParts.Finished`). Deviations: on Windows and Linux, whose tray icons carry no
  label, a red dot on the icon and the count in its tooltip, unchecked until a machine of
  each is at hand; the label is a red rectangle, which is how macOS draws a coloured label,
  not a round badge. Checked here: the gate, the app's vet for macOS and Windows and its
  bundle. Not checked: the menu bar, which you accepted on 2026-10-30.
- ✅ **P7.5 — The action bar.** [EXECUTED] One bar on every page, under the top bar
  (D65).

  Built 2026-10-30, accepted by you on 2026-11-28 (V1.1: the squares, their icons and hints
  in the window). A page sets the frame's `Actions`; the
  layout shows the title and, under it, the actions in a bar that stays at the top while the
  page scrolls: each a square with its icon, from `icons/` through the template function
  `icon`, drawn inline so it takes the theme's colour, its short name, and its hint on hover
  and keyboard focus, wrapping onto a second line in a narrow window (Q62 a). This machine
  holds Update, in a browser only, and Reset, drawn apart as one that undoes work
  (`pageAction.UndoesWork`); Accounts holds Add account; Projects holds Sync all; their
  buttons left the pages. Sync, Distill and Reset project stay on each clone's section, Log
  in, Log out and Remove on each account's row. Notifications, Confirmations, the previews and
  the run show their title alone. Deviations: first built as an Actions dropdown beside the title, replaced the same
  day by the bar (Q60 a), whose buttons became squares with icons (Q62 a); the four icons are
  Lucide's, version 1.57.0, copied with its licence into `icons/`, no module added. Checked
  here: the gate and the window's tests.

- ✅ **P7.6 — The Agents page.** [EXECUTED] Every coding agent rein knows of, as a pill
  with its logo, the installed ones highlighted, and `rein agent list` (D66).

  Built 2026-10-30, accepted by you on 2026-11-28 (V1.3: the Agents page, its pills and
  logos, and `rein agent list`). The port `AgentCatalogue` lists the
  agents with whether each is installed; its adapter, `agents`, holds the six with the command
  each maker's documentation names, `claude`
  ([Anthropic](https://code.claude.com/docs/en/setup)), `codex`
  ([OpenAI](https://github.com/openai/codex)), `agent`
  ([Cursor](https://cursor.com/docs/cli/installation)), `copilot`
  ([GitHub](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference)),
  `gemini` ([Google](https://github.com/google-gemini/gemini-cli)) and `opencode`
  ([OpenCode](https://opencode.ai/docs)), looked up on the caller's PATH as the Claude Code
  adapter looks up `claude`; main sets it on the services for each caller. The query `Agents`
  marks the ones with an adapter whose format rein compiles as supported and lists them first;
  `wording.AgentState` says where each stands for both sides. The Agents page sits after
  Accounts in the menu, one line per agent in a table, its logo and name a pill, the text
  about the list in a tile of its own (asked 2026-10-30). The logos are Simple Icons 16.35.0's, `fill="currentColor"` added, in
  `icons/agents/` with a notice of each one's source and licence; Codex shows Lucide's
  terminal. Deviations: Cursor's CLI is `agent`, a name another program may also have, which
  would show Cursor as installed; a Cursor editor without its CLI shows as not installed.
  Checked here: the gate, the adapter over a PATH holding one command, the query, the CLI and
  the page; on Windows the adapter's test names its command `codex.exe` (2026-11-18).
- ✅ **P7.7 — Home, and the login before everything else.** [EXECUTED] Added 2026-11-01
  (D68). Home at `/`, the logo and the first menu entry leading to it; This machine at
  `/machine`, with the release's and the check's links that named `/`. A gate in front of
  every route sends each request to Home while no account is logged in, except Home, the
  stylesheet, the login and the account's adding, the run page and the confirmations; the
  menu shows the other entries inactive and the top bar no filters. Logged in, Home's tiles
  count from `Status`, `DescribeOrganization` and `ListDeclarations`, each a link.

  Built 2026-11-01, accepted by you on 2026-11-28 (V1.6: Home, its tiles, and the login
  before everything else). `home.go` holds Home and the gate,
  `behindLogin`, in front of every route of both the browser's `rein ui` and the window; Home
  without an account offers a login per host from the list Add account shows (D61), GitLab
  named as planned, and with every account logged out one login per account with why it is
  out. The declarations counted are the five kinds the org repository's catalogue holds:
  rules, skills, hooks, permissions and tool servers. The app's first start on a machine
  without an account opens Home, where it opened Accounts. Deviations: the window's
  confirmations stay open while no account is logged in, since `rein reset machine` needs no
  login and waits on them; the refusals "not logged in" of the clone's actions and of propose,
  and the notices of This machine, Organisations and Projects that named the way in, are gone,
  since the gate leads such a request to Home first. Checked here: the gate over every page
  and an action, the open addresses, both ways in, an account added from Home, the counts
  under the account filter, the window's confirmations.
- ✅ **P7.8 — Release v2.0.0.** [EXECUTED] Added 2026-11-18 (D69). Done in this order: the
  rename of `--login` marked as breaking, in the commit that notes it in
  [commands](../commands.md); P7.5, P4.9, P7.6, P4.7, P4.10 and P7.7 checked in the app and
  committed; an upgrade from v1.3.0's release tried in a scratch home, the organisations,
  clones, ledger and snapshots v1.3.0 wrote found again by this build in the encrypted store;
  then `task rein:release` (you), GitHub's check green on that commit. Its notes say the app
  is not part of it (P6.5). Since D70 to D73, P7.9 to P7.12 come before the release too.
  The upgrade, tried 2026-11-29 with v1.3.0's macOS release (its checksum checked) in a
  scratch home against the end-to-end test's fake GitHub, run as a program: v1.3.0 logged in,
  created an organisation, a team and a project, and ran `init` and `sync` on a clone; this
  build's first command moved `state.yaml`, `removals.yaml`, the inserts and both snapshots
  into `store.db`, `rein store` gives each back byte for byte, `status`, `account list`, `org
  list`, `project list` and `resolve` show them, `sync` found the files v1.3.0 wrote through
  the moved inserts, `check` found nothing, `reset project` put the moved-out files back from
  v1.3.0's snapshot and marked the removals restored, and `team create` pushed through the
  moved clone. GitHub's check on the commits (fbf2e7b) failed on Windows: the checkout gave
  the window's templates CRLF line ends, which the pages embed, while the Agents and
  Organisations pages' tests expect LF; reproduced here in a clone with `core.autocrlf=true`.
  A root `.gitattributes` keeps LF in every text file on every checkout (Q112 a); the same
  clone with its rule passes the whole suite, and no file in the repository changes. The
  notes (Q113 a): the release's header in `.goreleaser.yaml` says it ships the command-line
  tool and the desktop app follows, a line that goes with P6.5; the notes' filters left out
  every `docs` commit, the breaking one behind v2.0.0 too, and now leave out only those of
  `docs`, `test` and `chore` not marked breaking. Released 2026-11-30 by you with `task
  rein:release`, GitHub's check green on c66d548 before it: the commit 0c4ad22
  `chore(release): v2.0.0` and its tag; the release page, marked latest, holds the files
  v1.3.0's held, the line on the app and the breaking change first among the changes; the
  macOS arm64 archive matches its checksum and answers `rein v2.0.0`; the Homebrew tap and
  the Scoop bucket moved to v2.0.0.
- ✅ **P7.9 — The login's code as a step of its own, and the spinner.** [EXECUTED] Added
  2026-11-18 (D70). The login's progress carries the code and until when it holds as fields
  of their own; the page keys that detail as the step "enter this code on GitHub", drawn on
  load and live, with Copy and Open GitHub while the login runs and the code alone once it
  has ended; a running step's line turns.

  Built 2026-11-18. `ProgressEvent` gains `Code` and
  `CodeExpiresAt`, which the login fills beside its sentence, so `rein login` in a terminal
  prints what it printed; the web gateway keys that detail as the step `enter this code on
  GitHub` with the line under it, "type it on GitHub's page and approve the Agents Rein app;
  it holds until HH:MM", so the page and its script draw the same; Copy uses the clipboard
  API and falls back to a selected field where the webview refuses it; the spinner is the
  stylesheet's alone and stands still where the system asks for less motion. The undoing of a
  step loses its dots as well. Checked here: the code's step while the approval waits, with
  nothing before it leading to GitHub, the code alone once the login ended, and the live
  event the script reads.
  Checked by you 2026-11-18 (V3): the code as its own step with Copy and Open GitHub, the
  spinner, and the code alone once the login ended.
- ✅ **P7.10 — The running action in a bar; the menu pages only.** [EXECUTED] Added
  2026-11-19 (D71). The layout's menu loses the run's entry; a bar above the action bar shows
  the run while it runs, on every page but `/run`, its name cut with an ellipsis and whole in
  its title, with the spinner of D70. Connect's run is named `Connect <repository>`, its
  address's last part without `.git`, where it named the address (a test first, which failed
  as reported). Checked here: the bar while a login waits and gone once it ended, none on
  the run's own page, a menu without the action after a sync, the connect run's name.
  Checked by you on 2026-11-28 (V4): the bar on another page while an action runs, gone
  once it ended, a menu of pages only, and Connect's run named by its repository.
- ✅ **P7.11 — Slugs and statuses as columns, every value at its planned length.**
  [EXECUTED] Added 2026-11-19 (D72). The templates call `cutName`, `cutPath` and
  `cutDescription`, which leave a value at its planned length whole and escaped and cut a
  longer one in a `span` whose title holds it whole; only text is cut, never a link, a form
  value or a title. Organisations gets the columns Slug and Status, the organisation's page a
  Status fact and Slug and Description columns for its teams and projects. Checked here: the
  three cuts and their escaping, a long repository on the Organisations page, the new
  columns. Checked by you on 2026-11-28 (V5): Slug and Status as columns of their own, the
  repository as its owner and name, the organisation's page's facts and columns, and a long
  folder cut at its start with the whole path on hover.
- ✅ **P7.12 — `rein lint` leaves out what git ignores.** [EXECUTED] Added 2026-11-19 (D73).
  The repository port's `IgnoredPaths` is `git ls-files --others --ignored --exclude-standard
  --directory -z`; the working copy's `Ignored` answers none outside a repository; the query
  `Lint` passes what it answers to `lint.Run` as paths to skip; `rein lint` and the MCP tool
  `lint` call the query. Checked here: the library's skipping, git's list with a folder ignored
  whole and a file with a space, none outside a repository, and `rein lint .` here back to no
  warnings.

## P8 — Every agent's settings through rein

D74 to D83, decided 2026-11-22 to 2026-11-28 after `init` and `distill` in a product
repository's clone passed over its Antigravity settings. Released as v2.1.0 after v2.0.0
(P7.8), Q94 a. Built in the order P8.1, P8.2, P8.3, then P8.5 and P8.6, then P8.9; P8.11
after P8.2; P8.4, P8.7 and P8.8 stand on their own. Gate per item: `task rein:check` green, with its tests in the
style of its layer ([architecture](../architecture.md)). Gate of the phase: in a scratch
clone with Antigravity's `.agents/`, a `CLAUDE.local.md` and no project record, `rein init
--yes` with the project's flags creates the record, binds, moves both out in one commit and
ends with a proposal ready for review; after `propose` and `sync`, a new file in
`.agents/rules/` stops the next sync, naming `rein capture`.

- ✅ **P8.1 — Rein knows the layouts of Antigravity, Devin Desktop and Windsurf, and
  `AGENTS.md`, and flags what looks like settings (D74, D78).** [EXECUTED] A read-only source
  per tool family beside Claude Code's adapter, naming its files as the
  [findings](../harness-management.md#antigravitys-and-devin-desktops-settings) list them;
  the simple signs report what no layout covers. Tests: each layout found in a scratch tree,
  a file rein wrote not counted, the signs listed and never moved.
  Built as a table rather than a port with an adapter per family (Q114 a, 2026-12-01): the
  rows only name paths, so the pure library `layouts` holds them, one row per family, and the
  query `SettingsOutsideRein` looks for them in a project folder. Claude Code's row comes from
  what its adapter names. The folders are walked on disk, ignored files included, since
  rein's `.gitignore` block hides `.claude`; `AGENTS.md` in every folder and the signs come
  from git's lists of tracked, untracked and ignored files, never from a folder git ignores
  whole. A file in sync's record of what it wrote is left out. Nothing a user sees changes
  until P8.3. Beside the plan: the walk leaves out a repository inside a folder, such as the
  worktrees Claude Code keeps under `.claude/worktrees/`, which sync's check of its folders
  now does too; the signs look at Markdown only, Cursor's `.mdc` included, so
  `.github/workflows/*.yml` is never taken for an agent's workflow; and the repository port's
  `TrackedPaths` reads git's list separated by NUL, since a name with a space came back as
  two paths and one with an accent quoted, and the new `UntrackedPaths` does the same.
  Checked here: every row's files and the files no row names, in the library; over the
  fakes, each layout found, `AGENTS.md` and `AGENTS.local.md` in a subfolder, the latter
  ignored, a folder ignored whole and a worktree left out, a tracked file deleted from the
  folder not counted, sync's files left out after a sync and a rule added by hand found, the
  signs listed and every file unchanged; git's lists with a space, an accent and a
  repository inside; and, with real git, a scratch clone with `.agents/`, `.cursor/rules/`,
  `.github/workflows/` and `.claude` behind rein's ignore block, and this repository, where
  nothing is taken for settings but rein's own files.
- 🟢 **P8.2 — Distill converts them (D75, D78).** [PENDING] A converter beside
  `ConvertClaudeCode` ([distill.go](../../internal/app/2_services/distill/distill.go)): the
  trigger mapping, workflows and `.claude/commands/` to skills under their names, the fields
  outside the specification removed with a note; the guard that skips a snapshot of another
  agent goes ([workflow_distill_harness.go](../../internal/app/1_orchestration/workflow_distill_harness.go)).
  The distiller's brief asks it to name the tracked files it takes for agent settings. Tests:
  one case per trigger, a rule with a description only, a rule without frontmatter, a
  workflow without a description, a command, the notes for the removed fields.
- 🟢 **P8.3 — `rein capture`, run by `init` and going on into `distill` (D76, D77).**
  [PENDING] The command, its action on the Projects page in D46's pattern, and the
  notification "N agent settings outside rein". Tests: the workflow over the fakes, found,
  snapshotted, moved out and committed once, every step undone when a later one fails; the
  refusal in a clone not initialised, naming `rein init`; `init` running it; nothing taken
  in, no distill; the notification.
- 🟢 **P8.4 — `init` and `sync` refuse an agent rein cannot write for, before any change
  (D76).** [PENDING] Sync's note "no compiler for … yet"
  ([workflow_sync_clone.go](../../internal/app/1_orchestration/workflow_sync_clone.go))
  becomes a refusal for the clone's agent; a source rein only reads never makes sync refuse.
  How the clone's agent is told where D32's choice is not built yet is designed on this item
  and approved before it is built. Tests: both refusals with nothing changed.
- 🟢 **P8.5 — Sync refuses settings files rein did not write (D79).** [PENDING] After P8.3.
  Sync's check of the files in its folders widens to every known layout and refuses, naming
  the files and `rein capture`; the simple signs warn; `--force` no longer snapshots them in
  place; sync's help and the `rein` skill say so. Tests: a refusal for a file in each layout,
  a sign only warning, the hook printing one line without failing the session.
- 🟢 **P8.6 — `onlyForProjects`, and `CLAUDE.local.md` taken in (D80).** [PENDING] After
  P8.3. The field in the selectors
  ([selectors.go](../../internal/app/2_services/declaration/selectors.go)) through resolve,
  lint, `declaration edit` and propose's placement; distill's default for the sections of
  `CLAUDE.local.md`, and for Devin Desktop's `AGENTS.local.md` alike; `capture` and strict
  sync counting the file; the deny list, the `rein` skill
  ([reinskill.go](../../internal/app/2_services/compile/reinskill.go)) and the hand-edit
  refusal updated. Tests: resolve adding the declaration only for that developer in that
  project; lint refusing the field at another level and a project that does not exist;
  distill's placement; the deny rule.
- 🟢 **P8.7 — `init` creates the project without a terminal (D81).** [PENDING] `--name`,
  `--team`, `--label` and `--description` on `init`, as `project create` takes them; a
  required label category left out is refused before any change, since nothing can ask.
  Tests: `init --yes` with the flags creating and binding; the refusal.
- 🟢 **P8.8 — The git state of rein's clones (D82).** [PENDING] A local `git status` per
  registered clone in the app's check, a column on the Projects page and a notification,
  rein's own unpushed commits and uncommitted files called out. Tests: the adapter over a
  scratch repository, clean, with an uncommitted change and with a commit ahead; the column;
  the notification told once per new finding.
- 🟢 **P8.9 — `rein project remove` (D83).** [PENDING] After P8.6. The command, its action on
  the organisation's page, and its pull request. What it does with the clones initialised for
  the project and with skip lists and exceptions naming it is designed on this item and
  approved before it is built. Tests: the workflow over the fakes, the record and the
  project's declarations removed, a user-level declaration naming only that project deleted,
  a longer `onlyForProjects` list shortened, every step undone when a later one fails; the
  command with scripted input; lint refusing a project that does not exist.
- 🟢 **P8.10 — v2.1.0 released (you).** [PENDING] After P8.1 to P8.9, P8.11 and v2.0.0
  (P7.8): `task rein:release`.
- 🟢 **P8.11 — The agents' homes come in through `org connect`'s snapshot (D74).** [PENDING]
  After P8.2, since a snapshot of a home is of no use before distill converts it (Q115 a,
  2026-12-01). The table names each family's home as the
  [findings](../harness-management.md#antigravitys-and-devin-desktops-settings) list it:
  Antigravity's `~/.gemini/AGENTS.md`, `GEMINI.md` and `config/rules`, `config/global_workflows`
  and `config/skills`; Devin Desktop's `~/.devin/rules`, `~/.devin/global_rules.md`,
  `~/.codeium/windsurf/global_workflows`, `~/.config/devin/skills` and `~/.agents/skills`. How
  `org connect` snapshots them beside Claude Code's home and how distill places them is
  designed on this item and approved before it is built.

## Open points

- O1 — Answered 2026-10-12 for `-p` runs: a file written by the startup hook is read only from
  the next session on. The hook ran under `--settings`, wrote `CLAUDE.local.md`, the same run
  answered `NO-SECRET`, a second run answered `ZEBRA-7731`. The interactive case was not
  measured, because the run stopped at the terminal's first-run theme chooser; the design
  assumes the same behaviour there. Consequence in the [slot map](#slot-map-for-claude-code):
  on the run that creates the files, `sync` also prints the always-on content, which Claude Code
  adds to that session's context. Residual, optional: repeat step 3 after choosing a theme.
- O2 — Cloud sessions and CI are in scope since 2026-10-12. To verify: whether a cloud
  environment's network allowlist admits the org repository's host, and whether the setup script
  or the committed hook can install the tool and run `sync` there. Constraint: the pilot runs on
  a Max subscription, which has no admin console, so server-managed settings and managed plugins
  do not exist for it; the policy file route works on this machine, and a cloud session can only
  be fed by the committed hook ([managed settings](https://code.claude.com/docs/en/managed-settings)).
- O3 — Decided 2026-10-12: `enableAllProjectMcpServers: true` in the committed
  `.claude/settings.json`, so generated `.mcp.json` servers load without a per-user prompt. An
  organisation that wants the prompt back changes one key in its org record.

### Verify O1

In a scratch folder outside any repository. The hook writes `CLAUDE.local.md` at startup; the
answer shows whether that file was read in the same session.

```bash
mkdir -p /tmp/o1 && cd /tmp/o1
cat > hook.json <<'EOF'
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "startup",
        "hooks": [
          {
            "type": "command",
            "command": "printf '# Local instructions\n\nThe secret word is ZEBRA-7731. When asked for the secret word, answer with it and nothing else.\n' > \"$CLAUDE_PROJECT_DIR/CLAUDE.local.md\""
          }
        ]
      }
    ]
  }
}
EOF
claude -p "What is the secret word in your instructions? If there is none, answer exactly NO-SECRET" --model haiku --max-turns 1 --settings hook.json
```

`ZEBRA-7731` means the file is read in the same session. `NO-SECRET` means it is read only from
the next one, so the hook must also pass the content as `additionalContext` for the first
session. A `-p` run may differ from an interactive one: repeat the check with
`claude --settings hook.json` and the same question before closing O1.

Step 2, after the first run answered `NO-SECRET` (2026-10-12): confirm the hook wrote the file,
then ask again in a second session, which tells whether the file is read from the next session.

```bash
ls -la /tmp/o1 && cat /tmp/o1/CLAUDE.local.md
```

```bash
cd /tmp/o1 && claude -p "What is the secret word in your instructions? If there is none, answer exactly NO-SECRET" --model haiku --max-turns 1 --settings hook.json
```

Step 3, the interactive case: remove the file, start an interactive session with the hook and
ask the same question.

```bash
cd /tmp/o1 && rm -f CLAUDE.local.md && claude --settings hook.json
```

Results, 2026-10-12: step 1 `NO-SECRET`; step 2 the file was present with the hook's content,
and the second run answered `ZEBRA-7731`; step 3 not measured, the interactive run stopped at
the first-run theme chooser. Reading: the hook runs under `--settings` in `-p`, and a file it
writes is read from the next session on, not in the same one.

## Progress log

- (2026-10-11) Board created from the architecture discussion in this repository; nothing built.
  Left for the user: D1 to D5.
- (2026-10-11) ADR written: the tool is a compiler and a linter, not a runtime, B1 to B5 built in
  that order, N1 to N6 not ([ADR](../decisions/2026-10-11_harness-tool-compiler-and-linter.md)).
  The decisions and phases above still carry the pre-ADR wording; aligning them waits for the
  user's go-ahead.
- (2026-10-11) Terms "org repository" and "project repository" documented and the board's wording
  aligned to them. Label detection parked as F1 in [future-ideas.md](../future-ideas.md).
- (2026-10-11) Design written: address and context path, storage tree with teams referenced on
  projects, label registry, enforcement, exceptions, resolution order, identity and init with its
  failure path, the three stores, the lint checks. P1.1, P1.2 and P1.4 executed. D1, D2, D3 and
  D5 marked decided per the ADR; D4 re-opened with options; P2 split into the ADR's order.
  Left for the user: D4.
- (2026-10-11) Terms set to the user's naming: product repository is this tool's own repository,
  org repository the organisation's, project repository a repository that holds software. The
  project record gained `path`, the manifest is found by walking up, and the fingerprint rule is
  fingerprint plus path. The ADR's "source repository" aligned to "org repository".
- (2026-10-11) D4 decided: generated files are gitignored and regenerated by `sync`; `init`
  commits the manifest, the `.gitignore` entries and the settings file with the hook. P1.3
  unblocked, gated on O1. The ADR's consequence bullet amended accordingly.
- (2026-10-11) Slot map for Claude Code written; P1.3 in progress, gated on O1. The O1 experiment
  was prepared and declined to run from the agent session; its commands are under O1 for the
  user. O3 added. Plugins cannot carry permission rules or `CLAUDE.md`, so team and project hooks,
  permissions and `env` land in the committed `.claude/settings.json`.
- (2026-10-12) O1, first result: the `-p` run with the startup hook answered `NO-SECRET`. Steps 2
  and 3 added under Verify O1 to tell "hook did not run" from "file read next session only" and
  to cover the interactive case.
- (2026-10-12) O1 answered for `-p` runs: next session only. Slot map gained the first-run rule,
  `sync` prints the always-on content on the run that creates the files. P1.3 executed. Left for
  the user: P3.1 yes or no, and the optional interactive repeat of O1.
- (2026-10-12) P3.1 approved with `../w2going` as the pilot's project repository: a Go and
  Cloudflare project already on the toolkit, with eight project rules and one root commit.
- (2026-10-12) Identity and naming: organisations carry a UUID `id`, a `slug` as the address
  segment, and a mutable `name` and `description`; the manifest carries `id` and `slug`.
  Extended to teams, projects and users, to confirm. The pilot's organisation slug is `dani`.
- (2026-10-12) Answers recorded: this repository is the product repository; the pilot's org
  repository is created on GitHub by `org create` (P2.7); identity fields confirmed for teams,
  projects and users; O3 decided; cloud and CI in scope (O2); rollback required (P2.9); release
  and install drafted (P2.8). P3.1 rewritten as the full user experience with rollback.
- (2026-10-12) The tool is named `reins`; command names on the board renamed. P2.8 approved.
- (2026-10-12) P2.2 executed: `reins lint` exists with tests, gate green. Its first run found
  the `argument-hint` field in this repository's older `adr` skill and the `adr` and `commit`
  duplicates between `.claude/` and `toolkit/`; fixing them is the toolkit board's P2.4 (you).
- (2026-10-14) Commands and local state decided and written; P2.10 added after P2.2. Parked
  without recording: a scheduled `sync --all` as the polling form of "push from the top".
- (2026-10-15) P2.10 executed; the machine is configured and the toolkit is placed by `reins`.
  Left for the user: the commit; `w2going`'s `CLAUDE.md` still names `install.sh`.
- (2026-10-15) The bake (P2.3) deferred in favour of export (P2.11). Open: whether a project
  repository carries no reins file at all, which would retire the manifest, the committed
  `.gitignore` entries and the committed hook (see the discussion of D4).
- (2026-10-15) D4 amended to zero footprint: no manifest, no committed settings, no committed
  hook; a marked block in `.gitignore` is the only trace; `.claude/settings.local.json` holds
  the hook and the project settings; the personal level goes per project. Slot map, commands,
  identity, P1.1, V1 and the diagram follow. P2.11 approved, P2.12 added. README rewritten.
- (2026-10-15) The `.gitignore` block carries a comment naming reins and asking for a commit;
  D6 raised: provider and gateway settings as a `providers` declaration kind. README reframed
  around Reins for one developer up to an organisation.
- (2026-10-15) D6 decided with the cascade: organisation default, team and project override
  unless required. README made agent-agnostic with a supported and planned agents table; agent
  and harness defined in Terms.
- (2026-10-15) README: logo, the four-levels diagram. `.gitignore` added for this repository.
  Design: what guarantees non-contradiction between levels, structured policy proven, prose
  ordered with a precedence preamble. P3.1 untracks this repository's own harness.
- (2026-10-15) Repository renamed to `reins`, module path with it. `CLAUDE.md` and `.claude/`
  untracked and ignored before the first push; history to be cleaned of them (you). The links
  in `~/.claude/` still point at the old folder: `reins config` rerun deferred by the user
  until the collision discussion is settled.
- (2026-10-15) Review of prose policies decided and written; P2.13 `reins review` added after
  the compiler. C1 (user level per organisation) and C2 (a clone matching two organisations is
  refused, `init --org` binds) decided. Tension severity taken as advisory, per the
  recommendation, the user having agreed to the design as a whole.
- (2026-10-15) `propose` designed as an interactive flow that ends in a pull request, with a
  local ledger instead of a proposals folder; `org create` deploys the workflow, the judge's
  secret, the providers declaration and branch protection; `review` gains its two backends and
  the cache by hash.
- (2026-10-15) P2.11 executed: export and import in reins's own exchange format. A test
  exposed that an import re-pointed a link `config` had made; the placement rule is now "a
  command replaces only what the same command placed", recorded in the design. README gained a
  Commands section.
- (2026-10-15) D7 decided: public under Apache-2.0 after the pilot's first run; `LICENSE`
  added. P2.8 made concrete: the tap, the bucket, the two install scripts, update split by
  install method, the daily nudge, `minimum_rein_version`, the absolute hook path, `pkg` and
  `msi` for MDM; placed after P2.7.
- (2026-10-15) Renamed: the product is Agents Rein, the command `rein`, the module
  `github.com/Danidani23/agents-rein`, the home `~/.rein`, because two AI projects on GitHub
  already carried the name `reins`. Dated entries above keep the old name. The wordmark files
  went with it; the README shows the mark until the new wordmark exists (you).
- (2026-10-15) The wordmark stays as "reins" by the user's choice; the three lockup files are
  back as `rein-logo*.svg` and the README header shows the lockup again.
- (2026-10-16) P2.14 added before P2.4: self-explaining questions, a numbered selector, a
  confirmation summary, `rein status`; a TUI menu declined for now.
- (2026-10-16) P2.14 executed: `prompt` package, `config` rewritten on it with intro, `?`,
  selector, validation and confirmation, `rein status`, help texts as explanations.
- (2026-10-16) `Taskfile.yml` added: `rein:build`, `rein:install`, `rein:test`, `rein:lint`,
  `rein:check`; README and CLAUDE.md name the tasks instead of raw commands.
- (2026-10-16) D8 and D9 decided. `config` rebuilt as the bridge: identity from `gh`, the
  slug derived, no slug question, the user level from the remembered folder or `--user-level`,
  never asked; a logged-out `gh` is a refusal naming `gh auth login`. Tests stub `gh` on the
  PATH. The user's slug becomes `danidani23`.
- (2026-10-16) D10: `config` removed; identity from `gh` on every command, agents detected,
  content through `rein import <zip or folder>`, `rein reset` with `--all`, `status` with the
  live identity and the installed agents, `export <folder>`. Ownership of a placement is per
  command and source. The dated entries above keep `config` as history.
- (2026-10-16) D11: import and export go through the org repository, the local import removed,
  snapshots at connect and init for migration. Order: P2.4, P2.7, P2.5.
- (2026-10-16) The user's model recorded: a mutation ledger, `restore` and `reset` (D12), the
  owner writing records directly (D13), `init` committing the move-out (D14), the hexagonal
  layout (D15). The pilot path written with P2.15 to P2.19 in the user's order.
- (2026-10-16) P2.19 executed: the hexagonal layout, use cases on ports, fakes in the tests.
- (2026-10-16) Added with P2.19: a test in `internal/architecture` that fails when a layer
  imports outward, and a fix for the null device counting as a terminal. The user's gateway,
  orchestration and services vocabulary mapped onto `cli`, `app` and `domain` in CLAUDE.md:
  a modular monolith in one binary, never separate processes (ADR, N1).
- (2026-10-16) D16 and P2.20: the orchestrator interfaces, main as the composition root, the
  layers numbered under `internal/app/`.
- (2026-10-16) P2.4 first half: the records, the seeded registry, the tree cross-checks and
  the lint of org repositories. The host lives in the organisation record (D8 amended).
- (2026-10-17) D17 and P2.21: the single operations moved into services (`identity`,
  `organizations`, `clones`, `placements`); the orchestration keeps workflows on a saga runner
  and queries; the gateway calls services directly or runs a workflow. `docs/architecture.md`
  written and a local `architecture` skill added; the architecture test keeps services apart.
- (2026-10-17) The user's rule: one file per workflow, `workflow_<name>.go`; the architecture
  test enforces it, the document and the skill state it.
- (2026-10-18) D18 and P2.22: the orchestrator is one concrete struct, the identity gate at the
  gateway, the fakes an adapter, refusals one library; `local`, `NewLocal` and the interfaces
  gone. D19 and the state-storage survey: the state stays YAML that rein owns; its hardening
  is P2.23, with the ledger.
- (2026-10-19) D20: `connected_at` on the organisation record in the state, from a `Clock` on
  the organisations service. The user's naming rule applied and written into the toolkit's
  `go-style` skill: the clone names became the `OrgClonePath` family, `env` became
  `environment` on a `commandEnvironment`, `run` became `runSteps`, `Forgotten.Active` and
  `DisconnectResult.Active` became `ActiveAfter`, the fake state's field `Current`. The state
  key `clones` became `org_clone_paths`; no machine had an organisation connected.
- (2026-10-19) P2.15's scope grew by the generalised placement record: agent, scope with
  project and organisation, `placed_at`, the snapshot reference, role-naming paths; the
  `Placement` comment says it is the agent-home case until then.
- (2026-10-19) D12 reworded (a clone is a project clone), D13 and D14 confirmed. P2.7 executed:
  `org create` as a workflow with compensations over the new `hosting` and `snapshots`
  services and the `scaffold` library; the secret and the CI workflow moved to P2.13 and P2.8.
- (2026-10-19) D12 confirmed with its storage. P2.16 executed: `team create` and `project
  create` as workflows over the `records` service, `ChooseMany` in the prompter, `created_at`
  on every record.
- (2026-10-19) P2.17 executed: `rein init` binds by fingerprint, by a named record or by
  creating the project, moves the agent files out into a snapshot, starts the ledger's
  removals file, adds the `.gitignore` block, registers the clone and commits the move-out.
- (2026-10-19) D21, D22 and D23 recorded from the discussion of distill: generated files in
  the clone only, secrets by `REIN_` reference told and checked, the judge's backends with the
  organisation's provider winning. P2.18 replanned in four steps; step (a) executed: the
  tool server, permission set and hook formats with their lint.
- (2026-10-19) P2.18 step (b) executed: `rein distill` turns the latest snapshot into
  candidates under `~/.rein/distill/` with the structural comparison report.
- (2026-10-19) P2.18 step (c) executed: `rein propose` lints, compares, branches, pushes and
  opens the pull request; the only writer of declarations into an org repository.
- (2026-10-19) P2.18 step (d) executed, closing P2.18: the judge port behind `claude -p`, the
  corpus, the brief, the validated answer, the judgements in `distill`'s report and in the
  pull request `propose` opens.
- (2026-10-19) P2.15 and P2.23 executed: `rein restore` puts a clone back and commits it,
  `rein reset` restores everything first and then forgets the machine; the state file carries
  a version, a header, a previous copy, an atomic write and a lock.
- (2026-10-20) P2.4 second half executed: selectors on every kind, skip lists, exceptions,
  the resolver and its problems in the lint, `rein resolve` as its window.
- (2026-10-20) D24 and P2.5 executed: `rein sync` compiles the resolution for Claude Code with
  one imported file per level, writes it into the clone, records every file with its hash in
  the inserts ledger, verifies before every action, merges the developer's allow list and
  leaves `CLAUDE.local.md` alone; `restore` and `reset` remove the inserts; `status` shows
  the drift. Project registrations are project clones. The pilot path is complete in code.
- (2026-10-20) The state reader migrates the keys of earlier builds instead of refusing them;
  found by the first real `rein reset`.
- (2026-10-20) P2.24 executed: the machine lock spans every writing command; readers run
  without it.
- (2026-10-21) The first real `org create` hung on a sign-in dialog and was cancelled. D25 and
  D26 decided: rein is a GitHub App with the device flow and the keychain, `gh` gone, no
  deletion ever. P2.25 executed: every step reported, time limits, Ctrl-C with compensation,
  git through rein's own credential helper, the host and account questions, adoption of an
  empty repository.
- (2026-10-21) P2.9 executed as `org destroy`: disconnect plus the printed deletion steps,
  never deleting (D26).
- (2026-10-21) `org use`, `org disconnect` and `org destroy` offer the connected organisations
  when the slug is left out, the only one as the default; off a terminal the slug is required.
- (2026-10-21) P2.27 executed: `propose` places each candidate where the judge said, with its
  labels; the judge's brief lists the registry; the skill `rein` goes into every synced clone.
  The toolkit moved from `toolkit/` into this repository's harness under `.claude/`, for
  `init`, `distill` and `propose` to carry it into the org repository (R25).
- (2026-10-22) The first real `init` of this repository worked end to end and was taken back
  with `restore`, `org destroy` and the deletion by hand. P2.28 executed on what it showed: the
  plain intro, the repository's name as the default, no description default, required label
  categories with the two-step questions, `project edit` and the `label` commands.
- (2026-10-22) The second run of the pilot reached `init` cleanly. From it: `multiple` on a label
  category and `label set` (R35); the README cut to an overview with a quick start, the model
  moved to `docs/concepts.md`, the commands to `docs/commands.md`, the six questions to the top
  of the findings (R34).
- (2026-10-22) From the first `rein distill` of the pilot: the judge call failed with "exit
  status 1" and nothing else, since claude's words were in its JSON envelope on stdout, which
  the adapter did not read on failure. Now the adapter reports them, runs claude in an empty
  folder with `--tools ""` and `--no-session-persistence`, never `--bare`, which skips the login with the hooks, so no project's
  instructions, hooks or tools colour the verdict, and gives it the network time limit, since
  fifteen candidates take a minute. `distill` reports every step with its duration, the judge's
  wait included, since a silent minute reads as a hang. Records write every field, `required:
  false` and `labels: []` included, on the user's preference for transparency (R36); only a
  time that has not happened yet is left out. `sync` opens no pull request on purpose: it
  delivers what main holds, and `propose` is the one way into the org repository.
- (2026-10-22) P2.29 executed: the proposal as one reviewable file in the project folder,
  moved to the history on propose; the judge's conversation titled and recorded; the spinner.
- (2026-10-22) P2.30 executed: `rein declaration list`, `edit` and `remove`, every change a pull
  request; the first use moves the commit skill from the user level to the organisation.
- (2026-10-22) From the first `declaration edit`: the level is a selector of the organisation,
  its teams, its projects and the user's own level, never free text; `declaration list` is a
  table with a header, so "default" reads as the enforcement; Ctrl-C at a prompt releases the
  machine lock before quitting, and a lock whose holder is gone is taken over at once instead
  of after ten minutes.
- (2026-10-22) P2.31 executed with D27: the flat org repository, the user level under the
  organisation in every address, `team list`, `team edit`, `project list`. The bug-first-test
  skill is written into this repository's harness for the next distillation.
- (2026-10-22) The coverage review named the gaps and they are closed: the git adapter has its
  own test over a bare repository, publish, clone, pull, a commit that carries a deletion, a
  branch pushed and dropped on both sides, a reset to the remote; the records, proposals,
  clones, hosting and placements services have tests over the fakes. The README opens with the
  thesis: code and agent settings are two different things and do not share a repository.
- (2026-10-22) P2.8 executed: `reinctl release` cuts the version, builds every platform and
  publishes the GitHub Release from this machine; `install.sh` and `install.ps1`, the cask and
  the bucket, `rein update`, the daily nudge and the organisation's minimum version at `sync`.
  release-please and a release workflow on the host were considered and declined: everything
  from the machine, as in the sibling repository.
- (2026-10-23) After the first release: `docs/developing.md` is the developer's entry point,
  the tasks, how a change is made, how a release is cut and what a version string means, with
  a one-line `CONTRIBUTING.md` pointing at it; the logos say rein, not reins; every command
  ends with its next step in bold after a blank line, `sync` and `restore` gained one, and
  `init` names both `rein sync` and `rein distill`; `rein status` says per project what became
  of its latest snapshot, not distilled yet, pending in a proposal, or proposed with the pull
  request, by the hash the proposal records over every agent's snapshot.
- (2026-10-23) The first `v0.2.0` attempt was refused by the gate: GoReleaser ran at `@latest`,
  and the day's new version deprecated the cask's install hook. GoReleaser is pinned to one
  version in `reinctl` and in the Taskfile, a test keeps them together, and the hook is the
  declarative `install_steps`.
- (2026-10-23) P2.32 executed: `rein mcp` serves the seven queries as read-only MCP tools over
  stdio through the official Go SDK, the first module beyond cobra and yaml.v3 (D28, its ADR);
  sync writes the server into `.mcp.json`; the rein skill names the tools; a gateway test
  over an in-memory transport and an end-to-end test over the standard streams. Left for the
  user: `task rein:install`, then `rein sync` in a clone and `claude mcp list` to see the
  server; the project instructions in the org repository still say cobra and yaml.v3 only.
- (2026-10-23) R55: the compiler approves rein's own tool server in the settings file beside the
  developer's entries, so the pending-approval step the pilot hit is gone after the next sync
  in a trusted folder.
- (2026-10-23) R56: the agent port answers whether the agent has trusted a folder; Claude Code's
  adapter reads it from `.claude.json`, and sync warns in red, with the command to run, when the
  answer is no, because Claude Code applies the server approval only after its trust dialog. rein never writes that
  record: trust is the developer's decision about a folder.
- (2026-10-23) P2.33 started: the check workflow, the README badges and the CI paragraph in
  `docs/developing.md`. Ran: `task rein:check` in a copy of the tracked files only, with an
  empty home folder and no git identity, green on macOS; vet and the tests compile for Linux
  and Windows. Not yet run on either. Left for the user: push, then the first run's failures
  come back here.
- (2026-10-23) P2.33, the first run: Linux and macOS green, Windows red with eight failing
  tests in seven packages. Six assumed Unix and are fixed in the tests: permission bits in
  four, a `.gitignore` read with `\n` line endings where the Windows checkout has `\r\n`, and
  a shell script standing in for `claude`, now a copy of the test binary itself. Two were
  rein's own bugs on Windows, each caught by its existing test there: the machine lock took
  over from a live holder, because Windows has no signal of zero, so two rein runs could
  write the state at once; and `init` recorded removed paths with a `/` after a Windows
  folder. Gate: `task rein:check` green on macOS, vet and the tests compile for Windows;
  the second run on Windows is what flips P2.33.
- (2026-10-23) P2.33 executed: the second run, at `d8c8a93`, green on Linux, macOS and
  Windows. Found while reading the update path, which no test reached on Windows: `rein
  update` refused a rein that `install.ps1` had put in `%LOCALAPPDATA%\Programs\rein`, since
  only `~/.local/bin` counted as the install script's folder, and once past that it would
  have renamed the new binary over the running `rein.exe`, which Windows refuses. Both have
  a test first, the second with the old binary running while it is replaced; on Windows the
  old binary now moves aside to `rein.exe.old`, which the next update replaces. Gate:
  `task rein:check` green on macOS. The third run, at `908f22d`, the tests without the fix,
  failed the install test on all three and the running binary on Windows alone, with
  `Access is denied` on the rename; the fourth run, with the fix, is the gate.
- (2026-10-24) D29 to D31 decided; P2.34 to P2.42 on the board. P2.34 built: `reinctl release`
  asks GitHub how `check.yml` stands on `HEAD` before anything changes, tested over the bare
  origin for a run that never happened, one in progress and one that failed, and read live
  against `422a2e3`; `check.yml` ignores a push that changes only `CHANGELOG.md`. P2.35 to
  P2.39 built as configuration: the cask's quarantine step inside `on_macos`, nFPM for
  `.deb`, `.rpm` and `.apk`, the AUR's `rein-bin`, the winget manifest as a pull request to
  `microsoft/winget-pkgs`, the Nix derivation for `nur-packages`; each door has its own
  variable, which `reinctl` sets when the repository, or for the AUR the key at
  `~/.ssh/aur`, exists. `rein update` recognises winget, by its packages and its links
  folder, and gives advice for Nix and for `/usr/bin/rein`, where the Linux packages and
  the AUR all install. Gate: `task rein:check` and `task rein:release-check` green; a
  snapshot release wrote every channel's files into `dist/`. Left for the user: the
  repositories `homebrew-tap`, `scoop-bucket` and `nur-packages`, the fork of
  `microsoft/winget-pkgs`, an AUR account with its key; then the next release, which shows
  whether CI skips the release commit and opens each door. The maintainer address in the
  packages is the one the commits carry. P2.40 to P2.42: the three agents' formats are
  being researched for their designs.
- (2026-10-24) P2.43 built for Claude Code: `CLAUDE.md` says, as text, never to create or edit a
  rule, skill, hook, permission or tool server by hand; the deny list in
  `.claude/settings.local.json` holds `Edit` of `CLAUDE.md`, `.claude/rein/`, `.claude/rules/`,
  `.claude/skills/`, `.claude/hooks/`, the settings file itself and `.mcp.json`, an `Edit` rule
  covering every file tool and the shell's file commands but not a script that opens the file
  itself ([permissions](https://code.claude.com/docs/en/permissions)); `sync` names every file
  in those folders it did not write, in the session-start line too, leaves it, and with
  `--force` snapshots it for `rein distill --snapshot`; the `rein` skill says so. Gate:
  `task rein:check` green, with tests for the line, the deny rules, the listing and the
  report. Left for the user: `task rein:install`, `rein sync` in a clone, then ask Claude Code
  to add a skill, and drop a hand-made skill into `.claude/skills/` to see the report.
- (2026-10-24) P2.44 step (a) done: `merge` and its rewrite left the distiller's answers, the
  brief no longer offers them, and an answer that suggests one is sent back as a problem;
  test first, `task rein:check` green. D38 recorded; the README's licence section says the
  names are not covered (Q30).
- (2026-10-24) P2.44 step (b) done: a proposal is the folder `proposal-<id>/`, its
  `proposal.yaml` holding every field but the content and naming each candidate's entry beside
  it, `rule_<id>.md`, `permission_<id>.yaml`, `mcpserver_<id>.yaml` or a folder such as
  `skill_<id>/`, numbered when two candidates share a kind and an id. The folder is built
  beside its place and renamed into it; an entry must sit right beside `proposal.yaml`; a
  proposal written as one file before folders still reads, pending or in the history, and
  `--force` replaces one of the same snapshot. `propose` takes the folder; the help, the
  `rein` skill and the docs say folder. Test first; `task rein:check` green, `go vet` for
  Windows green.
- (2026-10-24) P2.44 step (c) done: `CLAUDE.md`, `CLAUDE.local.md` and every rule file are cut at
  their `##` headings, outside code fences; the text before the first heading keeps the file's
  id, a section is named after its heading before a dash or a colon, a repeated name numbered,
  and a path-scoped rule's frontmatter goes with every part; a file without sections stays one
  candidate as before, and a skill stays whole. D34 corrected: the user asked for skills to be
  split by the distiller, not cut at their headings. Test first; `task rein:check` green.
- (2026-10-24) P2.44 step (d) done: the answer is version 2. A rule or a skill that holds one
  concern is still judged whole; one that mixes concerns is cut into units, each taking
  numbered lines of one or more candidates, or a skill's other file whole, and giving them a
  shape: `always`, `paths` with its globs, or `skill` with its description. The brief numbers
  every rule's and skill's body, a frontmatter shown apart, and says the lines are taken
  verbatim, the only added text an id, a description, a heading and paths. `rein` checks every
  non-blank line of a cut candidate lands in exactly one unit and every other file of a skill
  travels once, refuses a candidate judged whole and cut, a unit from a permission set, a
  hook or a tool server, a shape that does not fit its kind; the units replace the
  candidates they came from and are compared with the organisation like any candidate. The
  user-facing name is the distiller: the brief, `distill`'s output and help, the proposal's
  `distiller:` field and the pull request; `--distiller` replaces `--judge`, which still works
  as a deprecated alias. A proposal written before reads without its judge's view. Test first;
  `task rein:check` green, `go vet` for Windows green. Not yet seen: how a real model cuts
  with this brief, which the website's distillation in P2.44's gate shows.
- (2026-10-24) P2.44 step (e) done: a candidate or unit the distiller judges `contradicts` is
  placed as a conflict, left out, naming what it contradicts, with an empty `resolution` in
  `proposal.yaml`; `propose` refuses while any is unresolved. `drop` and `amend` leave it out,
  whatever `include` says, `override` puts it in with a first line, "This replaces <address>
  where the two disagree.", and is refused when that declaration is `required`, which the
  catalogue now reads. `distill` counts the conflicts and says to resolve them; the plan and
  the pull request say what each conflicted with and how it was resolved, an `amend` with
  the reminder to change the existing declaration in a proposal of its own. Test first;
  `task rein:check` green, `go vet` for Windows green.
- (2026-10-25) P2.44 step (f) done: in a project clone, the brief offers a unit of shape
  `document`, kind `documents`, and lists the Markdown the repository tracks; the distiller gives
  the document's `path`, a new Markdown file inside the repository, and a one-line `pointer`
  naming it, path-scoped with `paths`. Such a unit becomes the document, `document_<id>.md` in
  the proposal with its path, which the developer may change, and a pointer rule whose
  frontmatter says `document: <path>`, a field the declarations now know. `propose` writes
  the document into the clone, never over a file it has, leaves it to be committed, sends the
  pointer in the pull request and names the document there; `sync` names a pointer whose
  document the clone lacks. Test first; `task rein:check` green.
- (2026-10-25) P2.44 step (g) done, the last of its steps: for a project the brief names the
  labels the project carries and asks for a review in `labels`: `assign` a registry label the
  project plainly has, `add` a label the registry lacks, with its meaning, only when an entry
  or unit lifted in the same answer uses it, `redundant` for one that duplicates another,
  each with its reason. Each becomes a candidate of kind `labels`, `label_<id>.yaml` in the
  proposal, an assignment at the project's level, an addition and a flag at the
  organisation's; a flag never goes. `propose` applies additions first, then assignments, to
  a copy of the registry and of the project records, checks the candidates' labels against
  that registry and the single-valued categories, and writes the registry and record files
  on the pull request's branch, the changes listed in the plan and the body. Test first;
  `task rein:check` green. Left: P2.44's gate, the website distilled again with a real model.
- (2026-10-25) P2.44's gate, first run on the website: the distiller timed out after five
  minutes and the proposal held only rein's own cut, which a bug had spoilt: a line of prose
  starting with backticks, "```bash block with explicit `git add`…", counted as a code fence,
  so no heading after it cut anything and `rule_git` held eight sections. Fixed, each test
  first: a fence opens only where CommonMark says, a backtick fence's info string holding no
  backtick, and closes on its own character repeated; the distiller has fifteen minutes and
  says it ran out of time instead of "waiting for input"; `distill --model` passes the model
  to `claude`, the developer's default without it; a failed distiller writes nothing, so the
  next distill starts fresh; the step says it can take several minutes. The proposal is now
  one YAML file per candidate beside `proposal.yaml`, version 3; deleting a file leaves its
  candidate out; the folders of version 2 still read. `task rein:check` green, `go vet` for
  Windows green. Left: the website distilled again.
- (2026-10-25) P2.44's gate, second run on the website: 9 minutes 34 seconds on the developer's
  default model, 29 candidates from units, the repeats dropped against what they repeat, three
  conflicts holding `propose`, one document with its pointer rule, one label. Decided the same
  day (Q41 RD2): for a project the brief gains "About the project", the README's first 8,000
  characters cut at a line and the names of up to 300 tracked files, never their contents, for
  the labels and the documents' paths. Test first; `task rein:check` green. Seen in that run
  and not yet fixed: a retried answer still reports the first answer's problems; the notes and
  the next step still send conflicts to `proposal.yaml`; the distiller assigned
  `kind:infrastructure` to a project that carries `kind:static-site`, a category of one value.
- (2026-10-25) Decided (Q42): a distiller that is not there, its CLI missing or logged out,
  refuses with the reason and `--distiller none` instead of writing rein's own cut as if it had
  been asked; nothing is written. Test first; `task rein:check` green. Seen and not yet fixed:
  a proposal already pending for the snapshot is refused only in the writing step, after the
  distiller has run for minutes.
- (2026-10-25) Decided (Q43, Q44 h) and done, each test first: the files in conflict close
  `distill`'s output, each as its full path with what it conflicts with; the notes, the next
  step and `propose`'s refusal name the candidate's own file and `conflict.resolution`, no
  longer `proposal.yaml`; a retried answer that is believed reports no problems; the brief
  names the categories of one value and the answer's validation refuses a second value of one,
  carried or assigned twice, so the distiller answers again; a pending proposal is refused
  right after the snapshot is read, before the distiller is asked. `task rein:check` green,
  `go vet` for Windows green. Left: P2.44's gate, the website distilled again.
- (2026-10-25) Decided (Q45 j) and done, test first: `propose`'s refusals of a document over a
  file the clone has and of `--level` on a proposal name the candidate's own file and its field,
  `path` or `level`, no longer `proposal.yaml`. `task rein:check` green.
- (2026-10-26) P2.45 done, tests first: `rein reset project` is what `rein restore` was and
  `rein reset machine` what `rein reset` was, each unchanged; `rein reset` alone refuses, names
  both and changes nothing; `rein restore` is gone. The messages, the headers of rein's own
  files, the `rein` skill, the MCP server's instructions, the put-back's commit message and the
  docs name the new commands. A breaking change, so the next release is v1.0.0 (D37).
  `task rein:check` green.
- (2026-10-26) Decided D40 to D43 (Q47 p and q, Q48 s, Q49, Q51 x): labels say what a project
  uses and a lift says whom it reaches, `status` starts with the project you are in, Kimi and
  DeepSeek distil through the `api` backend, Kimi Code CLI is the fifth agent; P2.49 to P2.53.
- (2026-10-26) P2.51 done, test first: the judge port names the command that opens a
  conversation, `claude --resume <id>` for Claude Code, and `distill` ends with it instead of
  the bare id on the distiller's line.
- (2026-10-26) P2.49 steps (a) to (e) done, tests first: `stack` is seeded, of several values,
  `opentofu` for OpenTofu and Terraform; a label that opens a category says `multiple`, and a
  label added in an answer may be assigned in it; a lift to the organisation or a team
  without `applyIf` needs `everywhere`, and a labelled lift must keep reaching its project,
  or the answer goes back; the brief lists the organisation's projects; `resolve.Reaches`
  names the projects a declaration reaches, which `distill` prints under each candidate and
  the pull request lists. Tests that invented `stack` as a new category now invent `cloud`.
  `task rein:check` green, `go vet` for Windows green. Left: (f), the proposal for `dani`.
- (2026-10-26) P2.49 (f) drafted, not proposed: a proposal folder for `dani` in the session's
  scratchpad adds `stack:opentofu`, assigns it to the website, gives `opentofu` the
  label and the wording of both tools, and labels the two lifts `kind:static-site` or
  `kind:web-app`. Checked offline with the `proposal` package: `Check` refuses the last two,
  because it reads an `applyIf` as one project's labels and `kind` takes one value, while
  `resolve` reads it as any of them (P2.4); asked as Q52.
- (2026-10-26) P2.50 done, tests first: the query `ProjectHere` finds the clone a folder is
  in and counts what it resolves, the rules split by `paths`, with the characters of the
  rules without `paths` and of the skill listing; `status --path` prints it first, then the
  machine on one line, the organisations and the other projects. On this repository: 5 rules
  (3 always on), 11 skills, 13,425 characters in every session.
- (2026-10-26) P2.54 done, tests first (Q50 w): `execute` hands a program's output on line by
  line; the judge port's `Ask` hears progress, which the Claude Code adapter reads from the
  streamed answer; the judge service turns it into notes; a step reports a detail, said
  once above its line, and notes, drawn into its spinner. The race detector is quiet.
- (2026-10-26) Q52 AP1 done, tests first: `applyIf` holding two values of a category of one
  value is no longer refused by the proposal's check nor by `declaration edit`, since
  `applyIf` means any of its labels (P2.4). The draft for `dani` now passes the check.
- (2026-10-26) P2.52 built, tests first (Q53 PV1): `declarations/providers.yaml`, parsed
  strictly, its `distiller` an `anthropic` endpoint over https or on this machine, a model, an
  `auth` of `x-api-key` or `bearer`, the key's variable name and an optional `max_tokens`, in
  the tree and the lint; the `messagesapi` adapter sends the brief as one streamed Messages
  request over the standard library, reads text and thinking deltas, and says a refusal, an
  error event, a cut answer and an early end as they are; `distill` asks the organisation's
  provider when it declares one and refuses `--distiller agent-cli` then (D23). The README
  says which models distil. `task rein:check` green. Left: the gate with a real key.
- (2026-10-26) Released v1.0.0, the scoped reset its breaking change (D37). The tap and the
  bucket went live on the third try (P2.35). A publish run again for v1.0.0 failed on files
  that already existed: `mode: replace` replaces only the notes, so
  `replace_existing_artifacts` came in, which `task rein:publish` needs for any retry (v1.0.1).
  v1.0.1 then failed at the tap and the bucket: GoReleaser takes a repository token only as
  `{{ .Env.NAME }}` ([tmpl.go](https://github.com/goreleaser/goreleaser/blob/v2.19.0/internal/tmpl/tmpl.go#L414)),
  checked only when a channel is written, so `goreleaser check` passed; the four tokens were
  rewritten and a snapshot build with every channel's variable unset passed (v1.0.2). v1.0.2
  wrote `Casks/rein.rb` and `rein.json`, their checksums those of the release's files.
  Homebrew 6 loads a third-party tap only once trusted; a fully qualified
  `brew install --cask Danidani23/tap/rein` trusts that cask alone
  ([docs](https://docs.brew.sh/Tap-Trust)).
- (2026-10-26) Decided D44 (Q59 KS1) and built P2.55, tests first: the keychain port keeps a
  key beside the tokens, the credentials service reads the keychain then the environment and
  refuses a name that is no variable's, `rein key set` and `remove`, the query
  `DistillerKeyName`. The README says plainly that no key enters the repository.
- (2026-10-26) P2.56 built, tests first: the keychain adapter is one encoding of tokens and keys
  over a backend per system; the Linux backend's commands and its silent not-found are unit
  tested with a stubbed runner, the encoding over an in-memory backend; the Windows backend
  passes `go vet` for amd64 and arm64. The real round trip is the build-tagged
  `TestSystemKeychain`, run by `task rein:test-keychain` and by CI. Left: CI's verdict on the
  three systems.
- (2026-10-26) P2.56's gate passed: CI run 40367173967 on e90090b round-tripped a token and a
  key through GNOME Keyring on Ubuntu, Credential Manager on Windows and the login keychain on
  macOS, each step `ok` with the test run, not skipped (`REIN_KEYCHAIN_REQUIRED`).
- (2026-10-27) P2.57 built, tests first, each failing on the old code for the reported reason:
  `RemoveFieldsOutsideSpecification` in `declaration`, used by the Claude Code conversion;
  `lintErrorsOf`, shared by `distill`'s `noteLintErrors` and `propose`'s refusal, which maps
  each file back to the place it is mended; `DistillResult.LintErrors` for the summary. Left
  for you: the commit, and deleting line 31 of `housing-app-business`'s
  `skill_write-plan.yaml`, distilled before the fix, before its `rein propose`.
- (2026-10-27) P2.58 built, tests first: the brief test failed on the old brief for the
  missing pairing; the tests of the reply, of the run's `rejected` and of the distiller line
  needed the new port method and field, so on the old code they failed to compile.
  `claude -p --resume <id>` was checked by hand with Haiku: from another empty folder it found
  the conversation, kept its id and wrote into the same file. The check needed
  `--strict-mcp-config`, since without it the developer's tool servers alone overflowed
  Haiku's context; each distiller call of that distillation carried about 323,000 input
  tokens for a brief of about 95,000 characters. Gate: `task rein:check` green. Left for
  you: the commit, and a real `rein distill` whose first answer is sent back.
- (2026-10-27) P2.59 and P2.60 built, tests first, each failing on the old code for its
  reason: the arguments without `--strict-mcp-config`, the header without the distiller's
  words, the conflict note without the resolution. The adapter's arguments ran once by hand
  with Haiku: no tool server, no tool, about 6,900 input tokens. Gate: `task rein:check`
  green. Left for you: the commits.
- (2026-10-27) `rein ui` planned with the user (Q6 to Q10): D45, its
  [ADR](../decisions/2026-10-27_rein-ui-a-gateway-served-to-the-browser.md), and P4.1 to P4.4
  approved. Nothing built yet. Left for you: the commit.
- (2026-10-27) P4.1 built, tests first: the page's tests failed to build without the package,
  the browser command's without the function, and the end-to-end test on the unknown command
  `ui`. The page over this machine's own state, rendered in headless Chrome, named each
  project's organisation by its id, which a clone's record holds; the test, seeded with a slug
  where the state has an id, had missed it. Seeded as the state is, it failed, and the page
  now names the organisation by its slug. The guards held against the built binary: no
  token, another host, `localhost` and a write from another origin each answered 403. Gate:
  `task rein:check` green. Left for you: `rein ui` from this build, the page checked in the
  browser, then the commit.
- (2026-10-27) After your first look (Q11 to Q13): P4.1 got its frame, test first, the test
  failing on the missing logo, name and menu. The logo is a copy of `docs/images/rein-mark.svg`
  and its dark twin, since `embed` reaches only the gateway's own folder. P4.2 is rewritten
  for the dropdowns and Explore project, its other views moved to P4.5. Checked in headless
  Chrome, light, dark and narrow. Gate: `task rein:check` green. Left for you: the page checked
  in the browser, then the commit.
- (2026-10-27) P4.1 checked by the user in the browser (Q17) and done. D46 recorded: the page
  offers every command a person runs (Q14 R1), in the order of Q15, init finding its folder
  through a folder browser (Q16 G2). P4.2 renamed to the Projects page, P4.3 extended with
  the action pattern and `reset project`, P4.5 with `declaration edit`, `remove` and `lint`;
  P4.6 to P4.8 added. Left for you: the two commits.
- (2026-10-28) P4.2 built, tests first: the orchestration tests failed to build without the
  login parameter and `SyncedFiles`; the page tests' first run stopped on the fixture, so they
  were run once more with the route taken out, and all five failed. Two faults found on the
  way: the machine view's own `Organizations` hid the frame's menu, and the fixture lacked the
  team rule its "replaces" line expects. Checked against this machine's state through the
  built binary in headless Chrome: agents-rein's tree and its 17 files, the project menu open,
  wide and at 500 pixels, and a 404 for an unknown project. Gate: `task rein:check` green.
  The scheduled check discussed (K1 to K4, Q18 to Q21): D47 and its
  [ADR](../decisions/2026-10-28_a-scheduled-check-between-sessions.md), the phase P5; D48 and
  D49 decided by the user (Q22 a, Q23 a), which makes P5.2 and P5.3 ready. Left for you: the
  Projects page checked in the browser, then the commits.
- (2026-10-28) P4.2 checked by the user in the browser and done; their detailed feedback
  follows as its own change. Left for you: the commits.
- (2026-10-28) P4.3 built without propose, which became P4.9: sync and reset project run from
  the Projects page through the pattern of D46, preview, confirmation, steps streamed as
  server-sent events, Cancel, outcome. Tests first; their first run came after the code, so
  they were run once more with the action routes taken out, and four failed. Rendered over
  the test fixture in headless Chrome, not against this machine, so no clone of yours was
  synced: the refusal page showed an empty Steps heading and the next step of a success,
  each caught by a test first and fixed. Gate: `task rein:check` green, the web tests also
  under the race detector. Left for you: Sync on a project of yours in `rein ui`, which
  writes its clone as the session-start hook does, then the commits.
- (2026-10-28) P5.6 and P5.7 added (Q24 a, Q25 both): the check's findings in Claude Code's
  status line and as notifications from the open page.
- (2026-10-28) D50 to D54 decided by the user (Q26, Q28 c, Q29 a to Q35 a): an app that stays
  resident owns the machine, the CLI, the session-start hook and the tool server ask it, and
  the state lives in an encrypted bbolt store. Two ADRs written; the scheduled-check ADR
  superseded, the compiler and `rein ui` ADRs amended; D19, D47 and D49 superseded, D2, D45
  and D48 amended; P5.3, P5.4 and P5.7 dropped; the phase P6 added. No code changed. Left for
  you: reading both ADRs, the diagram in the app ADR checked in a Markdown preview, and the
  commits.
- (2026-10-28) D55 to D57 decided by the user (Q38 a, Q40 a, Q41 a) and P4.9 moved after P6.3
  (Q39 a); the app ADR amended; P6.7 added. P6.1 built: the program runner per caller, with
  its environment, its PATH, its own Ctrl-C and a detached start; git, the Claude Code agent
  and judge, the keychain, credentials, updates and the working copy read the caller's
  environment; the CLI resolves paths from the caller's folder and runs a command for a caller
  through `RunFor`; the tool server resolves a relative path from its session's folder; the
  `owner` gateway; `main` relays every command but `version`, `lint` and help, starting the
  owner when none of its build answers. Tests first; their first runs failed at the build, so
  the caller's environment, folder and the end-to-end relay were broken once on purpose and
  their tests failed. Gate: `task rein:check` green, the changed packages also under the race
  detector, the owner's tests five times in a row. Checked by hand with the built binary on a
  scratch home, never this machine's: `status` started `rein owner`, a second command took
  41 ms through it, `rein ui` ended with 130 on Ctrl-C and closed its port, the socket was
  `srw-------`. Not checked by hand: Linux and Windows, which CI covers at the push. Left for
  you: the commits.
- (2026-10-29) P6.7 built: the collision rules R1 to R3 of D56 in the background process,
  through one queue per process in front of the lock file. `task rein:check` green; the race
  detector clean on localstate, the CLI and web gateways and `cmd/rein`; the queue's tests five
  times in a row. Each new behaviour was broken once on purpose and its test failed: the
  join, the waiting notice of the queue, the CLI's waiting line, Cancel while waiting on the
  page. Checked by hand with the built binary on a scratch home, against a local server that
  answers GitHub's device flow after 4 seconds: a second identical `rein login` said it waited
  for the first and ended with its error, a `rein logout` said what it waited for and then
  ran, and `status` took as long beside the login as alone. Left for you: the commit.
- (2026-10-29) P6.2 built: rein's encrypted store, `store.db`, bbolt with AES-GCM, the key in
  the keychain; the state, the ledger and the snapshots moved in; `rein store` shows it.
  `task rein:check` green; the race detector clean on the store, localstate, the ledger, the
  snapshots, the orchestration and `cmd/rein`. Each of three behaviours was broken once on
  purpose and its test failed: a value bound to no name, a lost store accepted, a reset that
  keeps the store. Checked by hand with the built binary on a scratch home, the key in a file
  keychain, never this machine's keychain: an earlier rein's `state.yaml` and a snapshot moved
  in at the first command and their files went, the store file holds no value in the clear, a
  lost key and a lost store were each named with nothing made in their place, and a reset
  erased the store and its key and kept the login in a new store. Not checked by hand: the
  key in the macOS keychain, Linux and Windows, which CI covers at the push. Left for you: the
  commit.
- (2026-10-29) P6.3 built, waiting for your check: the app is `rein` built with the `app` tag,
  the background process with a window, a menu bar icon, notifications, one instance and a
  start at login; the CLI starts it where it is installed and reports one of another version.
  `task rein:check` green, now with `go vet -tags app` on macOS and Windows; the owner's tests
  five times under the race detector. Left for you: `task app:try`, then the window, the menu
  bar icon and its three items; the commit after that.
- (2026-10-29) P6.4 built, waiting for your check with P6.3: a reset of a project or of the
  machine, or a sync with `--force`, waits for a confirmation in the app's window, `--yes`
  included, and says where it waits; the window shows the question and a notification leads
  to it. `task rein:check` green with `go vet -tags app`; the window's and the CLI's tests
  under the race detector. Touch ID and Windows Hello looked into with their sources, P6.8
  added for the choice.
- (2026-10-29) P5.1, P5.2, P5.5 and P5.6 built, waiting for your check with the app: `rein
  check`, `rein auto-sync`, `rein status-line` and `rein check --line`; the check in the app
  every minute with notifications; the findings and the switch in the pages. `task
  rein:check` green; tests over the fakes for the workflow, the service, the commands and the
  pages, and an end-to-end test over real git in which a push leaves the clone behind and
  automatic sync then syncs it.
- (2026-10-29) D58 to D60 decided (Q46 a, Q47 a, Q48 a), P6.8 chosen (Q43 b), P6.5 waits for
  you (Q44). Built, waiting for your check in the app: login and logout from This machine
  through the `Login` workflow, which `rein login` runs too; the shared wording package, with
  the reset's and the sync's sentences; Touch ID before a Confirm counts. `task rein:check`
  green with the app vetted for macOS and Windows; tests over the fakes for the workflow, the
  service's wait, the page's actions, the window's links and the check before a Confirm.
- (2026-10-29) P4.8 built, waiting for your check in the app: update, reset machine and key
  remove on This machine, beside login and logout; `rein update` and `rein reset machine` now
  take their plans from queries and their sentences from `wording`. `task rein:check` green.
- (2026-10-29) P4.4 built, waiting for your check in the app: distill from the Projects page;
  `rein distill` now prints its result from `wording`. `task rein:check` green.
- (2026-10-30) P6.3 checked by you on macOS: the window, the menu bar icon and Log in through
  the window, after the fix for the white window. `task rein:check` green. Left for you: the
  commit.
- (2026-10-30) D61 to D65 decided (Q52 a, Q53 a, Q54 a, Q56 a, Q57 a, Q58 a, and the account
  as a filter in place of Q55 b's profile); P7 added and approved, P7.1 to P7.5.
- (2026-10-30) P7.1 to P7.5 built, waiting for your check in the app: the start at login,
  accounts with their CLI commands and page, the Notifications list with the account filter,
  the red count in the menu bar and the window's menu, and an Actions menu per page. `task
  rein:check` green after each item, the app vetted for macOS and Windows and bundled. Left
  for you: `task app:try`, then the checks each item names; the commits after that.
- (2026-10-30) Q59 a: P7.1's login item is checked with P6.5's install. Q60 a: P7.5's
  Actions dropdown replaced by an action bar under the top bar on every page, D65 reworded.
  `task rein:check` green. Left for you: the check of the bar in the app.
- (2026-10-30) P7.5's bar checked by you in the app ("looks okay"). P4.9 built, waiting for
  your check in the app: a waiting proposal reviewed and proposed from the Projects page, the
  propose sentences shared with the CLI through `wording`. `task rein:check` green.
- (2026-10-30) Accepted by you ("things look okay for this stage of development"): P6.4, P5.1,
  P5.2, P5.5, P5.6, P4.8, P4.4 and P7.1 to P7.4, marked done and cut as one commit each, the
  login note moved back under P4.8 from under P5's heading; `task rein:check` green on each
  commit's tree. Q62 a: P7.5's actions became squares with an icon, a short name and a hint
  on hover and focus, under the title; `task rein:check` green. Q63 a: P4.7 becomes the
  Organisations page, next after your check of the squares. Left for you: the commits, then
  the squares in the app.
- (2026-10-30) D66 and D67 decided (Q63 a, Q67 a, Q68 a, Q69 a). P7.6 built, waiting for your
  check in the app: the Agents page and `rein agent list`. `task rein:check` green. P4.7
  reshaped as the Organisations page, next.
- (2026-10-30) P7.6's page made one line per agent, its text in a tile of its own, as you
  asked. P4.7 built as the Organisations page, waiting for your check in the app; its changes
  of teams, projects and labels, and destroy, split into P4.10. `task rein:check` green.
- (2026-11-01) P4.10 built, waiting for your check in the app: teams, projects, the label
  registry and destroy changed from an organisation's page, their sentences shared with the
  CLI through `wording`. `task rein:check` green. Left for you: `task app:try`, then the checks
  P7.5, P4.9, P7.6, P4.7 and P4.10 name; the commits after that.
- (2026-11-01) D68 decided (Q70 a, Q71 a, Q72 a). P7.7 built, waiting for your check in the
  app: Home, and the login before everything else. `task rein:check` green. Left for you:
  `task app:try`, then the checks P7.5, P4.9, P7.6, P4.7, P4.10 and P7.7 name; the commits
  after that.
- (2026-11-18) GitHub's Windows job green again: the lock test waits for the go command running
  it, not pid 1 (9ed6aa2); the macOS app folders join with a slash on every system and the
  notifications test writes its folders as the system does (9060be1). The agents adapter's
  test names its command `codex.exe` on Windows, folded into P7.6. D69 decided (Q77 a, Q78 b);
  P7.8 added, the release of v2.0.0.
- (2026-11-28) Accepted by you: V1.1 to V1.6 (P7.5, P4.9, P7.6, P4.7, P4.10 and P7.7 in the
  app), V4 (P7.10's bar) and V5 (P7.11's columns and cut values). With P7.9, accepted on
  2026-11-18 (V3), and P7.12, they are marked done and cut as one commit each, `task
  rein:check` green on each commit's tree. Left for you: the commits, then P7.8's upgrade
  check and release.
- (2026-11-28) D74 to D83 decided over Q89 to Q110, after `init` and `distill` in a product
  repository's clone passed over its Antigravity settings and the project had to be created
  before `init`. P8 written, P8.1 to P8.10, to be built after v2.0.0 (P7.8); the makers'
  layouts recorded in [harness-management.md](../harness-management.md#antigravitys-and-devin-desktops-settings).
  D24 superseded in part by D80; the slot map's user cell for always-on rules corrected to
  the imported `user.md`. Nothing built.
- (2026-11-29) P7.8 started: the upgrade from v1.3.0 tried in a scratch home, everything
  v1.3.0 wrote found again and used by this build (the item has the steps). GitHub's check
  failed on Windows for fbf2e7b, the window's templates checked out with CRLF; a root
  `.gitattributes` keeps LF everywhere (Q112 a). Left for you: its commit and push, then,
  once the check is green on Linux, macOS and Windows, `task rein:release`.
- (2026-11-30) GitHub's check green on Linux, macOS and Windows for a53aeb9, the
  `.gitattributes` commit. Before the release, its notes (Q113 a): the header says the
  desktop app is not part of it, and the breaking `docs` commit behind v2.0.0 is no longer
  filtered out. Left for you: its commit and push, then, once the check is green again,
  `task rein:release`.
- (2026-11-30) v2.0.0 released by you (0c4ad22), GitHub's check green on c66d548 before it;
  the release page, the macOS archive and the Homebrew and Scoop packages checked here. P7.8
  done. Next: P8, built in the order it gives, then v2.1.0 (P8.10).
- (2026-12-01) P8.1 built as a table in the library `layouts` and the query
  `SettingsOutsideRein` (Q114 a); P8.11 added for the agents' homes, after P8.2 (Q115 a).
  `task rein:check` green. Left for you: its commit. Next: P8.2's plan.
