package slurmcli

import (
	"context"

	"slurm-tui/pkg/config"
	"slurm-tui/pkg/sshrunner"
)

func Cancel(ctx context.Context, cl config.Cluster, r *sshrunner.Runner, jobID string) error {
	_, _, err := r.Run(ctx, cl.SSH.CommandPaths.Scancel, jobID)
	return err
}

func Requeue(ctx context.Context, cl config.Cluster, r *sshrunner.Runner, jobID string) error {
	_, _, err := r.Run(ctx, cl.SSH.CommandPaths.Scontrol, "requeue", jobID)
	return err
}

func Hold(ctx context.Context, cl config.Cluster, r *sshrunner.Runner, jobID string) error {
	_, _, err := r.Run(ctx, cl.SSH.CommandPaths.Scontrol, "hold", jobID)
	return err
}

func Release(ctx context.Context, cl config.Cluster, r *sshrunner.Runner, jobID string) error {
	_, _, err := r.Run(ctx, cl.SSH.CommandPaths.Scontrol, "release", jobID)
	return err
}
