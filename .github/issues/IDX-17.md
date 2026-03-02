---
code: IDX-17
id: I_kwDOSVi84s8AAAABsWyDdQ
databaseId: 7271646069
number: 175
url: https://github.com/octopot/indexit/issues/175
title: "apple: browse and export Reminders"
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
createdAt: 2026-12-25T13:31:04Z
updatedAt: 2026-12-25T13:38:39Z
lastEditedAt: 2026-12-25T13:38:39Z
closedAt: null
---

# apple: browse and export Reminders

## Motivation

When I plan my day, I want the open tasks from one list with their notes. A reminder alert can arrive hours before a deadline, so I need to tell the two times apart.

## PoC

```bash
$ indexit apple reminders tree --demo -d --ids
$ indexit apple reminders list --demo --list studio --status open -f tsv
$ indexit apple reminders export --demo --list studio --status open -f markdown
```

Both accounts have a Studio list. Selecting its iCloud ID returns Print the atlas and Check captions. The completed reminder Send proof stays out of the export.

## Acceptance criteria

- [ ] Read Reminders on macOS through Automation without edits. Show accounts, empty lists and the list and reminder parent links the app exposes. Distinguish duplicate names by ID.
- [ ] Include completed and undated items by default. Filter by account, list, ID, title, completion, due date, flag and priority. Preserve date-only deadlines and keep alerts separate.
- [ ] Show a reminder and its notes by ID. Offer JSONL for fx and ID-first TSV for fzf.
- [ ] Export full records to stdout or new individual files, including Markdown with optional YAML front matter. Never overwrite existing files.
- [ ] In `indexit tui apple reminders --demo`, search, inspect, mark and export reminders offline. Only the export goes to stdout.
- [ ] Explain access, date precision, export fields and hierarchy limits in the guide.

## Out of scope

Private databases, inferred parent links, writes, background sync, Smart List rules, sections, attachment downloads, tags, assignments and recurrence rules.
