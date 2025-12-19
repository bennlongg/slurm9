#!/usr/bin/env bash
set -euo pipefail

# Bring up local Slurm-in-Docker and authorize your SSH key on the login node.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
COMPOSE_FILE="$ROOT_DIR/docker/docker-compose.yml"

if ! command -v docker >/dev/null 2>&1; then
  echo "docker not found in PATH" >&2
  exit 1
fi

# Build login image and start the cluster
DOCKER_BUILDKIT=1 docker compose -f "$COMPOSE_FILE" build login
DOCKER_BUILDKIT=1 docker compose -f "$COMPOSE_FILE" up -d

echo "Waiting for slurmctld and login to become healthy..."
# Wait for healthchecks
for svc in slurmctld slurm-login; do
  for i in {1..60}; do
    status=$(docker inspect --format='{{json .State.Health.Status}}' "$svc" 2>/dev/null || echo '"starting"') || true
    if [[ $status == '"healthy"' ]]; then
      echo "$svc is healthy"
      break
    fi
    sleep 2
  done
 done

# Authorize local SSH public key for root on login node
PUBKEY_FILE="${HOME}/.ssh/id_rsa.pub"
if [[ ! -f "$PUBKEY_FILE" ]]; then
  echo "No SSH public key found at $PUBKEY_FILE. Generate one with: ssh-keygen -t rsa -b 4096 -f ~/.ssh/id_rsa" >&2
  exit 1
fi

echo "Installing your SSH public key into login node (root)..."
KEY_CONTENT=$(cat "$PUBKEY_FILE")
docker exec -i slurm-login /bin/bash -lc "mkdir -p /root/.ssh && chmod 700 /root/.ssh && touch /root/.ssh/authorized_keys && chmod 600 /root/.ssh/authorized_keys && grep -qxF '$KEY_CONTENT' /root/.ssh/authorized_keys || echo '$KEY_CONTENT' >> /root/.ssh/authorized_keys"

echo "Cluster up. SSH to login with: ssh -p 2222 root@localhost"
