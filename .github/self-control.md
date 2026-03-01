# Self-control

Open checks that outlive a working session: things to look at later, decisions
that are waiting, and follow-ups that still need an issue. Each item says when
to look, what proves it and what to do if it fails. An item is removed once it
is proven or moved into an issue; a release adds the checks it leaves open
([AGENTS.md](../AGENTS.md#7-self-control-and-cleanup)).

## Watch

### Release build cache ([IDX-6](issues/IDX-6.md), #105)

The issue now asks for one bounded release cache on `main`, not an exact key
on a tag (2026-11-22). Proven so far: v0.4.1 restored a cache from `main` and
built the binaries in 21 s at `--parallelism 2`, and no cold release ran out of
memory since 2026-09-22. On 2026-11-22 cache usage went over the 10 GB quota:
four release caches of about 2 GB each on `main` after four pushes in seven
minutes, one of them usable. v0.4.2 restored the exact key from `main`, skipped
the parallelism limit, built the binaries in about 2 s and saved no cache
(`cd` run 45056412164); usage stood at 10.1 GB in 8 caches right after it,
four of them release caches on `main`.

- [ ] **An hour after a push to `main` and a day after dependency merges**:
  `gh cache list --ref refs/heads/main --key release-` shows one cache, and
  `gh api repos/octopot/indexit/actions/cache/usage` is under 7 GB with no pull
  request open. Until #105 bounds the cache, a miss here is expected; record the
  numbers in the issue.
- [ ] All the criteria of #105 hold → tick them and close it as completed. If
  the Slack notifications of the warmup (every `go.sum` merge, twice a week)
  are noise, notify on failure only: five warmup runs on 2026-11-22 make the
  case.
- [ ] **File an issue**: `cd` downloads GoReleaser from GitHub Releases on every
  run, and v0.4.1 needed five attempts over 2h25m because the download
  answered 504. GoReleaser is out of the tools module, so the download is its
  only source, also for the `vulns` job of `ci` and the warmup.

### Milestones (redesigned on 2026-11-24)

The milestones now name what a user gets: M1–M3 are closed after the fact by
what v0.1.0–v0.4.0 shipped, M4 and M5 are ahead
([IDX-P1](roadmap/IDX-P1.md)).

- [ ] **At the next roadmap review, before v0.5.0**: the closed milestones
  helped, not only shipped. Proof: a Telegram conversation was exported and
  used without copying messages by hand ([IDX-M1](roadmap/IDX-M1.md)); a
  channel or person note was filled from `fetch peer` without copying profile
  fields ([IDX-M2](roadmap/IDX-M2.md)); notes saved from posts still show their
  photographs ([IDX-M3](roadmap/IDX-M3.md)). If one fails, file an issue on
  what got in the way.
- [ ] **Owner's decision**: criterion 3 of [IDX-8](issues/IDX-8.md) (#109) is
  false as written: an invite Telegram lets the account temporarily peek into
  gives a full card to a non-member, as the v0.2.0 guide says. Reword it to
  the shipped behaviour and tick it, or keep it open. Proven when `roadmap` no
  longer reports IDX-8.
- [ ] **Owner's decision, before [IDX-10](issues/IDX-10.md) (#128) starts**:
  whether the agent skill's note recipe renders formatting entities. If it
  does, that is a second task of [IDX-M4](roadmap/IDX-M4.md), and its done when
  names the note.
- [ ] **Owner's decision**: the title of the board, "Telegram integration", now
  that [IDX-M5](roadmap/IDX-M5.md) is the vault index.

### Tools

- [ ] **On the first release of goreleaser/fileglob that builds with
  github.com/gobwas/glob v1**: return `github.com/goreleaser/goreleaser/v2` to
  the tools module next to golangci-lint and bring the `go-dist-check` target
  back, also in `full-check`. golangci-lint v2.16.0 requires glob v1.0.0, and
  fileglob v1.4.1 imports packages that glob v1 no longer has, so the two do
  not build in one module. Until then goreleaser-action alone builds the
  release, and its step "Install GoReleaser" in `ci.yml` serves
  `make release-config-check`. Proven when `make tools` installs goreleaser
  and `make go-dist-check` passes. GoReleaser brings GO-2026-5932
  (`golang.org/x/crypto/openpgp`, through ko and cosign) and GO-2026-6225
  (`github.com/chrismellard/docker-credential-acr-env`) back into
  `make go-tools-check` unless they have a fix by then.
  `go-dist-installer` is no part of it: it needs godownloader, which is
  archived and not in the tools module.
- [ ] **On the first Dependabot version update for `/tools/`**:
  [IDX-21](issues/IDX-21.md) is proven when the tools PR triggers Tools
  validation and CI, and CI installs and runs the linter selected by its
  `tools/go.mod`. If the PR is missing, inspect the Dependabot run after
  the cooldown. If the lint job fails, check the selected version and
  configuration before merging.

- [ ] **Tool pins**: nothing moves the GoReleaser version that `ci.yml`,
  `cd.yml` and `warmup.caches.yml` pin, v2.20.5: it is out of `tools/go.mod`,
  so `make update` and Dependabot do not see it. Move the three together by
  hand; `make tool-pins-check` catches a drift between them.

### Site

- [ ] **On the first Nextra release after 4.6.1** (shuding/nextra#4990): move
  the `nextra-theme-docs` override in `docs/package.json` to zod 4.6.6 or
  later, or drop it, and drop the katex and minimatch overrides its own
  ranges cover. Proven when `npm audit` in `docs/` is clean and the site
  builds.

Overrides in `docs/package.json`:

| Package | Override | Why |
| --- | --- | --- |
| katex | `^0.18.2` | advisories below 0.18.2; Nextra and mermaid ask for 0.16 |
| minimatch | `^11.0.1` | advisories below 11.0.1; Nextra → ts-morph asks for 10 |
| zod | `4.1.12` under `nextra-theme-docs` | **kept vulnerable on purpose**: newer zod breaks Nextra 4.6.1 (shuding/nextra#5036). It validates the repository's own config at build time only; the alert (GHSA-mrhx-c7xc-m3w5) is dismissed as a tolerable risk |
| @xmldom/xmldom | `^0.9.12` under `speech-rule-engine@4.1.4` | advisories of the version speech-rule-engine asks for |

## Follow-ups to file

- [ ] Parked by the owner on 2026-10-20, release first: saving a single
  Telegram post as a note, with its photographs served by `indexit service`.
  The indexit skill describes the post → note workflow it would build on; the
  tool that would use it lives outside this repository. File it when the owner
  picks it up.

## Checks by occasion

Not open work: what to check each time the occasion comes.

### After Dependabot fails or a security alert opens

A security update of a transitive dependency of `docs/` fails with
`security_update_not_possible` when its parent pins an older range.

- [ ] **Lift it with `overrides`** in `docs/package.json`, then `npm install`
  and `npm audit` in `docs/`, and build the site. Proven when `npm ls <name>`
  shows the patched version and the site builds; add a row to the table of
  overrides above.
- [ ] **When an override cannot be lifted** (the site breaks), dismiss the
  alert as a tolerable risk with the reason and the upstream issue, and say
  so in the table.
