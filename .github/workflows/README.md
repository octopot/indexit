# GitHub Actions

| Workflow | Name | Runs on | Does |
| --- | --- | --- | --- |
| [ci](#ci) | Continuous integration | PR and push to main (Go files, config schema, `skills/`, release config), `v*` tag, monthly, manual | Lint, tests, coverage to Codecov, vulnerabilities, release config |
| [cd](#cd) | Continuous delivery | `v*` tag, manual | Verify the tag, build the GitHub release and call Hubs for stable tags. A manual branch run builds a snapshot. |
| [Hubs](#hubs) | Release channels | Called by CD, manual | Collect neighbor links and publish the Formula, changelog, installer, skill and module records |
| [docs](#docs) | Documentation delivery | PR and push to main (`docs/`), monthly, manual, reusable | Build the site; deploy it to Pages from main |
| [tools](#tools) | Tools validation | PR and push to main (tools and tool pin inputs), monthly, manual | Install the tools module, check generated code, tool versions and vulnerabilities |
| [doctor](#doctor) | Repository doctor | daily, manual | Compare the repository with GitHub and explain fixes |
| [caches](#caches) | Workflow caches cleanup | monthly, manual, reusable | Delete all Actions caches |
| [warmup](#warmup) | Workflow caches warmup | after caches cleanup, push to main (`go.sum`, `tools/go.sum`, `.goreleaser.yml`), twice a week, manual | Refill Go, docs and tools caches; keep the release build cache warm |
| [pulls](#pulls) | Pull request caches cleanup | PR closed, daily, manual | Delete the caches of closed PRs |
| [runs](#runs) | Workflow runs cleanup | monthly on day 2, manual, reusable | Delete completed runs, with a dry run |
| [stale](#stale) | Stale issues cleanup | daily, manual, reusable | Mark and close stale issues and PRs |

Schedules are in UTC: cleanups and the doctor at 06:00, checks at 07:00, monthly on day 1;
runs cleanup on day 2, so the runs of day 1 stay readable until then; the release warmup on Mondays and Thursdays.

```mermaid
flowchart LR
  dev([developer]) -- PR / push main --> ci & docs & tools
  dev -- "git push --atomic origin main vX.Y.Z" --> hook{{pre-push hook}}
  hook -- tag --> cd & ci
  cron([schedule]) --> ci & docs & tools & doctor & caches & runs & stale & warmup & pulls
  caches -- completed --> warmup
  dev -- PR closed --> pulls
  cd --> release[(GitHub release)] & tap[(Homebrew tap)] & catalog[(octolab/skills)] & modules[(octolab/vanity)]
  docs --> pages[(GitHub Pages)]
```

## Common ground

- All external actions use commit SHAs with release tags in comments.
  Dependabot checks on Mondays, groups maintenance and security updates separately, and waits seven days for version updates. Review upstream changes and the action
  contract before accepting an update. The version history, migration notes
  and verification results of the last audit are in
  [the audit report](../reports/20260918T132440Z.md).
- GitHub-hosted Ubuntu runners (`ubuntu-24.04`) supply the runtime the actions need.
- Go follows the current stable release: `go.mod`, `tools/go.mod`, `GO_VERSIONS`
  in the `Makefile` and every `setup-go` move together; tests also run on `1.x`.
- Workflow permissions default to `contents: read`; publishing and maintenance
  jobs request more explicitly.
- Every workflow except doctor and pulls ends with a `notify` job that posts to Slack.
  `SLACK_WEBHOOK` is optional: an empty value skips the notification. Commit
  messages and dispatch reasons reach the message through environment variables.
- Secrets are checked by `make doctor`, which prints how to create a missing one.

| Secret | Used by | Purpose |
| --- | --- | --- |
| `OCTOLAB_RELEASER_CLIENT_ID` | cd, Hubs, doctor | Client ID of the GitHub App "OctoLab Releaser" that publishes the six records in [Hubs](#hubs) |
| `OCTOLAB_RELEASER_KEY` | cd, Hubs, doctor | Private key of that App |
| `SLACK_WEBHOOK` | all but doctor and pulls | Notifications, optional |

### Set up GitHub

Nothing here is stored in the repository, so a fresh repository or a fork needs it once:

1. Settings → Pages → Source: **GitHub Actions**; the `github-pages` environment
   must allow deployments from main. Custom domain: `indexit.octolab.org`,
   declared as `pages.cname` in `.github/settings.json`, with Enforce HTTPS on.
2. `OCTOLAB_RELEASER_CLIENT_ID` and `OCTOLAB_RELEASER_KEY`: the Client ID and a
   private key of the GitHub App "OctoLab Releaser", owned by `octolab`, with
   no webhook, Contents write and Variables read, installed
   on `octolab/homebrew-tap`, `octolab/changelog`, `octolab/skills`, `octolab/vanity`,
   `octolab/install` and `octopot/kamil.samigullin.info`. Save both as secrets of the
   `octopot` organization available to this repository. The release itself
   uses the workflow token. `octolab/skills` registers the tool in its
   `ownership.yml`; the publisher verifies the repository through `PUB_SKILLS`.
3. Branch protection of main: require signed commits; `.github/settings.yml`
   cannot set it.
4. Activate the repository in Codecov; the upload uses OIDC, no `CODECOV_TOKEN`.
5. Enable the workflows that were disabled by hand, after pushing the YAML that
   should run: `gh workflow enable <file> -R octopot/indexit`. The doctor
   reports every workflow that is not active, except those that
   `workflows` in `.github/settings.json` keeps off on purpose, with the
   reason it prints: `cleanup.stale.yml` for now.

Then dispatch ci, tools and docs, run doctor after the first Pages
deployment (`make workflow-doctor`), and dispatch cd on main for a snapshot.
Do not dispatch the cleanups to try them out: they delete data.

## ci

[ci.yml](ci.yml) keeps the main branch green and reports coverage.

```mermaid
flowchart LR
  lint[lint: golangci-lint]
  test[test: vet and format, tidy modules, tests, coverage, install and skill install checks] --> report[report: Codecov via OIDC]
  vulns[vulns: tool pins, release helpers, settings and config schema, goreleaser config, application vulnerabilities, generated code]
  hubs[hubs: preview the release channels]
  lint & test & report & vulns & hubs --> notify[notify]
```

- Runs on PRs and pushes to main that touch Go code (outside `tools/`),
  `go.mod`, `tools/go.mod`, `tools/go.sum`, `Makefile`, `Taskfile`, the config schema and its test data, the
  agent skill in `skills/`, the README, changelog notes, public assets,
  the Hugs declaration, the lint or release configuration, the release
  helpers or hooks, or the workflow itself; on `v*` tags; monthly; manually.
- Every gate of the release runs here first: an untidy `go.mod`, a broken
  `.goreleaser.yml`, a broken release helper or hook, or a vulnerable
  dependency fails on main, not on the tag.
- `vulns` scans the application only; tool vulnerabilities belong to [tools](#tools).
- **Hubs** runs on the indexit repository with read access. It previews the
  Formula, changelog record, installer, skill and module registration, and
  checks catalog ownership where available. The changelog preview uses the
  newest stable note and omits the optional Hugs thumbnail. These checks
  use public catalog access. The publisher checks admission with its catalog token.
  The skill preview is skipped for a release candidate. The normal skill
  tests still run in CI.
- Codecov uses GitHub OIDC (`id-token: write`). The repository must be activated
  in Codecov; no `CODECOV_TOKEN` is needed.
- PRs get no notification.
- On both Go versions, `test` installs the binary, then installs the agent
  skill with it into an empty temporary home for Claude Code and Codex and
  requires `skill status --exact` to report both copies intact: the maintainer
  installs the skill through the catalog, so this keeps the CLI path checked.
  Makefile builds use the exact tag as their version, or `dev` between tags.
  A branch build must not claim the previous release while embedding a newer skill.

## cd

[cd.yml](cd.yml) checks the tag, builds the GitHub release and invokes Hubs for stable tags.

```mermaid
flowchart LR
  tag[Signed tag] --> checks[Signature, release note and tests]
  checks --> release[GoReleaser archives and GitHub release]
  release --> hubs[Hubs on stable tags]
  release --> formula[Formula artifact]
  formula --> hubs
```

- `make release-check TAG=<tag>` and the pre-push hook check the tag against the branch being pushed. CD verifies that GitHub trusts the annotated tag, checks release credentials and renders the note from the Pages URL before building.
- GoReleaser uses the workflow token to publish four archives and `checksums.txt`. The skill in each archive and the embedded skill are compared with the source. RCs stay prereleases and do not invoke Hubs. A manual run on a branch builds a snapshot and checks the skill in its archives.
- GoReleaser generates the Formula, including the service definition through `brews`, and saves it as the `homebrew` artifact for 30 days on stable tags. The generator is configured with `skip_upload: true` and brew-action publishes the Formula. Revisit packaging before upgrading to a GoReleaser version that drops `brews`.

## Hubs

[cd.hub.yml](cd.hub.yml) resolves the stable release and checks that its annotated tag is verified. Each link action describes the destination for the same tag. All five links must exist before any publisher runs. Each publisher receives the full list and drops links to its own catalog.

| Job | What it publishes |
| --- | --- |
| Homebrew tap | The Formula and its catalog record, with shell completions and the macOS service. The installation remains `brew install --formula octolab/tap/indexit`. |
| Changelog | Independent announcements in `octolab/changelog` and `octopot/kamil.samigullin.info`. The first keeps four neighbors. The personal site keeps all five public links, including the OctoLab changelog. |
| Installer | A POSIX installer derived from the tagged `.goreleaser.yml` and verified against the published release assets and checksums. |
| Agent skill | The embedded skill for macOS and Linux in the catalog, compared by digest with the source at the tag. |
| Go module | The vanity record and import discovery for the packages of `go.octolab.org/toolset/indexit`. |

The OctoLab Releaser App mints one token per destination. Configure Contents write, Variables read and the matching `PUB_*` admission entry for the source repository ID. The Hubs job in CI previews records using public access. The doctor verifies admission with each App token. The publishers repeat admission before writing.

Retry a failed job from the original CD run with `gh run rerun <run-id> --failed`. A manual Hubs run takes an explicit stable `tag` or selects the newest stable release, with an optional `dry-run`. Pass `release-run-id` from CD when the tap lacks that version’s Formula and its artifact is still available. A repeated announcement keeps the existing record intact.

To replay a stable release, run Hubs on `main` with its original tag. Review each decision in the dry run. For a missing announcement, expect `publish` for the missing destination and `unchanged` for the others. Check that the tap, skill and vanity tags exist before replaying. A publisher can restore a missing tag or refresh a changed catalog record.

```sh
gh workflow run cd.hub.yml --ref main -f tag=v0.4.3 -f dry-run=true
gh workflow run cd.hub.yml --ref main -f tag=v0.4.3
```

The project publishes human and agent guide links through [`.github/hugs.json`](../hugs.json). The build does not sign or notarize the binary. The existing Homebrew service uses the same binary as the CLI.

## docs

[cd.docs.yml](cd.docs.yml) builds the Nextra site and deploys it to GitHub Pages.

```mermaid
flowchart LR
  check[Pages URL matches settings.json pages] --> build[build: npm ci, static export with BASE_PATH and SITE_URL] --> deploy{main, not a PR?}
  deploy -- yes --> pages[(GitHub Pages)] --> smoke[smoke test: pages, assets, og:image, 404, redirect]
  deploy -- no --> skip([artifact only])
  build & pages --> notify[notify]
```

- Runs on PRs and pushes to main that touch `docs/`, `.github/settings.json`,
  `release.mjs`, `Taskfile`, `bin/lib/` or the notify action; monthly;
  manually; as a reusable workflow.
- On main, `BASE_PATH` and `SITE_URL` come from the Pages configuration; PR
  previews take them from `.github/settings.json` (`release.mjs site-env`)
  and need no Pages access.
- No `CNAME` file is needed: a custom domain is set in Settings → Pages and
  declared as `pages.cname` in `.github/settings.json`; the build stops while
  they disagree. The domain is baked into the build, so rebuild after changing
  it (see [docs/README.md](../../docs/README.md)): switch Settings → Pages
  first, then merge the new `pages.cname`; the site serves stale asset paths
  until that deploy finishes. A fork deploying its own Pages must drop or
  change `pages.cname`.
- Independent of releases: merge a note and its new pages before tagging if the
  release must link to them from the first minute.

## tools

[tools.yml](tools.yml) keeps the tools module installable and its generated code in sync.

```mermaid
flowchart LR
  install[make tools, one binary per tool directive] --> tidy[go-tools-tidy, generate, git-check] --> pins[tool-pins-check] --> check[go-tools-check: verify, govulncheck tool] --> notify[notify]
```

- Runs on PRs and pushes to main that touch `tools/**.go`, `tools/go.mod`,
  `tools/go.sum` or the inputs to the tool pin check. Those inputs include
  workflows, local actions, the checker script, `Makefile`, `go.mod`,
  `README.md` and `docs/content/`. Also runs monthly and on manual dispatch.
- `make tool-pins-check` catches what `make go-tools-update` leaves behind:
  CI installs golangci-lint from `tools/go.mod`. GoReleaser is out of the tools module, so the
  versions that ci, cd and warmup pass to its action must each name one
  release, the same one; the Go versions in
  `tools/go.mod`, the workflows, `GO_VERSIONS` of the `Makefile` and "Go X.Y
  or newer" in the docs must be on the Go line of `go.mod`; the workflows
  must agree on Node.js. It runs here before the scan, in ci `vulns` and in
  the doctor.
- The vulnerability scan of the tools fails only this workflow, never CI or a
  release; see [tools/README.md](../../tools/README.md).

## doctor

[doctor.yml](doctor.yml) runs `release.mjs doctor` and `preflight` in CI; `make doctor` runs the first one locally, and `make workflow-doctor` dispatches the workflow on main and waits for its result.

```mermaid
flowchart LR
  doctor[compare with GitHub: default branch, workflows, Pages, site smoke test, go.octolab.org imports, secrets, tool pins, goreleaser config] --> preflight[check release secrets] --> token[mint the tap token] & catalog[mint the catalog token] & vanity[mint the vanity token] & installer[mint the installer token] & changelogs[mint both changelog tokens]
```

- Daily and manual: a Pages domain change triggers no workflow, so a site
  built for the old domain is caught here. Each problem is printed with what
  to fix and where.
- `go.octolab.org` is in `GOPRIVATE`, so `go` resolves it directly: every
  vanity module in `go.mod` and `tools/go.mod` must answer `?go-get=1` over
  verified HTTPS with a `go-import` tag. A lapsed certificate fails here before
  a fresh runner hits it; `node .github/scripts/release.mjs vanity` checks
  only that.
- The workflow token cannot list secrets, so they show as `unverified` there;
  preflight checks the release credentials. Doctor mints a token for each
  destination and verifies its publisher registry. Both changelogs must
  admit the indexit repository ID through their own `PUB_CHANGELOG`.
  Locally, `gh` sees the organization secrets shared with the repository.

## caches

[cleanup.caches.yml](cleanup.caches.yml) deletes every Actions cache with the built-in GitHub CLI.

```mermaid
flowchart LR
  delete["gh cache delete --all"] --> notify[notify]
  delete -. completed .-> warmup([warmup])
```

## warmup

[warmup.caches.yml](warmup.caches.yml) refills the caches right after a successful cleanup.

```mermaid
flowchart LR
  deps[Go modules] & docs[docs npm] & tools[tools module] & release[release builds] --> notify[notify]
```

- The keys match the consumers: the Go matrix of ci uses `go.sum`; the tools
  job uses `tools/go.sum`; ci `vulns` uses both.
- **The release build cache lives on main.** A tag can restore only caches of
  its own ref and of the default branch, so the cache `cd` restores is made
  here: `goreleaser build` of every target, then the tools and the tests that
  `cd` runs, keyed by the Go version and `go.sum`, `tools/go.sum`,
  `.goreleaser.yml` and the warmup itself. A push to main that changes one of
  them rebuilds it, incrementally from the previous one, a run twice a
  week keeps it inside GitHub's 7-day eviction window, and the other jobs run
  only after a successful cleanup or on demand.
- `cd` builds with full parallelism only on the exact key; any other match
  brings the modules but not a warm build cache, so it keeps `--parallelism 2`
  (a cold cross-compile of gotd takes ~5GB per target on a 16GB runner).

## pulls

[cleanup.pulls.yml](cleanup.pulls.yml) deletes the caches of a pull request once
it is closed: they are scoped to `refs/pull/<n>/merge` and of no use after it,
but count against the 10GB quota. It runs on `pull_request_target`, which keeps
a writable token when Dependabot closes its own PR, and checks out no code.
A run still in progress when its PR closes saves its caches afterwards, so a
daily run sweeps the caches of every PR that is no longer open.
It has no `notify` job, as it runs on every closed PR.

## runs

[cleanup.runs.yml](cleanup.runs.yml) deletes completed workflow runs, without age or count retention.

```mermaid
flowchart LR
  delete[delete completed runs] --> notify[notify]
```

- To clear the history, run it with `pattern: All` (the default) and `dry_run`
  unchecked. Scheduled and reusable runs also target all workflows, Dependabot
  included. Active runs, including this one, remain.
- The upstream action also deletes orphaned runs of workflows that no longer
  exist, whatever their status or the selected workflow.

## stale

[cleanup.stale.yml](cleanup.stale.yml) marks inactive issues and PRs, then closes them.

```mermaid
flowchart LR
  check[mark and close stale issues and PRs] --> notify[notify]
```

- Issues and PRs with an assignee, a milestone or `status: pending` are exempt.
- [.github/integrations/stale/stale.yml](../integrations/stale/stale.yml) keeps
  the settings of the retired Stale app for reference; nothing reads it.

## Local checks

Pin external actions to the full commit SHA and record the corresponding release tag in the comment. When updating an action, update every reference to the same release across workflows and local actions.

```sh
make tools
make source-check lint test
make go-deps-tidy go-tools-tidy generate git-check
make config-vet release-config-check go-deps-check
make go-tools-check
node --test .github/scripts/*.test.mjs
actionlint
```

`make release-config-check` needs `goreleaser` on `PATH`, of the version
`cd.yml` pins: `make tools` does not install it. A manual run of [cd](#cd) on
a branch builds the snapshot of every release target.
