# Self-hosted runner setup

The `build` workflow runs on a **self-hosted Windows runner** labeled `wg-build`. Builds are cross-compiled on your machine for Windows, Linux, and macOS.

## Prerequisites

On the build machine:

1. **Go is optional** — the workflow installs Go via `actions/setup-go`
2. **GitHub CLI** — for runner registration: [gh](https://cli.github.com/)
3. **Admin rights** — only if installing the runner as a Windows service

You need permission to register runners on `wardengate/cli` (repo admin or org runner admin).

## Quick setup (Windows)

From an elevated or normal PowerShell:

```powershell
cd C:\path\to\cli
gh auth login

# Interactive runner (good for testing)
.\scripts\setup-runner.ps1

# Or install as a service (recommended)
.\scripts\setup-runner.ps1 -InstallService
```

The script will:

1. Request a registration token from GitHub
2. Download the latest `actions-runner` for Windows x64
3. Install to `%USERPROFILE%\actions-runner-wg`
4. Register with labels: `self-hosted`, `Windows`, `X64`, `wg-build`

## Manual setup

If you prefer manual steps:

1. Open **GitHub → wardengate/cli → Settings → Actions → Runners → New self-hosted runner**
2. Follow GitHub's Windows instructions
3. When prompted for labels, add **`wg-build`** in addition to the defaults
4. Start the runner: `.\run.cmd` or install the service with `.\svc.cmd install`

### Required runner labels

The workflow expects:

```yaml
runs-on: [self-hosted, wg-build]
```

Your runner must have the `wg-build` label or jobs will stay queued.

## Verify

1. Start the runner (`.\run.cmd` or the Windows service)
2. Push a commit or run **Actions → Build → Run workflow**
3. The job should appear under your runner name in **Settings → Actions → Runners**

## Workflow behavior

| Trigger | What happens |
|---------|----------------|
| Push to `master` / PR | Build + test, upload artifacts per platform |
| Tag `v*` | Same builds + GitHub Release with binaries |
| Manual dispatch | Same as push |

Artifacts produced:

- `wg-windows-amd64.exe`
- `wg-linux-amd64`
- `wg-linux-arm64`
- `wg-darwin-amd64`
- `wg-darwin-arm64`

## Troubleshooting

**Jobs stuck on "Waiting for a runner"**

- Runner is offline — start `run.cmd` or the service
- Missing `wg-build` label — reconfigure: `.\config.cmd --labels self-hosted,Windows,X64,wg-build`

**Registration token expired**

- Tokens expire in ~1 hour. Re-run `setup-runner.ps1`

**Go test/build fails**

- Ensure outbound network access from the runner
- Check Go version in workflow (`GO_VERSION` env, currently 1.22)

## Removing the runner

```powershell
cd $env:USERPROFILE\actions-runner-wg
.\svc.cmd stop
.\svc.cmd uninstall   # if installed as service
.\config.cmd remove --token <REMOVAL_TOKEN>
```

Get a removal token from **Settings → Actions → Runners → runner → Remove**.
