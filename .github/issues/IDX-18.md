---
code: IDX-18
id: I_kwDOSVi84s8AAAABsWyIJg
databaseId: 7271647270
number: 176
url: https://github.com/octopot/indexit/issues/176
title: "apple: browse and export Voice Memos"
issueType: Feature
labels: []
assignees:
  - kamilsk
milestone: "[[IDX-M2]]"
parent: null
issueFields: {}
state: CLOSED
stateReason: COMPLETED
duplicateOf: null
createdAt: 2026-12-25T13:31:08Z
updatedAt: 2026-12-25T18:02:08Z
lastEditedAt: 2026-12-25T18:02:00Z
closedAt: 2026-12-25T18:02:08Z
---

# apple: browse and export Voice Memos

## Motivation

I want to send one interview to MacWhisper and keep a note identifying the recording. When two interviews share a title, I need the date, duration and ID to choose the right one.

## PoC

```bash
$ indexit apple memos list --demo --query Atlas -f tsv
$ indexit apple memos show --demo --id m1
```

The two interviews have different IDs. The first lasts 8 minutes and 12.5 seconds. To try an audio export, put one playable M4A in a fresh `recordings` folder using Finder, then run these commands in its parent directory.

```bash
$ indexit apple memos export --source ./recordings --with-audio -o ./snapshot
$ indexit apple memos export --source ./recordings --availability local -f audio -o ./queue
```

The snapshot contains the audio and a Markdown note linking to it. The transcription queue receives just the complete M4A.

## Acceptance criteria

- [x] Read a supported Mac library as one consistent, read-only snapshot including recently committed changes still in the write-ahead log. Show empty folders and unfiled recordings. Exclude evicted entries and orphan audio. Explain permission and unsupported library errors.
- [x] Read nested Finder exports. Show IDs, titles, folders, audio format, local availability and known dates, durations and sizes. Distinguish file dates from recording dates.
- [x] Show a tree with a depth limit, folders-only mode and IDs. Offer JSONL for fx and ID-first TSV for fzf. Filter by folder, ID, title, recording days, availability, extension and limit. Keep metadata for missing audio.
- [x] Export metadata to stdout or new files, including Markdown with optional YAML front matter. Copy audio byte for byte, alone or with a linked note and checksum. Never overwrite files or expose a partial recording to the queue. Streaming audio to stdout requires one explicit ID.
- [x] In `indexit tui apple memos --demo`, browse folders, change views, inspect details, search, mark and export metadata offline. Only the export goes to stdout.
- [x] Document library access, Finder fallback, fx and fzf selection, and handoff to MacWhisper. Explain when cached audio can differ from the version shared by the app.

## Out of scope

Inferring Smart Folder membership, downloading from iCloud, recovering deleted files, rendering edits or layers, extracting transcripts and running transcription services.
