---
name: estat
description: Use the estat CLI to discover, inspect, count, retrieve, and explain official Japanese statistics from e-Stat. Use when a user asks for Japanese government statistics, population or economic time series, e-Stat table discovery, metadata or classification-code lookup, bounded JSON or CSV downloads, or help installing and configuring estat.
---

# e-Stat CLI

Use `estat` as the deterministic interface to Japan's e-Stat API. Follow the
discovery workflow instead of guessing table IDs or classification codes.

## Safety rules

- Never ask the user to paste an e-Stat application ID into chat, a prompt, or a
  command argument. Have the user enter it locally with `estat config set`.
- Never print configuration files or environment variables that may contain the
  application ID.
- Prefer normalized `json` output for agent reasoning. Use `csv` when the user
  requests a file and `table` only for concise human-facing previews.
- Inspect table metadata before constructing filters. Treat dimension codes as
  table-specific.
- Count matching cells before retrieval.
- Fetch one bounded page by default. Use `--all-pages` only when the task needs
  it, and always set an explicit `--max-records`.
- Preserve missing, suppressed, and other special statistical values. Never
  silently interpret them as zero.
- Distinguish a time code present in metadata from an observation actually
  present in the data.

## 1. Check installation

Run:

```bash
command -v estat
```

If it is found, run `estat version` and continue.

If it is not found, read [references/installation.md](references/installation.md)
and guide the user through the appropriate installation. Do not download,
install, modify `PATH`, or remove macOS quarantine attributes without the
user's approval. Resume only after `estat version` succeeds.

When running inside an OpenClaw sandbox, verify that `estat` exists inside the
sandbox as well as on the host.

## 2. Check authentication

Run:

```bash
estat config check --output json
```

If configuration is missing or authentication fails, ask the user to run these
commands in their own terminal:

```bash
estat config set
estat config check
```

Explain that `online: true` means the stored credential was accepted by a live
e-Stat API request. Do not perform interactive credential entry on the user's
behalf.

## 3. Discover the statistical table

Search using terms from the user's request:

```bash
estat tables search --word "SEARCH_EXPRESSION" --limit 20 --output json
```

Use `AND`, `OR`, and `NOT` when useful. Add `--stats-code`, `--field`,
`--survey-years`, or other filters only when supported by the request.

Evaluate titles, survey names, coverage, and update dates. Do not choose solely
because a title contains one matching word. If multiple tables remain
plausible and the choice materially changes the answer, show the short list and
ask the user to choose.

If the user provides a table ID, skip search only when that table is clearly
intended, but still inspect its metadata.

## 4. Inspect dimensions and codes

Run:

```bash
estat tables describe TABLE_ID --output json
```

Locate exact codes for `tab`, `area`, `time`, and `cat01` through `cat15`.
Match both the code and label to the user's intent. Never reuse a category code
from another table without confirming it in this metadata.

## 5. Count before retrieving

Build the narrowest applicable selector, then run:

```bash
estat data count TABLE_ID \
  --filter area=AREA_CODE \
  --filter cat01=CATEGORY_CODE \
  --from time=START_CODE \
  --to time=END_CODE \
  --output json
```

Omit dimensions that do not exist in the selected table. If the result is much
larger than the task requires, refine the filters before downloading.

## 6. Retrieve bounded data

For normal analysis, retrieve normalized JSON:

```bash
estat data get TABLE_ID \
  --filter area=AREA_CODE \
  --filter cat01=CATEGORY_CODE \
  --from time=START_CODE \
  --to time=END_CODE \
  --page-size 1000 \
  --output json
```

For a justified multi-page request, use:

```bash
estat data get TABLE_ID \
  --filter area=AREA_CODE \
  --all-pages \
  --page-size 1000 \
  --max-records 10000 \
  --output ndjson
```

Choose a lower `--max-records` whenever possible. If output reports
`truncated: true`, explain the limit rather than presenting the result as
complete.

Read [references/commands.md](references/commands.md) for output contracts,
exit codes, catalog search, and a verified end-to-end example.

## 7. Present the result

Include:

- the statistical table ID and title;
- the selected area, category, and time range with labels where available;
- the observation values and units;
- missing, suppressed, truncated, provisional, or coverage caveats;
- the retrieval date when reproducibility matters.

When the result will be republished, include the e-Stat credit:

> このサービスは、政府統計総合窓口(e-Stat)のAPI機能を使用していますが、サービスの内容は国によって保証されたものではありません。

Do not imply that e-Stat or the Japanese government endorses the analysis.
