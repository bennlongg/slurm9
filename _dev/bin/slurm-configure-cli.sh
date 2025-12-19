#!/usr/bin/env bash
set -euo pipefail

CONFIG_DIR="${HOME}/.config/slurm-tui"
CONFIG_FILE="$CONFIG_DIR/config.yaml"

mkdir -p "$CONFIG_DIR"

cat > "$CONFIG_FILE" <<'YAML'
current: docker
clusters:
  - name: docker
    mode: ssh
    ssh:
      host: localhost
      user: "root"
      port: 2222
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
      jobFilterUser: "root"
      refresh:
        jobs: 2s
        nodes: 10s
        diag: 30s
YAML

echo "Wrote $CONFIG_FILE"
