#!/usr/bin/env bash
set -euo pipefail

# Submit a handful of representative SLURM jobs into the local Docker cluster.
# Requires the dev cluster from _dev/docker to be running (see _dev/bin/slurm-up.sh).

login_container=${LOGIN_CONTAINER:-slurm-login}

# Optional: --container NAME to override
if [[ "${1:-}" == "--container" && -n "${2:-}" ]]; then
  login_container="$2"
  shift 2
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "docker not found in PATH" >&2
  exit 1
fi

# Resolve and verify container state; wait briefly if needed
if ! docker inspect "$login_container" >/dev/null 2>&1; then
  echo "Container $login_container not found. Start the cluster with _dev/bin/slurm-up.sh" >&2
  echo "Existing containers:" >&2
  docker ps -a --format 'table {{.Names}}\t{{.Status}}\t{{.ID}}' >&2 || true
  exit 1
fi

status="unknown"
for i in {1..30}; do
  status=$(docker inspect -f '{{.State.Status}}' "$login_container" 2>/dev/null || echo "unknown")
  if [[ "$status" == "running" ]]; then
    break
  fi
  sleep 1
done

if [[ "$status" != "running" ]]; then
  echo "Container $login_container is not running (status=$status)." >&2
  docker ps -a --filter "name=$login_container" --format 'table {{.Names}}\t{{.Status}}\t{{.ID}}' >&2 || true
  echo "Recent logs:" >&2
  docker logs --tail 50 "$login_container" >&2 || true
  exit 1
fi

exec_login() {
  docker exec -i "$login_container" /bin/bash -lc "$*"
}

# Ensure MUNGE is up to allow sbatch auth from login
exec_login 'test -S /var/run/munge/munge.socket.2 || { mkdir -p /var/run/munge; chown -R munge:munge /var/run/munge /etc/munge || true; (gosu munge /usr/sbin/munged || /usr/sbin/munged) >/dev/null 2>&1 & sleep 1; }'

# Prepare job dir inside shared /data volume
exec_login "mkdir -p /data/test_jobs && chmod 777 /data/test_jobs"

# Create several sbatch scripts in the login container using a host-side heredoc piped into docker exec
# sleep30
docker exec -i "$login_container" /bin/bash -lc "cat > /data/test_jobs/sleep30.sbatch" <<'SB'
#!/bin/bash
#SBATCH -J sleep30
#SBATCH -p normal
#SBATCH -n 1
#SBATCH -t 00:02:00
#SBATCH -o /data/test_jobs/sleep30-%j.out
#SBATCH -e /data/test_jobs/sleep30-%j.err

set -euo pipefail
hostname
pwd
date
sleep 30
echo 'sleep30 done'
SB

# array job (avoid shuf; use $RANDOM for variability)
docker exec -i "$login_container" /bin/bash -lc "cat > /data/test_jobs/array.sbatch" <<'SB'
#!/bin/bash
#SBATCH -J arr
#SBATCH -p normal
#SBATCH -a 1-5
#SBATCH -o /data/test_jobs/arr-%A_%a.out
#SBATCH -e /data/test_jobs/arr-%A_%a.err

set -euo pipefail
s=$(( (RANDOM % 8) + 5 ))
echo "Task ${SLURM_ARRAY_TASK_ID} sleeping ${s} sec"
sleep "${s}"
echo 'array task done'
SB

# pending bigmem
docker exec -i "$login_container" /bin/bash -lc "cat > /data/test_jobs/pending_bigmem.sbatch" <<'SB'
#!/bin/bash
#SBATCH -J bigmem
#SBATCH -p normal
#SBATCH --mem=4096
#SBATCH -o /data/test_jobs/bigmem-%j.out
#SBATCH -e /data/test_jobs/bigmem-%j.err

# Intentionally large memory; likely stays PENDING with Reason=ReqNodeNotAvail or similar
sleep 10
SB

# failing job
docker exec -i "$login_container" /bin/bash -lc "cat > /data/test_jobs/fail.sbatch" <<'SB'
#!/bin/bash
#SBATCH -J failquick
#SBATCH -p normal
#SBATCH -o /data/test_jobs/fail-%j.out
#SBATCH -e /data/test_jobs/fail-%j.err

set -euo pipefail
nonexistent_command_for_test
SB

# Submit the jobs and show their JobIDs
submit() {
  # Use --parsable to capture just the JobID
  exec_login "sbatch --parsable \"$1\"" | tr -d '\r' | awk -F ';' '{print $1}'
}

sleep_job_id=$(submit "/data/test_jobs/sleep30.sbatch")
array_job_id=$(submit "/data/test_jobs/array.sbatch")
pending_job_id=$(submit "/data/test_jobs/pending_bigmem.sbatch")
fail_job_id=$(submit "/data/test_jobs/fail.sbatch")

# Submit a dependent job that runs only after 'sleep30' succeeds
# Using --wrap so we don't need another file

dep_job_id=$(exec_login "sbatch --parsable --dependency=afterok:${sleep_job_id} -J dep_after_sleep -p normal -o /data/test_jobs/dep-%j.out -e /data/test_jobs/dep-%j.err --wrap 'echo DEP starting; hostname; sleep 5; echo DEP done'" | tr -d '\r' | awk -F ';' '{print $1}')

cat <<EOF
Submitted jobs:
  sleep30:         ${sleep_job_id}
  array (1-5):     ${array_job_id}
  pending bigmem:  ${pending_job_id}
  failquick:       ${fail_job_id}
  dep_after_sleep: ${dep_job_id} (depends on ${sleep_job_id})

Inspect with:
  docker exec -it ${login_container} squeue -o "%9i %9P %20j %8u %10T %10M %10l %5D %R"

Job outputs will appear under /data/test_jobs inside the login/container volume.
EOF
