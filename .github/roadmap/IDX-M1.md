---
code: IDX-M1
id: MI_kwDOSVi84s4BExLM
databaseId: 18027212
number: 1
url: https://github.com/octopot/indexit/milestone/1
title: "M1: Export Telegram chats and look up profiles"
state: OPEN
openIssueCount: 1
closedIssueCount: 8
dueOn: null
createdAt: 2026-09-23T17:27:44Z
updatedAt: 2026-12-25T13:49:58Z
closedAt: null
---

# M1: Export Telegram chats and look up profiles

Choose a Telegram chat or forum topic and keep its messages and files together. Use channel descriptions and the profile details Telegram shares with you to give the conversation context in your notes.

**What you get after upgrading**

- Connect through an MTProto proxy when your network blocks direct access. [[IDX-1]]
- Sign in by scanning a QR code when a login code fails to arrive. [[IDX-2]]
- List forum topics and export one topic’s messages as JSONL using a link that includes both the topic ID and the message ID. [[IDX-3]]
- Download media from a chat or topic and match each file to its message using the download manifest. [[IDX-4]]
- Find the discussion group linked to a channel and inspect an invitation without joining the chat. [[IDX-8]]
- Read the bio and personal channel a person shares, or the description and commands a bot provides. [[IDX-9]]
- **Planned** — Keep the author’s formatting alongside plain message text and captions so your tools can reconstruct links, emphasis and code blocks. [[IDX-10]]
- Open a channel or supergroup photograph in a note once to save it locally. The local service can then display it without Telegram. [[IDX-11]]
- Follow a link to one album item to get the available messages in order, including the caption on another item. [[IDX-12]]

**Done when** you can save a topic’s messages and media, match a file to its message and fill a channel note from its profile. From one album link you can recover the caption, identify its formatting in the export and reopen saved photographs offline.

Delivery starts with v0.1.0. Channel and group cards arrived in v0.2.0, followed by user and bot cards in v0.2.2. Local photographs arrived in v0.3.0. Whole album exports and account-independent photograph URLs shipped in v0.4.0.

## Issues

- [x] [[IDX-1]] — proxy: support MTProto proxies as a SOCKS5 replacement
- [x] [[IDX-2]] — auth: QR login as a working path when phone codes are not delivered
- [x] [[IDX-3]] — fetch: list forum topics of a dialog
- [x] [[IDX-4]] — fetch: download message media from a dialog or topic
- [x] [[IDX-8]] — fetch: describe channels, groups and invite links as peer cards
- [x] [[IDX-9]] — fetch: describe users and bots as peer cards
- [ ] [[IDX-10]] — fetch: keep the author's formatting of message text
- [x] [[IDX-11]] — service: save photographs lazily, from their URLs alone
- [x] [[IDX-12]] — fetch: give an album post whole
