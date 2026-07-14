# LazyVBox

LazyVBox is a Linux terminal UI for viewing and managing local VirtualBox machines through the official `VBoxManage` command.

```text
LazyVBox                         VirtualBox 7.x                    3 VMs
Virtual Machines                  Details
● PlusStorage       Running       Name: PlusStorage
○ Kali Linux        Powered Off   State: Running
Ⅱ Windows Server    Paused        CPUs: 4
◆ Ubuntu Lab        Saved         RAM: 8192 MB

s Start  a ACPI  x PowerOff  r Reset  p Pause  u Resume  / Search  ? Help  q Quit
```

## Install

Recommended Linux install. This downloads a release binary, verifies SHA-256 checksums, and does not require Go:

```bash
curl -fsSL https://raw.githubusercontent.com/Eduardo-Aguilar-21/lazyvbox/main/scripts/install.sh | bash
```

Then run:

```bash
lazyvbox
```

Install a specific version:

```bash
curl -fsSL https://raw.githubusercontent.com/Eduardo-Aguilar-21/lazyvbox/main/scripts/install.sh | VERSION=v0.1.0 bash
```

Install to a custom directory:

```bash
curl -fsSL https://raw.githubusercontent.com/Eduardo-Aguilar-21/lazyvbox/main/scripts/install.sh | INSTALL_DIR="$HOME/bin" bash
```

### Install With Go

```bash
go install github.com/Eduardo-Aguilar-21/lazyvbox/cmd/lazyvbox@latest
```

Make sure Go's binary directory, usually `$(go env GOPATH)/bin`, is in `PATH`.

### Install From Source

```bash
git clone https://github.com/Eduardo-Aguilar-21/lazyvbox
cd lazyvbox
./scripts/install-from-source.sh
```

Use a custom prefix:

```bash
PREFIX="$HOME/.local" ./scripts/install-from-source.sh
```

### Manual Binaries

Download `lazyvbox-linux-amd64` or `lazyvbox-linux-arm64` plus `checksums.txt` from GitHub Releases, then verify and install:

```bash
sha256sum -c checksums.txt
install -m 0755 lazyvbox-linux-amd64 "$HOME/.local/bin/lazyvbox"
```

## Runtime Requirements

LazyVBox does not require Go at runtime. It requires Linux, VirtualBox 7, `VBoxManage` available in `PATH` or via `--vboxmanage`, and the same user account that owns the VirtualBox machines. LazyVBox does not use `sudo` internally.

## Usage

```bash
lazyvbox
lazyvbox --help
lazyvbox --version
lazyvbox --refresh 5s
lazyvbox --timeout 20s
lazyvbox --vboxmanage /usr/bin/VBoxManage
lazyvbox --ascii
lazyvbox --no-color
lazyvbox --debug
```

If `VBoxManage` is not found, LazyVBox exits with installation guidance.

## Keyboard

| Key | Action |
| --- | --- |
| `↑` / `k` | Previous VM |
| `↓` / `j` | Next VM |
| `g` / `G` | First / last VM |
| `Enter` | Toggle detail focus |
| `s` | Start VM headless |
| `a` | Request ACPI shutdown |
| `x` | Force power off |
| `r` | Reset |
| `p` | Pause |
| `u` | Resume |
| `v` | Save state |
| `R` | Refresh now |
| `/` | Search |
| `Esc` | Close dialog/search/help |
| `?` | Help |
| `q` | Quit |
| `Ctrl+C` | Quit immediately |

## Features

- Lists VMs registered for the current user.
- Uses VM UUIDs for all operations.
- Shows state, CPU, RAM, OS type, config path, groups, firmware, accessibility and errors.
- Supports start, ACPI shutdown, force power off, reset, pause, resume and save state.
- Reusable confirmation dialogs for dangerous actions.
- Async refresh every 3 seconds by default.
- Search by name, UUID, OS, state and group.
- Supports `--ascii`, `--no-color`, `NO_COLOR`, and `--debug`.

## Warnings

Running as root is usually not useful because VirtualBox machines are registered per user. Run LazyVBox as the same user that owns the VMs.

`poweroff` immediately stops the VM and can corrupt filesystems or lose data. `reset` is similar to pressing a physical reset button. LazyVBox requires `y` to confirm these actions; Enter does not confirm them.

## Uninstall

```bash
rm "$HOME/.local/bin/lazyvbox"
```

If installed as root or to a custom directory, remove the corresponding `lazyvbox` binary.

## Architecture

- `cmd/lazyvbox`: CLI entrypoint.
- `internal/version`: build metadata injected by `ldflags`.
- `internal/config`: runtime configuration.
- `internal/app`: application wiring, root warning and debug logger.
- `internal/virtualbox`: `VBoxManage` client, parsers, state model, errors and fake client.
- `internal/tui`: Bubble Tea model, async commands, view, dialogs, help and notifications.
- `testdata`: parser fixtures.

## Development

```bash
go mod download
make fmt
make check
make dist
make checksums
```

Unit tests do not require VirtualBox to be installed.

## Roadmap

### 0.2

- Snapshots.
- Storage information.
- Network adapters.
- IP addresses through Guest Additions.
- GUI start mode.
- Autostart.
- Favorites.

### 0.3

- VM creation and cloning.
- Disk management.
- ISO management.
- Host-only network management.
- Group administration.

### Future

- Remote administration through SSH.
- Experimental Windows support.
- Experimental macOS support.
- Plugins.
- OVF/OVA import and export.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## Security

See [SECURITY.md](SECURITY.md).

## License

MIT. See [LICENSE](LICENSE).
