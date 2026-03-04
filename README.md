> # 🗃️ indexit
> 
> It's all indexed.

**Telegram, Apple Notes, Reminders and Voice Memos in your terminal.**

Export Telegram conversations, photos and files on macOS or Linux. On macOS, browse Apple Notes and Reminders and save selected notes or tasks as Markdown. Copy Voice Memos from your Mac library or a folder of recordings for transcription. All four sources work with the bundled skill for coding agents.

## Install

On macOS with [Homebrew](https://brew.sh/):

```sh
brew install --formula octolab/tap/indexit
indexit version
```

For Linux or a manual installation, download a [v0.5.3 release archive](https://github.com/octopot/indexit/releases/tag/v0.5.3) for your platform. Ready-to-run binaries are available for macOS and Linux on `amd64` and `arm64`; Go is not required. See the [installation steps](docs/content/quick-start.mdx#1-install-indexit), including the [official installer](https://install.octolab.org/indexit).

## Quick start

Try Apple Notes offline on either platform with fictional data.

```sh
indexit apple notes tree --demo --ids
indexit apple notes export --demo --id n2 -f markdown
indexit tui apple notes --demo
```

To browse your own notes on macOS, remove `--demo` and allow your terminal to control Notes. See [Apple Notes](docs/content/guide/apple/notes.mdx) for filters and file exports.

Try [Apple Reminders](docs/content/guide/apple/reminders.mdx) with two lists named Studio. Select the iCloud list by ID and export only its open tasks.

```sh
indexit apple reminders tree --demo -d --ids
indexit apple reminders export --demo --list studio --status open -f markdown
indexit tui apple reminders --demo
```

Try [Apple Voice Memos](docs/content/guide/apple/memos.mdx) with fictional metadata. Compare the two interviews and inspect the longer recording.

```sh
indexit apple memos list --demo --query Atlas -f tsv
indexit apple memos show --demo --id m1
indexit tui apple memos --demo
```

For Telegram, set up your API credentials and replace the example channel with your own.

```sh
brew install fx
indexit telegram auth login --qr
indexit -q telegram fetch messages --dialog @example_channel --limit 200 | fx
```

In fx, expand a message, press `/` to search its contents, or `@` to find a field. No intermediate file is needed.

- [Quick start](docs/content/quick-start.mdx) — install, sign in, and explore your first messages.
- [Explore & find](docs/content/guide/telegram/explore.mdx) — interactive fx and fzf workflows, with browser demos.
- [Channels & groups](docs/content/guide/telegram/peers.mdx) — descriptions, linked discussion groups, and invite previews.
- [Coding agents](docs/content/guide/agents.mdx) — install the bundled skill and check it after upgrades.
- [Messages](docs/content/guide/telegram/messages.mdx) — history, date windows, and exact links.
- [Topics & media](docs/content/guide/telegram/media.mdx) — bring a trip archive home.
- [Local image service](docs/content/guide/telegram/local-images.mdx) — photographs that keep showing in your notes.
- [v0.5.3 release notes](docs/content/changelog/v0.5.3.md) — explore the redesigned site and its agent guides.
- [v0.5.2 release notes](docs/content/changelog/v0.5.2.md) — copy Voice Memos for transcription.

## Development

<details>
<summary>Build from source (optional)</summary>

To work on indexit itself, clone the repository and build it with Go 1.27 or newer:

```sh
git clone https://github.com/octopot/indexit.git
cd indexit
go build -o ./bin/indexit .
./bin/indexit version
```

</details>

## Documentation site

```sh
./Taskfile docs npm ci
./Taskfile docs dev
```

See [docs/README.md](docs/README.md) for the site structure, production build, and static export.

---

<p align="center">
  <sub>indexit 🗃️</sub><br>
  <sub>MIT · Built by <a href="https://github.com/octolab">OctoLab.</a></sub>
</p>
