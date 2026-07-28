# Changelog

All notable changes to this project will be documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and the project uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.3] - 2026-07-28

### Fixed

- Validate one-based start positions and documented search enum ranges before
  making API requests.
- Reject malformed pagination, status, table-count, and data payload types
  instead of silently treating them as empty or zero.
- Enforce `--max-records` even when an API response contains more records than
  requested, and mark the result as truncated.

## [0.1.2] - 2026-07-28

### Added

- AgentSkills-compatible `estat` skill for OpenClaw and other supported agents.
- Guided CLI installation, secure authentication setup, and bounded statistical
  data discovery and retrieval workflows for agents.

### Fixed

- Treat e-Stat's empty-string pagination metadata as an empty result page
  instead of failing to decode zero-result table searches.

## [0.1.1] - 2026-07-27

### Added

- Automated test workflows for pushes and pull requests.
- Automated cross-platform binary publishing to GitHub Releases for version tags.
- MIT License.

## [0.1.0] - 2026-07-27

### Added

- Statistical table search with year, field, organization, area, and update filters.
- Metadata inspection for table dimensions and classification codes.
- Statistical cell counting before retrieval.
- Normalized statistical data retrieval with dimension names and codes.
- Safe `NEXT_KEY` pagination with explicit record limits.
- Table, JSON, NDJSON, normalized CSV, and raw JSON output.
- Data catalog search for files and database resources.
- Preservation of missing, suppressed, and other non-numeric statistical values.
- Secure application ID storage and connectivity checks.
- Stable exit-code classifications for agents and shell scripts.
- English and Japanese documentation with a verified Tokyo population example.
- Unit, integration, race, and opt-in live API contract tests.
