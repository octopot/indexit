---
code: IDX-M1
id: MI_kwDOSVi84s4BExLM
databaseId: 18027212
number: 1
url: https://github.com/octopot/indexit/milestone/1
title: "M1: Export Telegram chats and look up profiles"
state: OPEN
openIssueCount: 0
closedIssueCount: 6
dueOn: null
createdAt: 2026-09-23T17:27:44Z
updatedAt: 2026-12-25T13:38:52Z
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

**Done when** you can save the messages and media from one topic, match a downloaded file to its message and fill a channel note from its profile.

Delivery starts with v0.1.0. Channel and group cards arrived in v0.2.0, followed by user and bot cards in v0.2.2.

## Issues

- [x] [[IDX-1]] — proxy: support MTProto proxies as a SOCKS5 replacement
- [x] [[IDX-2]] — auth: QR login as a working path when phone codes are not delivered
- [x] [[IDX-3]] — fetch: list forum topics of a dialog
- [x] [[IDX-4]] — fetch: download message media from a dialog or topic
- [x] [[IDX-8]] — fetch: describe channels, groups and invite links as peer cards
- [x] [[IDX-9]] — fetch: describe users and bots as peer cards
