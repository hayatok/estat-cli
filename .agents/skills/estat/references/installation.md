# Installing `estat`

Use this guide only when `command -v estat` fails. Prefer a prebuilt GitHub
Release so the user does not need Go.

## Contents

- Select and verify the asset
- Install on macOS, Linux, or Windows
- Use the Go build fallback
- Configure e-Stat access

## Select the asset

Open:

<https://github.com/hayatok/estat-cli/releases/latest>

Choose the archive matching the environment:

| Environment | Asset suffix |
|---|---|
| macOS Apple Silicon | `darwin_arm64.tar.gz` |
| macOS Intel | `darwin_amd64.tar.gz` |
| Linux x86-64 | `linux_amd64.tar.gz` |
| Linux ARM64 | `linux_arm64.tar.gz` |
| Windows x86-64 | `windows_amd64.zip` |

Use `uname -s` and `uname -m` on macOS or Linux if the architecture is
uncertain. Do not guess.

Download `checksums.txt` from the same Release. Compare the archive's SHA-256
with its matching line before executing the binary.

macOS:

```bash
shasum -a 256 DOWNLOADED_ARCHIVE
grep 'DOWNLOADED_ARCHIVE' checksums.txt
```

Linux:

```bash
sha256sum DOWNLOADED_ARCHIVE
grep 'DOWNLOADED_ARCHIVE' checksums.txt
```

On Windows, use:

```powershell
Get-FileHash .\DOWNLOADED_ARCHIVE -Algorithm SHA256
Select-String -Path .\checksums.txt -Pattern "DOWNLOADED_ARCHIVE"
```

Require the two hashes to match.

## Install on macOS or Linux

Extract the archive:

```bash
tar -xzf DOWNLOADED_ARCHIVE
```

Install it into a user-owned directory:

```bash
mkdir -p "$HOME/.local/bin"
install -m 0755 estat "$HOME/.local/bin/estat"
```

If needed, instruct the user to add `$HOME/.local/bin` to `PATH` using the
startup file appropriate to their shell, then start a new shell.

The current macOS binary is not Apple-notarized. If Gatekeeper blocks it, first
confirm the checksum and Release source. Only with the user's approval, remove
the quarantine attribute:

```bash
xattr -d com.apple.quarantine "$HOME/.local/bin/estat"
```

## Install on Windows

Expand the ZIP, move `estat.exe` into a user-owned directory such as
`$env:LOCALAPPDATA\Programs\estat`, and add that directory to the user's `PATH`.
Do not change the system-wide `PATH` unless the user explicitly requests it.

## Build fallback

When the platform has no prebuilt asset and Go 1.25 or newer is already
installed, offer:

```bash
go install github.com/hayatok/estat-cli/cmd/estat@latest
```

Prefer the Release binary on supported platforms.

## Configure access

After installation, verify:

```bash
estat version
```

Then have the user configure the application ID interactively:

```bash
estat config set
estat config check
```

Never ask the user to send the application ID through chat.
