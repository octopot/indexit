---
code: IDX-23
id: null
databaseId: null
number: null
url: null
title: "docs: show what your data can do together"
issueType: Feature
labels: []
assignees:
  - kamilsk
milestone: null
parent: null
issueFields: {}
state: OPEN
stateReason: null
duplicateOf: null
createdAt: null
updatedAt: null
lastEditedAt: null
closedAt: null
---

# docs: show what your data can do together

## Motivation

The site opens with Telegram, while indexit already reads four sources and more will follow. A visitor should see in a minute what they gain when mail, chats, notes and health records are together on their own computer, whichever apps they use. An agent should get the same pages without parsing HTML.

## PoC

```bash
$ curl -s https://indexit.octolab.org/llms.txt
$ curl -s https://indexit.octolab.org/guide/apple/notes/index.md
```

The first command lists every page with its Markdown address. The second returns the guide as Markdown.

## Acceptance criteria

- [ ] The home page is a separate promotional page about bringing data from every app together on your own computer.
- [ ] It answers questions no single app can answer, and each part of the answer names the app it came from. A note says which sources work today.
- [ ] It shows one day assembled from ten apps, a selection handed to an agent while the rest stays private, and a saved copy that outlives a deleted message.
- [ ] Sources stand side by side. Those that work today link to their guides, Apple Health is marked as in development, and the planned ones link to a request.
- [ ] Every command on the home page runs as written with the current release and sample data, apart from Telegram, which needs an account.
- [ ] Guides and releases share the new look in light and dark themes and keep their addresses.
- [ ] Every page has a Markdown and a JSON version. The site serves `llms.txt`, a sitemap, `robots.txt` and a feed of releases.
- [ ] Text is readable without JavaScript. The page works from the keyboard and on a phone, and stays still when the system asks for reduced motion.
- [ ] The site and Hugs share a version-neutral 1200×630 social preview at `docs/public/thumb.png`.
- [ ] The scheduled Pages workflow rebuilds and checks the site, including the files for agents.

## Out of scope

The dashboard of the local service, new data sources and search across the documentation.
