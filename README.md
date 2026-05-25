# wg — WardenGate CLI

Command-line client for [WardenGate](https://github.com/wardengate) / JumpServer. List assets and launch SSH sessions from the terminal, using the same connection-token flow as the desktop app.

## Install

```bash
cd cli
go install ./cmd/wg
```

Or build a local binary:

```bash
make build
./bin/wg --help
```

## Quick start

```bash
# Log in (password is prompted if omitted)
wg login --site https://jump.example.com --username admin

# Log in via browser OAuth
wg login --site https://jump.example.com --sso

# Check session
wg status

# List accessible assets
wg list
wg list --search prod

# Connect (launches PuTTY on Windows, or JumpServerClient if installed)
wg connect prod-web-01
wg connect prod-web-01 --account root --protocol ssh

# Print jms:// URL without launching
wg connect prod-web-01 --dry-run

# Log out
wg logout
```

## Configuration

Credentials are stored in:

| OS | Path |
|----|------|
| Linux/macOS | `~/.config/wardengate/config.yaml` |
| Windows | `%APPDATA%\wardengate\config.yaml` |

Example:

```yaml
site: https://jump.example.com
token: <bearer-token>
username: admin
org_id: <uuid>
org_name: Default
launcher: C:\Path\To\JumpServerClient.exe
insecure: false
```

## Terminal launcher

`wg connect` follows the same path as the desktop app:

1. `POST /api/v1/authentication/connection-token/`
2. `GET /api/v1/authentication/connection-token/{id}/client-url/` → `jms://...`
3. Launch terminal via (in order):
   - `--launcher` flag or `launcher` in config
   - `WG_LAUNCHER` environment variable
   - `JumpServerClient` on PATH or in the WardenGate install dir
   - PuTTY on Windows (fallback)
   - Manual SSH instructions on Linux/macOS

For the best experience on Windows, install the [WardenGate desktop client](https://github.com/wardengate/client) and set:

```bash
wg connect my-server --launcher "C:\Users\you\AppData\Local\Programs\WardenGate\resources\bin\windows\JumpServerClient.exe"
```

Or add `launcher` to your config file.

## Commands

| Command | Description |
|---------|-------------|
| `wg login` | Authenticate and save credentials |
| `wg logout` | Clear saved credentials |
| `wg status` | Show current user and org |
| `wg list` | List permitted assets |
| `wg connect` | Request token and open a session |

## Development

```bash
make tidy
make test
make build
make build-all   # cross-compile all platforms into dist/
```

## CI / self-hosted runner

Builds run on a **self-hosted Windows runner** via GitHub Actions. See [docs/RUNNER.md](docs/RUNNER.md) for setup.

Quick start on your build machine:

```powershell
gh auth login
.\scripts\setup-runner.ps1 -InstallService
```

The workflow cross-compiles `wg` for Windows, Linux, and macOS on every push/PR. Tag `v*` releases publish binaries to GitHub Releases.

## License

GPL-3.0 — derived from JumpServer ecosystem components.
