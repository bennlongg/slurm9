# slurm-tui (SSH/CLI-first)

A k9s-like terminal UI for Slurm focusing on SSH/CLI data sources.

Stack: Go + Bubble Tea; primary data via squeue/sinfo/sdiag; actions via scontrol/scancel/sbatch.

## Build

- Requirements: Go >= 1.22
- Build:

```
go build ./cmd/slurm-tui
```

## Run

- Copy or create a config file at:
  - Linux/macOS: ~/.config/slurm-tui/config.yaml

Example config:

```yaml
current: default
clusters:
  - name: default
    mode: ssh
    ssh:
      host: login.example.edu
      user: "$USER"
      port: 22
      keyPath: "~/.ssh/id_rsa"
      commandPaths:
        squeue: squeue
        sinfo: sinfo
        scontrol: scontrol
        scancel: scancel
        sbatch: sbatch
        sdiag: sdiag
    dataParserVersion: "v0.0.41"
    defaults:
      jobFilterUser: "$USER"
      refresh:
        jobs: 2s
        nodes: 10s
        diag: 30s
```

Then run:

```
./slurm-tui
```

Keys:
- q / Esc / Ctrl+C: quit

## Notes
- The app defaults to local execution if ssh.host is empty (useful on login nodes).
- For large clusters, increase refresh intervals to reduce load on slurmctld.
- Job logs:
  - The UI will read StdOut/StdErr paths from job details (next iteration will expose a log-tail pane using `tail -F`).

## Local Dev Cluster (Docker) and Test Jobs

You can spin up a local SLURM-in-Docker cluster and populate it with sample jobs:

1) Start the cluster and authorize your SSH key on the login node.
```
_dev/bin/slurm-up.sh
```

2) Write a CLI config for the Docker cluster (uses SSH to localhost:2222 as root, with job filter set to root):
```
_dev/bin/slurm-configure-cli.sh
```

3) Build and run the TUI:
```
go build ./cmd/slurm-tui && ./slurm-tui
```

4) In another terminal, submit several representative jobs (sleep, array, pending bigmem, failing, dependency):
```
bash _dev/bin/slurm-submit-test-jobs.sh
```
The script prints the submitted JobIDs and you can watch them in the TUI. You can also inspect via:
```
docker exec -it slurm-login squeue -o "%9i %9P %20j %8u %10T %10M %10l %5D %R"
```

Alternative (submit via SSH directly):
```
ssh -p 2222 root@localhost "sbatch --wrap 'hostname; sleep 60'"
```

Tear down the cluster when done:
```
_dev/bin/slurm-down.sh
```

## Lint and Typecheck

Recommended commands:
- Typecheck/build:
```
go build ./...
```
- Vet:
```
GOFLAGS="-mod=mod" go vet ./...
```
- Formatting:
```
go fmt ./...
```
- Optional (if installed): golangci-lint run

## Tests

Fixtures-based parsing tests to be added under pkg/slurmcli/testdata and pkg/slurmcli/*.test.go.
