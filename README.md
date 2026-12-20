# epoch

[![CI](https://github.com/Custard-dev/epoch/actions/workflows/ci.yml/badge.svg)](https://github.com/Custard-dev/epoch/actions/workflows/ci.yml)

Convert between Unix timestamps (`s` / `ms` / `us` / `ns`) and datetime strings from PowerShell or any terminal.
Built with only the Go standard library so I stop opening a browser just to read epoch timestamps in logs.

## Install

```powershell
go install github.com/Custard-dev/epoch@latest
```

Prebuilt binaries are on [Releases](https://github.com/Custard-dev/epoch/releases).

Or build from source:

```powershell
git clone https://github.com/Custard-dev/epoch.git
cd epoch
go build .
```

## Usage

```powershell
# Current time
epoch

# Unix timestamp (auto-detects s / ms / us / ns)
epoch 1734580000
epoch 1734580000.123
epoch 1734580000123

# Datetime to Unix timestamp
epoch "2024-12-19 12:46:40"
epoch 2024-12-19T03:46:40Z

# Piped input
"1734580000" | epoch

# Flags
epoch -ms 2024-12-19T03:46:40Z
epoch -utc 1734580000
epoch -tz America/New_York 1734580000
epoch -diff 1734580000 1734588130
epoch -json 1734580000
epoch -version
```

Flags:

- `-ms`: print Unix time in milliseconds (`unix_ms=...`)
- `-utc`: format datetime output in UTC
- `-tz <iana>`: format datetime output in an IANA timezone (e.g. `Asia/Tokyo`, `America/New_York`)
- `-diff`: print the duration between two timestamps (`to - from`)
- `-json`: print output as a JSON array (or object with `-diff`)
- `-version`: print version

## Test

```powershell
go test ./...
```

## License

[MIT](LICENSE)
