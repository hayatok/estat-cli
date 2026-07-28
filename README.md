# estat-cli

[日本語](README.ja.md) | English

`estat` is a CLI client for Japan's [e-Stat API v3.0](https://www.e-stat.go.jp/api/api-info/e-stat-manual3-0).
It is designed for both people and autonomous agents: output is deterministic,
credentials are redacted, large downloads are bounded, and statistical special
values are preserved instead of silently converted to zero.

The current release is **v0.1.3**, a practical read-only MVP.

## Requirements

- An e-Stat account and application ID

## Installation

Download the archive for your operating system and architecture from
[GitHub Releases](https://github.com/hayatok/estat-cli/releases), extract it,
and place the `estat` executable in a directory on your `PATH`.

Release archives are provided for:

- macOS (`darwin`): Intel (`amd64`) and Apple Silicon (`arm64`)
- Linux: `amd64` and `arm64`
- Windows: `amd64`

Verify the downloaded archive against `checksums.txt` from the same release.
Go is not required to run a release binary.

## Build from source

Building from source requires Go 1.25 or newer. On macOS, the development
toolchain can be installed with:

```bash
brew bundle
```

## Build

```bash
go build -o estat ./cmd/estat
./estat version
```

Tagged releases are built and published automatically by GitHub Actions.
Maintainers can create the next release by pushing a semantic-version tag:

```bash
git tag -a v0.1.4 -m "Release v0.1.4"
git push origin v0.1.4
```

## Authentication

The recommended interactive setup is:

```bash
estat config set
estat config check
```

The ID is entered without terminal echo and saved in a mode `0600` configuration
file. For ephemeral environments, use an environment variable instead:

```bash
export ESTAT_APP_ID="your-application-id"
estat config check
```

You can also create the file shown by `estat config path` manually:

```json
{
  "app_id": "your-application-id"
}
```

Restrict the file so only your user can read it:

```bash
chmod 600 "$(estat config path)"
```

The application ID is never included in normal output or error messages.

## Usage

Search for statistical tables:

```bash
estat tables search --word "国勢調査 AND 人口"
estat tables search --word "人口" --output json
```

Inspect the dimensions and valid codes of a table:

```bash
estat tables describe TABLE_ID
estat tables describe TABLE_ID --output json
```

Count matching cells before downloading:

```bash
estat data count TABLE_ID --filter area=13000
```

Retrieve one bounded page:

```bash
estat data get TABLE_ID \
  --filter area=13000 \
  --from time=2020000000 \
  --to time=2025000000 \
  --output json
```

Follow pagination explicitly:

```bash
estat data get TABLE_ID \
  --all-pages \
  --page-size 1000 \
  --max-records 10000 \
  --output ndjson
```

Dimension flags accept `tab`, `time`, `area`, and `cat01` through `cat15`.
Repeat `--filter` to select multiple dimensions. Repeating the same dimension
joins its values with a comma.

### Worked example: Tokyo population trend

This example shows the complete discovery workflow instead of assuming that
table and dimension codes are already known.

First, search the Social and Demographic Statistics System (`00200502`) for
population tables:

```bash
estat tables search \
  --word "人口" \
  --stats-code 00200502 \
  --limit 5
```

The abbreviated result includes:

```text
TABLE ID    STATISTICS          TITLE
0000010101  社会・人口統計体系  Ａ 人口・世帯
...
```

Next, inspect that table's dimensions:

```bash
estat tables describe 0000010101 --output json
```

The metadata identifies the codes used in this example:

```text
cat01  A1101       A1101_総人口
area   13000       東京都
time   2000100000  2000年度
...
time   2025100000  2025年度
```

When `jq` is available, the population and Tokyo codes can be found directly:

```bash
estat tables describe 0000010101 --output json |
  jq '.dimensions[] |
      select(.id == "cat01" or .id == "area") |
      .values[] |
      select(.name | test("総人口|東京都"))'
```

Count the matching cells before downloading:

```bash
estat data count 0000010101 \
  --filter cat01=A1101 \
  --filter area=13000 \
  --from time=2000100000 \
  --to time=2025100000 \
  --output json
```

At the time this example was verified, the API returned 25 cells:

```json
{
  "schema_version": "1",
  "kind": "count",
  "table_id": "0000010101",
  "count": 25
}
```

Finally, retrieve the trend:

```bash
estat data get 0000010101 \
  --filter cat01=A1101 \
  --filter area=13000 \
  --from time=2000100000 \
  --to time=2025100000 \
  --page-size 100 \
  --output table
```

Abbreviated output:

```text
AREA    TIME      CAT01         VALUE     UNIT
東京都  2000年度  A1101_総人口  12064101  人
東京都  2001年度  A1101_総人口  12165000  人
...     ...       ...           ...       ...
東京都  2023年度  A1101_総人口  14086000  人
東京都  2024年度  A1101_総人口  14178000  人
```

The metadata contained an FY2025 time code, but this indicator had values only
through FY2024 when verified. Metadata availability does not necessarily mean
that every indicator has a value for that period.

To save the same result as normalized CSV:

```bash
estat data get 0000010101 \
  --filter cat01=A1101 \
  --filter area=13000 \
  --from time=2000100000 \
  --to time=2025100000 \
  --output csv > tokyo-population.csv
```

Search downloadable files and database resources:

```bash
estat catalog search --word "国勢調査" --type CSV
```

## Agent Skill

An AgentSkills-compatible skill for OpenClaw and other supported agents is
included at [`.agents/skills/estat`](.agents/skills/estat).

When this repository is the OpenClaw workspace, the skill is discovered
automatically. To copy it into another active OpenClaw workspace, run from this
repository:

```bash
openclaw skills install ./.agents/skills/estat --as estat
```

The skill checks whether the `estat` binary is available, guides the user
through installing a verified GitHub Release when needed, and follows a bounded
search, metadata inspection, count, and retrieval workflow. It never asks the
user to paste an e-Stat application ID into the conversation.

## Output contract

- `table`: terminal-oriented display
- `json`: normalized JSON with `schema_version`
- `ndjson`: a metadata record followed by data records
- `csv`: normalized long-form CSV
- `raw`: the unmodified JSON body returned by e-Stat

Standard output contains data only. Diagnostics are written to standard error.
An empty search is a successful result.

Exit codes:

| Code | Meaning |
|---:|---|
| 0 | Success, including no matching data |
| 2 | Invalid CLI input |
| 3 | Missing configuration or authentication failure |
| 4 | API rejected the request |
| 5 | Network or temporary server failure |
| 6 | Response compatibility or decoding failure |

## Safety defaults

- One page is fetched unless `--all-pages` is specified.
- The default page size is 1,000 records.
- Multi-page downloads stop at 10,000 records unless `--max-records` changes it.
- `replaceSpChar=0` is always sent so missing and suppressed values are retained.
- Mutable dataset APIs and batch POST operations are intentionally excluded from
  the first release.

## Development

```bash
go test ./...
go vet ./...
```

Tests use mock HTTP transports and fixtures and do not require an application
ID. After configuring an ID with `estat config set`, run the opt-in live
contract test with:

```bash
ESTAT_LIVE_TEST=1 go test -run TestLiveAPIContract -v ./internal/estatapi
```

## Credit

This service uses the API function of the Portal Site of Official Statistics of
Japan (e-Stat), but the contents of this service are not guaranteed by the
Japanese government.

公式指定文:

> このサービスは、政府統計総合窓口(e-Stat)のAPI機能を使用していますが、サービスの内容は国によって保証されたものではありません。
