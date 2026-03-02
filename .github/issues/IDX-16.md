---
code: IDX-16
id: I_kwDOSVi84s8AAAABsWx-ug
databaseId: 7271644858
number: 174
url: https://github.com/octopot/indexit/issues/174
title: "apple: browse and export Notes"
issueType: Feature
labels: []
assignees:
  - kamilsk
milestone: "[[IDX-M2]]"
parent: null
issueFields: {}
state: OPEN
stateReason: null
duplicateOf: null
createdAt: 2026-12-25T13:31:00Z
updatedAt: 2026-12-25T13:38:36Z
lastEditedAt: 2026-12-25T13:38:36Z
closedAt: null
---

# apple: browse and export Notes

## Motivation

Two notes can share a title across accounts. I want to find the right one by its folder, read it and take it into my Markdown vault with its dates and source intact.

## PoC

```bash
$ indexit apple notes tree --demo -d -L 2
$ indexit apple notes list --demo --query Beacon -f tsv
$ indexit apple notes export --demo --id n2 -f markdown
```

The list shows two notes called Beacon. The export contains only the note from Studio/Field notes, with its ID and dates in the front matter.

## Acceptance criteria

- [ ] On macOS, read Notes through Automation without editing the library. Show accounts, nested and empty folders and note IDs. Explain how to grant access if denied.
- [ ] Filter by account, folder subtree, title and exact ID. Offer a text tree, JSONL for fx and ID-first TSV for fzf. Listing reads metadata only.
- [ ] Fetch bodies on demand. Export JSONL, plain text, HTML or Markdown to stdout or new files. Optional YAML front matter retains the ID, account, folder, title and creation and modification dates. Never overwrite an existing file.
- [ ] In `indexit tui apple notes --demo`, navigate folders, search by title, open a note, mark a selection and export it. Quitting without export leaves stdout empty.
- [ ] A protected note exposes neither title nor body. JSONL keeps its ID and locked status. Other document formats skip it. The offline demo includes a protected note.

## Out of scope

Editing notes, unlocking them, reading private databases, downloading attachments, reproducing every formatting detail and continuous sync.
