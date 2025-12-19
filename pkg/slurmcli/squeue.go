package slurmcli

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"slurm-tui/pkg/config"
	"slurm-tui/pkg/sshrunner"
)

type Job struct {
	ID        string
	Name      string
	User      string
	State     string
	Partition string
	TimeUsed  string
	TimeLeft  string
	Nodes     int
	Reason    string
	StdOut    string
	StdErr    string
}

type JobsResult struct {
	Jobs []Job
}

// ListJobs queries squeue in JSON and maps a minimal set of fields.
func ListJobs(ctx context.Context, cl config.Cluster, r *sshrunner.Runner, userFilter string) (JobsResult, error) {
	cmd := cl.SSH.CommandPaths.Squeue
	args := []string{"--json"}
	if cl.DataParserVersion != "" {
		args[0] = args[0] + "=" + cl.DataParserVersion
	}
	if userFilter != "" {
		args = append(args, "--user="+userFilter)
	}
	out, _, err := r.Run(ctx, cmd, args...)
	if err != nil {
		return JobsResult{}, err
	}
	return parseSqueueJSON(out)
}

func parseSqueueJSON(s string) (JobsResult, error) {
	var root map[string]any
	if err := json.Unmarshal([]byte(s), &root); err != nil {
		return JobsResult{}, err
	}
	var jobs []Job
	// Common patterns: {"jobs": [ {"job_id":..., "name":..., "user_name":..., "state":..., "partition":..., "time_left":..., "time_used":..., "nodes":..., "reason":..., "stdout":..., "stderr":... } ]}
	if arr, ok := root["jobs"].([]any); ok {
		for _, it := range arr {
			m, _ := it.(map[string]any)
			if m == nil {
				continue
			}
			j := Job{}
			j.ID = str(m, "job_id")
			if j.ID == "" {
				j.ID = str(m, "jobid")
			}
			j.Name = str(m, "name")
			j.User = str(m, "user_name")
			if j.User == "" {
				j.User = str(m, "user")
			}
			j.State = firstNonEmpty(str(m, "state"), str(m, "job_state"))
			j.Partition = firstNonEmpty(str(m, "partition"), str(m, "partition_name"))
			j.TimeUsed = normDur(firstNonEmpty(str(m, "time_used"), str(m, "elapsed")))
			j.TimeLeft = normDur(firstNonEmpty(str(m, "time_left"), str(m, "timeleft")))
			j.Nodes = intval(m, "nodes")
			j.Reason = firstNonEmpty(str(m, "reason"), str(m, "state_reason"))
			j.StdOut = firstNonEmpty(str(m, "stdout"), str(m, "std_out"))
			j.StdErr = firstNonEmpty(str(m, "stderr"), str(m, "std_err"))
			jobs = append(jobs, j)
		}
	}
	return JobsResult{Jobs: jobs}, nil
}

func str(m map[string]any, k string) string {
	v, ok := m[k]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strings.TrimSuffix(strings.TrimSuffix(time.Unix(int64(t), 0).Format(time.RFC3339), "Z"), "T00:00:00")
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func intval(m map[string]any, k string) int {
	v, ok := m[k]
	if !ok || v == nil {
		return 0
	}
	switch t := v.(type) {
	case float64:
		return int(t)
	case string:
		// best effort
		var n int
		for i := 0; i < len(t); i++ {
			ch := t[i]
			if ch < '0' || ch > '9' {
				break
			}
			n = n*10 + int(ch-'0')
		}
		return n
	default:
		return 0
	}
}

// JobDetail gets more info via scontrol show job <id> parsing StdOut/StdErr when squeue lacks it.
func JobDetail(ctx context.Context, cl config.Cluster, r *sshrunner.Runner, jobID string) (Job, error) {
	// Try JSON if supported; otherwise parse key=val pairs
	cmd := cl.SSH.CommandPaths.Scontrol
	args := []string{"show", "job", jobID}
	out, _, err := r.Run(ctx, cmd, args...)
	if err != nil {
		return Job{ID: jobID}, err
	}
	j := Job{ID: jobID}
	// crude parse: look for StdOut= and StdErr=
	for _, line := range strings.Split(out, "\n") {
		if i := strings.Index(line, "StdOut="); i >= 0 {
			j.StdOut = strings.TrimSpace(line[i+7:])
		}
		if i := strings.Index(line, "StdErr="); i >= 0 {
			j.StdErr = strings.TrimSpace(line[i+7:])
		}
	}
	return j, nil
}

func normDur(s string) string { return s }
