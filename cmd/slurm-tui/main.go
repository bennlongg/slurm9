package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"slurm-tui/pkg/config"
	"slurm-tui/pkg/sshrunner"
	"slurm-tui/pkg/ui"
)

func main() {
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
