---
code: IDX-P1
id: null
fullDatabaseId: null
number: null
url: null
owner:
  id: null
  login: "octopot"
  type: Organization
title: "Data sources"
shortDescription: "Browse and export Telegram and Apple data for notes and processing pipelines."
public: true
closed: false
createdAt: null
updatedAt: null
closedAt: null
---

# Data sources

Browse your data and pass selected records to another tool. Each milestone covers a source and the workflows it supports.

- [[IDX-M1]] — Export Telegram chats and look up profiles
- [[IDX-M2]] — Choose what to export from your Apple apps

**Telegram references**

- [[Telegram fetcher, PoC implementation plan]]
- Spec-compliance audits: `.github/reports/`
- Code-review iterations: `.github/reviews/`

## Backlog

> Useful, but not picked for the near work yet.
>
> state: OPEN

- [ ] [[IDX-13]] — service: keep photographs of posts from other platforms

## Todo

> The next agreed set of tasks.
>
> state: OPEN

- [ ] [[IDX-10]] — fetch: keep the author's formatting of message text
- [ ] [[IDX-14]] — vault: index notes by filters and serve the index
- [ ] [[IDX-19]] — apple: browse and export Apple Health

## In progress

> Work is going on right now.
>
> state: OPEN

- [ ] [[IDX-21]] — ci: align workflow and tool checks with Typical Go
- [ ] [[IDX-23]] — docs: show what your data can do together

## Idle

> Work has started but is deliberately paused or blocked.
>
> state: OPEN

- [ ] [[IDX-6]] — ci/cd: keep one bounded release build cache on the default branch

## Done

> Delivered and checked.
>
> state: CLOSED · stateReason: COMPLETED, DUPLICATE

- [x] [[IDX-1]] — proxy: support MTProto proxies as a SOCKS5 replacement
- [x] [[IDX-2]] — auth: QR login as a working path when phone codes are not delivered
- [x] [[IDX-3]] — fetch: list forum topics of a dialog
- [x] [[IDX-4]] — fetch: download message media from a dialog or topic
- [x] [[IDX-5]] — ci/cd: restore HTTPS and Go module discovery for go.octolab.org
- [x] [[IDX-7]] — ci/cd: sign the Cask commits in the Homebrew tap
- [x] [[IDX-8]] — fetch: describe channels, groups and invite links as peer cards
- [x] [[IDX-9]] — fetch: describe users and bots as peer cards
- [x] [[IDX-11]] — service: save photographs lazily, from their URLs alone
- [x] [[IDX-12]] — fetch: give an album post whole
- [x] [[IDX-15]] — test: make the dashboard and stats tests independent of the clock and the disk
- [x] [[IDX-16]] — apple: browse and export Notes
- [x] [[IDX-17]] — apple: browse and export Reminders
- [x] [[IDX-18]] — apple: browse and export Voice Memos

## Won't do

> Dropped as no longer relevant or contrary to the product.
>
> state: CLOSED · stateReason: NOT_PLANNED, DUPLICATE
