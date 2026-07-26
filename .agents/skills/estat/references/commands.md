# `estat` command reference

## Contents

- Output formats and dimensions
- Exit-code handling
- Catalog search
- Verified population workflow

## Outputs

| Format | Use |
|---|---|
| `json` | Normalized structured result for agent reasoning |
| `ndjson` | Streaming or multi-page structured result |
| `csv` | User-requested tabular file |
| `table` | Short terminal preview |
| `raw` | Unmodified API JSON only when explicitly needed |

Standard output contains data. Diagnostics go to standard error.

## Dimensions

Filters and ranges support `tab`, `time`, `area`, and `cat01` through `cat15`.
Repeat `--filter` for multiple dimensions. Repeating the same dimension selects
multiple values.

```bash
estat data get TABLE_ID \
  --filter cat01=001 \
  --filter cat01=002 \
  --output json
```

## Exit codes

| Code | Meaning |
|---:|---|
| 0 | Success, including no matches |
| 2 | Invalid CLI input |
| 3 | Missing configuration or authentication failure |
| 4 | API rejected the request |
| 5 | Network or temporary server failure |
| 6 | Response compatibility or decoding failure |

Retry code 5 with a bounded backoff. Do not retry codes 2 through 4 without
changing the input or configuration. Report code 6 as a possible API
compatibility issue.

## Catalog search

Use catalog search for downloadable files or database resources:

```bash
estat catalog search \
  --word "国勢調査" \
  --type CSV \
  --limit 20 \
  --output json
```

Supported types are `XLS`, `CSV`, `PDF`, `XML`, `XLS_REP`, and `DB`.

## Verified population workflow

Search:

```bash
estat tables search \
  --word "人口" \
  --stats-code 00200502 \
  --limit 5 \
  --output json
```

Inspect table `0000010101`:

```bash
estat tables describe 0000010101 --output json
```

The metadata identifies `cat01=A1101` as total population and `area=13000` as
Tokyo. Count before retrieval:

```bash
estat data count 0000010101 \
  --filter cat01=A1101 \
  --filter area=13000 \
  --from time=2000100000 \
  --to time=2025100000 \
  --output json
```

Retrieve:

```bash
estat data get 0000010101 \
  --filter cat01=A1101 \
  --filter area=13000 \
  --from time=2000100000 \
  --to time=2025100000 \
  --page-size 100 \
  --output json
```

This example is a workflow demonstration, not permission to assume the same
codes for another table. Metadata can contain a time code even when this
indicator has no observation for that period.
