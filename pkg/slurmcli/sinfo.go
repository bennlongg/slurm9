package slurmcli

import (
	"context"
	"encoding/json"

	"slurm-tui/pkg/config"
	"slurm-tui/pkg/sshrunner"
)

type Node struct {
	Name   string
	State  string
	Reason string
}

type NodesResult struct{ Nodes []Node }

func ListNodes(ctx context.Context, cl config.Cluster, r *sshrunner.Runner) (NodesResult, error) {
	cmd := cl.SSH.CommandPaths.Sinfo
	args := []string{"--json"}
	if cl.DataParserVersion != "" {
		args[0] = args[0] + "=" + cl.DataParserVersion
	}
	out, _, err := r.Run(ctx, cmd, args...)
	if err != nil {
		return NodesResult{}, err
	}
	var root map[string]any
	if err := json.Unmarshal([]byte(out), &root); err != nil {
		return NodesResult{}, err
	}
	res := NodesResult{}
	if arr, ok := root["nodes"].([]any); ok {
		for _, it := range arr {
			m, _ := it.(map[string]any)
			if m == nil {
				continue
			}
			n := Node{}
			n.Name = str(m, "name")
			n.State = firstNonEmpty(str(m, "state"), str(m, "state_long"))
			n.Reason = str(m, "reason")
			res.Nodes = append(res.Nodes, n)
		}
	}
	return res, nil
}

func DrainNode(ctx context.Context, cl config.Cluster, r *sshrunner.Runner, node, reason string) error {
	args := []string{"update", "NodeName=" + node, "State=DRAIN"}
	if reason != "" {
		args = append(args, "Reason="+reason)
	}
	_, _, err := r.Run(ctx, cl.SSH.CommandPaths.Scontrol, args...)
	return err
}

func UndrainNode(ctx context.Context, cl config.Cluster, r *sshrunner.Runner, node string) error {
	_, _, err := r.Run(ctx, cl.SSH.CommandPaths.Scontrol, "update", "NodeName="+node, "State=RESUME")
	return err
}
