package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"slurm-tui/pkg/config"
	"slurm-tui/pkg/slurmcli"
	"slurm-tui/pkg/sshrunner"
	"slurm-tui/pkg/ui"
)

func main() {
	listJobs := flag.Bool("list-jobs", false, "non-interactive: list jobs once and exit")
	flag.Parse()

	cfgPath := defaultConfigPath()
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Printf("no config at %s, using defaults: %v", cfgPath, err)
		cfg = config.Default()
	}

	cluster := cfg.CurrentCluster()
	if cluster == nil {
		log.Fatal("no cluster configured")
	}

	runner, err := sshrunner.New(*cluster)
	if err != nil {
		log.Fatalf("ssh runner init: %v", err)
	}
	defer runner.Close()

	// Non-interactive mode (useful in headless CI/non-TTY)
	if *listJobs || !isTTY() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		res, err := slurmcli.ListJobs(ctx, *cluster, runner, cluster.Defaults.JobFilterUser)
		if err != nil {
			fmt.Fprintf(os.Stderr, "squeue error: %v\n", err)
			os.Exit(1)
		}
		for _, j := range res.Jobs {
			fmt.Printf("%s\t%s\t%s\t%s\t%s\n", j.ID, j.Name, j.User, j.State, j.Partition)
		}
		return
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	app := ui.NewApp(runner, cfg)
	if err := app.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// graceful shutdown window
	time.Sleep(100 * time.Millisecond)
}

func defaultConfigPath() string {
	configDir, _ := os.UserConfigDir()
	if configDir == "" {
		return "config.yaml"
	}
	return filepath.Join(configDir, "slurm-tui", "config.yaml")
}

func isTTY() bool {
	// Avoid importing x/term to keep Go version constraints simple.
	fi, err := os.Stdin.Stat()
	if err != nil { return false }
	// If stdin is a char device, we assume interactive TTY.
	return (fi.Mode() & os.ModeCharDevice) != 0
}
