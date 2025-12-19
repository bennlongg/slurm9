package ui

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"slurm-tui/pkg/config"
	"slurm-tui/pkg/sshrunner"
)

type appModel struct {
	jobs *jobsModel
}

type App struct {
	runner *sshrunner.Runner
	cfg    *config.Config
}

func NewApp(r *sshrunner.Runner, cfg *config.Config) *App {
	return &App{runner: r, cfg: cfg}
}

func (a *App) Run(ctx context.Context) error {
	cl := a.cfg.CurrentCluster()
	jm := newJobsModel(*cl, a.runner)
	p := tea.NewProgram(jm)
	// poller context
	go func() {
		jobsInterval, _, _ := cl.RefreshDurations()
		t := time.NewTicker(time.Duration(jobsInterval) * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				p.Send(tickMsg{})
			}
		}
	}()
	_, err := p.Run()
	return err
}
