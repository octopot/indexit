# indexit documentation

An English site with a promotional home page, guides and releases for the v0.5.2 feature set, built on the existing Nextra 4 / Next.js stack.

## Run locally

Use Node 24 (the CI version). From the repository root:

```sh
./Taskfile docs npm ci
./Taskfile docs dev
```

Open the local URL printed by Next.js, normally <http://localhost:3000>.

Or, from `docs/`, run `npm ci` and `npm run dev`.

## Build

For a production server:

```sh
./Taskfile docs build
./Taskfile docs start
```

For GitHub Pages:

```sh
TARGET=static SITE_URL=https://indexit.octolab.org/ ./Taskfile docs build
```

Static output is written to `docs/dist/`. `SITE_URL` is required; add `BASE_PATH=/indexit` only when hosting under a path, as on the default `octopot.github.io/indexit/`. The [Pages workflow](../.github/workflows/cd.docs.yml) supplies both: from the Pages configuration on main, from `.github/settings.json` for PR previews. Local development remains available while the static build runs.

## Edit the content

| Location | Purpose |
| --- | --- |
| `content/index.mdx` | Title and description of the home page |
| `components/home/` | Sections of the home page and their styles in `home.css` |
| `components/home/data.mjs` | Sample records, commands and the list of sources with their status |
| `components/brand.jsx` | The mark and the wordmark |
| `components/workflow-demo.jsx` | Interactive fx and fzf illustrations using fictional sample data |
| `components/demo-data.mjs` | Sample records and simple matching helpers for the illustrations |
| `content/quick-start.mdx` | Agent setup entry point and manual quick start |
| `public/quick-start.md` | Plain Markdown instructions for agents; keep commands in sync with the quick start |
| `components/agent-setup.jsx`, `agent-prompt.mjs` | Copyable prompt linking to the agent instructions at the configured site URL |
| `agent-files.mjs` | Files for agents, written before each build (see [below](#files-for-agents)) |
| `release.mjs` | The current release, read from `content/changelog/_meta.js` |
| `content/guide/` | Source navigation, coding agents, and the CLI reference |
| `content/guide/telegram/` | Telegram account setup, workflows, and troubleshooting |
| `content/guide/apple/` | Apple Notes, Reminders and Voice Memos |
| `content/changelog/index.mdx` | Release overview |
| `content/changelog/v0.5.2.md` | Latest release notes |
| `content/changelog/v0.5.1.md` | Apple Reminders release notes |
| `content/changelog/v0.5.0.md` | Apple Notes release notes |
| `content/changelog/v0.4.3.md` | Telegram API layer 237 release notes |
| `content/changelog/v0.4.2.md` | v0.4.2 release notes |
| `content/changelog/v0.4.1.md` | Complete dialog list and Telegram API layer 232 release notes |
| `content/changelog/v0.4.0.md` | Whole album posts and photograph URLs without the account release notes |
| `content/changelog/v0.3.1.md` | Dashboard of the photographs and default config file release notes |
| `content/changelog/v0.3.0.md` | Permanent local photograph URLs and one Formula release notes |
| `content/changelog/v0.2.3.md` | Skill status for Codex plugins release notes |
| `content/changelog/v0.2.2.md` | User and bot cards, account-bound peer cache release notes |
| `content/changelog/v0.2.1.md` | Account status release notes |
| `content/changelog/v0.2.0.md` | Channel cards, invite previews, and agent skill release notes |
| `content/changelog/v0.1.2.md` | Message and media deduplication release notes |
| `content/changelog/v0.1.1.md` | Dialog deduplication release notes |
| `content/changelog/v0.1.0.md` | First stable release notes |
| `content/**/_meta.js` | Navigation order and labels |
| `navigation.mjs` | Release groups in the sidebar; keeps published release URLs unchanged |
| `app/globals.css` | Shared colors and type, guides, releases and the footer |
| `app/layout.jsx` | Site identity and Nextra theme |
| `app/[[...mdxPath]]/page.jsx` | Page heading, titles, structured data and social metadata |
| `public/` | Favicon, social preview (see [below](#social-preview-image)) and illustrations in `images/` |

The public origin in metadata comes from `SITE_URL` (see `site.mjs`); the Pages workflow sets it from the Pages configuration. Internal links use Next.js/Nextra and keep the configured base path.

Quick start lives at `/quick-start/`. Each data source has a folder under `content/guide/` and its own `_meta.js` for page labels and order. Register the folder in `content/guide/_meta.js` under Data sources. Keep shared pages under Using indexit. For example, `content/guide/apple/notes.mdx` appears as Apple → Notes at `/guide/apple/notes/`. When moving a page, update links throughout the site, including older changelog entries.

Changelog is a section of the same sidebar, with All releases first. `navigation.mjs` groups release pages into expandable `v0.1.x`, `v0.2.x`, and later branches, newest first. Add each release note and its label to `content/changelog/_meta.js` as before; the version group is created automatically. A prerelease note, such as `v0.3.0-rc1`, is not grouped: add it with `display: 'hidden'`, so its page exists for the GitHub release but the sidebar shows stable releases only. Keep the notes at `content/changelog/{tag}.md` so published links and the release workflow stay valid. Top-level navbar links use separate `type: 'page'` aliases; content folders use `display: 'children'` to keep the full sidebar available across guides and releases.

## Design

The home page tells one story: your life is spread over other people's clouds, and indexit brings it home. Every effect carries a part of it. Lightning takes a record out of the clouds and down to your computer, scattered records of ten apps become one day, a slice of all apps gathers for an agent, and a deleted message stays on the disk. The page ends in the warm light of a sunrise. The mark is an i whose stem is a bolt.

- The home page is dark in both themes. Guides and releases are quiet: one text color, one muted color, hairlines and blue links. Their colors are variables at the top of `app/globals.css`.
- Mona Sans sets the text, Geist Mono the commands. They come from the `@fontsource-variable` packages, so the build needs no font service.
- `components/home/storm.mjs` draws the clouds in WebGL2 and the bolts on a 2D canvas, without dependencies. It rests out of view. Without WebGL2 a gradient takes its place. Keep the strikes at least a second apart: fast flashes are unsafe for some people.
- The page reads without JavaScript. `prefers-reduced-motion` gives one still frame of the sky, the assembled day and no autoplay.
- Commands on the home page run as written with `--demo`, except Telegram, which needs an account. Check them when the CLI changes.

`components/home/data.mjs` holds the sources, the example questions and the commands. A source has one of three states: `ready`, `building` and `planned`. Move it to `ready` in the release that ships it, and name it in the note under the examples in `components/home/hero.jsx`.

## Files for agents

`agent-files.mjs` runs when Next.js loads its config and writes to `public/`: `index.md` and `index.json` beside every page, `page.schema.json`, `llms.txt`, `robots.txt`, `sitemap.xml` and `feed.xml`. Git ignores them. They come from `content/`, so edit the page and build again. A new component in a guide needs its Markdown form in `toMarkdown`. The list under “Stop and ask if” in `public/quick-start.md` also goes into `quick-start/index.json`.

Dates come from `date` in the front matter of the release notes, the day the release was published. Commit dates are not used.

## Social preview image

`public/og.png`, 1733×908, is the social preview of the home page; other pages share a link without an image (`app/[[...mdxPath]]/page.jsx`). On warm, lightly textured off-white paper, it shows the `indexit` wordmark in heavy lowercase ink with an orange dot over the i, the slogan "Your Telegram. Your data.", the monospaced line "Export conversations. Save photos. Build on your data." and the orange version label at the bottom left. On the right, a thin terminal frame holds a prompt and lines of output.

Each release patches only the changed characters of the version label, so the rest of the image stays byte-for-byte as it was: see [AGENTS.md](../AGENTS.md#2-social-preview-image), which also has the diff check. Coordinates are pixels from the top left as (x, y, width, height), right and bottom edges exclusive:

| Part | Geometry |
| --- | --- |
| Visible label | (101, 738, 133, 30) |
| Editing box | (97, 735, 141, 37) |
| Cell boundaries | x=98, 121, 144, 167, 190, 213, 236: 23 px |
| Baseline | y=768 |
| Clean background donor strip | (260, 735, 141, 37) |
| Label type | monospaced, close to Overpass Mono at about 40 px, weight 450, `#c24819` |

## Change the domain

The site is served from the custom domain `indexit.octolab.org`; `octopot.github.io/indexit/` redirects to it, keeping the path. The build bakes the domain into asset paths and metadata, and changing it in Settings → Pages triggers no rebuild. To change it:

1. Update `pages.cname` in [`.github/settings.json`](../.github/settings.json) (remove it for the default domain) and push.
2. Change Settings → Pages → Custom domain to match.
3. Rebuild: `gh workflow run cd.docs.yml -f reason="domain change"`.

The docs build stops while the two disagree, the deployment is smoke-tested, and the daily [doctor](../.github/workflows/doctor.yml) reports a stale site.

## Keep the release accurate

The CLI implementation is the source of truth: check examples against command help and tests. Closed issues provide context, not a substitute for checking the current code.

The documentation is prepared for v0.5.2. Publish the matching release archives before directing users to its download links. Lead installation instructions with Homebrew and release binaries; keep source builds as an optional contributor workflow. Lead usage examples with direct pipes into fx, jq, or fzf; avoid intermediate JSONL files. Use readable public usernames and Telegram links in commands, keeping numeric UID grammar in the reference. Archive names and supported platforms must match `.goreleaser.yml`. Do not describe planned features as shipped.

Release notes describe changes to indexit's behavior and Telegram compatibility. Keep documentation, development tools, CI/CD, and repository inventory changes out of the product changelog. A release note describes its release as published, with examples that reproduce on the built binary. Preserve historical release notes when updating the current installation instructions. How to write a note and cut a release: [AGENTS.md](../AGENTS.md#releasing).

Maintain these details near the relevant examples:

- The output flag reference explains that `-o` appends across runs; primary examples work directly with stdout.
- History/media commands ignore a message anchor as a cursor.
- Use an explicit topic UID when selecting a forum topic.
- Media failures can be recorded in the manifest even on exit code 0.
- Optional JSON fields may be absent; IDs can require 64-bit precision.

No live-account export is needed to build the docs. Check examples against command help, the UID parser, and existing Go tests; keep real account data out of examples.

`package.json` pins Zod to `4.1.12` under `nextra-theme-docs` to avoid [a validation regression](https://github.com/shuding/nextra/issues/5036). In the current dependency tree, this also covers the theme's Nextra peer dependency. Keep the exact Zod version: a caret range allows incompatible releases. When upgrading Nextra and its theme, check whether the site builds without this override. Zod before 4.6.6 has a memory exhaustion advisory (GHSA-mrhx-c7xc-m3w5); its Dependabot alert is dismissed as a tolerable risk, since only the static build validates the repository's own files, and Zod 4.6.6 still fails the build with that regression. Once a Nextra release after 4.6.1 ships [its fix](https://github.com/shuding/nextra/pull/4990), move the override to `4.6.6` or later, or drop it, and check the static export. See [Nextra’s docs theme guide](https://nextra.site/docs/docs-theme/start) for the underlying structure.

Nextra 4.6.1 pins minimatch 10 (through `ts-morph`) and KaTeX 0.16 below their advisories (GHSA-g3hv-75wg-m249, GHSA-238p-pmpm-9mq7); `overrides` in `package.json` lift them to minimatch 11 and KaTeX 0.18, and the site builds with both. `.github/self-control.md` lists every override, why it is there and when to drop it.

For `speech-rule-engine@4.1.4`, an override replaces its pinned xmldom dependency with `@xmldom/xmldom@^0.9.12` to include the security fixes while allowing later `0.9.x` patches. The lockfile records the resolved version. This override stops applying when speech-rule-engine changes version; run `npm audit` after that update and remove or revise the rule as needed.

The interactive illustrations run entirely in the browser on fictional data. They demonstrate exploration and selection, not an embedded copy of fx or fzf. The fx illustration uses literal text search and simple subsequence path matching; the native tools provide the full search syntax. No CLI commands or account connections are executed by these components.

Search is disabled: static search indexing is not configured.
