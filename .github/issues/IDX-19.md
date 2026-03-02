---
code: IDX-19
id: I_kwDOSVi84s8AAAABsWyMtg
databaseId: 7271648438
number: 177
url: https://github.com/octopot/indexit/issues/177
title: "apple: browse and export Apple Health"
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
createdAt: 2026-12-25T13:31:13Z
updatedAt: 2026-12-25T13:38:44Z
lastEditedAt: 2026-12-25T13:38:44Z
closedAt: null
---

# apple: browse and export Apple Health

## Motivation

I want to inspect a measurement from one device and share only the relevant metric. The exported rows must retain enough context to check their values against the iPhone export.

## PoC

```bash
$ indexit apple health list --demo --metric HeartRate --limit 1 -f tsv
$ indexit apple health show --demo --id h1 -f markdown
$ indexit apple health export --demo --metric HeartRate -o ./selected
```

The first sample is 66 count/min from Studio Watch. The output directory contains one Markdown file for heart rate.

## Acceptance criteria

- [ ] Read a large Health XML file, ZIP or extracted directory without loading the whole export into memory. Accept localized names and reject ambiguous inputs. Leave the source intact and create no persistent index.
- [ ] Show metric families, types, units, origins, counts and date ranges. Keep quantities, categories, unknown types, workouts, correlations and activity summaries with original offsets and provenance. Keep nested measurements with their parent correlation and exclude them from standalone counts. Report overlapping devices separately.
- [ ] Inspect a row by ID within the same snapshot. Filter by metric, family, search text, source, unit and inclusive start dates. Apply limits in document order. Offer JSONL for fx and ID-first TSV for fzf.
- [ ] Export to stdout or one private file per metric, including Markdown with optional YAML front matter. Refuse overwrites and clean up incomplete exports on scan failure.
- [ ] In `indexit tui apple health --demo`, search metrics, page through samples, inspect one and export a selection offline. Only the export goes to stdout. Document how to obtain the archive, select data and understand privacy limits.

## Out of scope

HealthKit sync, medical interpretation, deduplication across devices, unit conversion, cross-export identities, the personal profile, clinical documents, routes, ECG waveforms and other sidecar files.
