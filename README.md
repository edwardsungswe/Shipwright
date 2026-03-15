# Shipwright

A container management tool built in Go, inspired by Docker. Uses [containerd](https://containerd.io/) as the container runtime.

## Requirements

- **Go 1.23+** (tested with Go 1.26)
- **Linux** with containerd installed and running
- On **macOS**: use [Colima](https://github.com/abiosoft/colima) to run a Linux VM

## Build

```bash
# Native build (for current OS)
make build

# Cross-compile for Linux (required when developing on macOS)
make linux
```

This produces two binaries in `bin/`:
- `shipwright` (or `shipwright-linux`) — the CLI
- `shipwrightd` (or `shipwrightd-linux`) — the daemon

## Quick Start

### On Linux

```bash
# Ensure containerd is running
sudo systemctl start containerd

# Start the Shipwright daemon
sudo ./bin/shipwrightd &

# Pull an image and run a container
./bin/shipwright pull alpine
./bin/shipwright run alpine echo "Hello from Shipwright!"
./bin/shipwright ps -a
./bin/shipwright rm -f <container-name>
```

### On macOS (via Colima)

Colima provides a Linux VM with containerd and automatically mounts your home directory, so your built binaries are immediately accessible inside the VM.

```bash
# Install and start Colima (one-time setup)
brew install colima
colima start

# Build for Linux
make linux

# Start the daemon inside the VM
colima ssh -- sudo $(pwd)/bin/shipwrightd-linux &

# Run commands
colima ssh -- sudo $(pwd)/bin/shipwright-linux pull alpine
colima ssh -- sudo $(pwd)/bin/shipwright-linux run alpine echo "Hello from Shipwright!"
colima ssh -- sudo $(pwd)/bin/shipwright-linux ps -a
colima ssh -- sudo $(pwd)/bin/shipwright-linux info

# Cleanup
colima ssh -- sudo $(pwd)/bin/shipwright-linux rm -f <container-name>
colima ssh -- sudo pkill -f shipwrightd
```

## CLI Reference

| Command | Description |
|---------|-------------|
| `shipwright run IMAGE [CMD]` | Create and start a container (`-d`, `--name`, `-e`, `-p`, `-v`, `-t`) |
| `shipwright create IMAGE [CMD]` | Create a container without starting it |
| `shipwright start CONTAINER` | Start a stopped container |
| `shipwright stop CONTAINER` | Stop a running container (`-t` timeout) |
| `shipwright rm CONTAINER` | Remove a container (`-f` to force) |
| `shipwright ps` | List containers (`-a` all, `-q` IDs only) |
| `shipwright inspect CONTAINER` | Display container details as JSON |
| `shipwright pull IMAGE` | Pull an image from a registry |
| `shipwright images` | List local images (`-q` IDs only) |
| `shipwright rmi IMAGE` | Remove a local image |
| `shipwright info` | Display system-wide information |
| `shipwright version` | Show version |

Use `shipwright <command> --help` for detailed flag information.

## Architecture

Shipwright follows a client-daemon architecture:

```
shipwright (CLI)  ──HTTP over Unix socket──▸  shipwrightd (daemon)  ──gRPC──▸  containerd  ──▸  runc
```

- The **CLI** sends REST API requests to the daemon over a Unix socket (`/var/run/shipwright.sock`)
- The **daemon** manages containers, images, and metadata via containerd and BoltDB
- **containerd** handles the low-level container runtime (runc), image storage, and snapshots

## Project Status

- [x] Phase 1 — Foundation: daemon, CLI, image pull, container lifecycle
- [ ] Phase 2 — Networking: bridge, veth pairs, port mapping
- [ ] Phase 3 — Usability: volumes, exec, logs
- [ ] Phase 4 — Build: Dockerfile support
- [ ] Phase 5 — Polish: restart policies, tests
