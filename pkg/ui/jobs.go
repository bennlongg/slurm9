package ui

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"slurm-tui/pkg/config"
	"slurm-tui/pkg/slurmcli"
	"slurm-tui/pkg/sshrunner"
)

type tickMsg struct{}

type jobsModel struct {
	cluster config.Cluster
	runner  *sshrunner.Runner
	ctx     context.Context

	table  table.Model
	err    error
	status string
}

func newJobsModel(cl config.Cluster, r *sshrunner.Runner) *jobsModel {
	columns := []table.Column{
		{Title: "ID", Width: 12},
		{Title: "Name", Width: 20},
		{Title: "User", Width: 12},
		{Title: "State", Width: 10},
		{Title: "Part", Width: 10},
		{Title: "TimeUsed", Width: 10},
		{Title: "TimeLeft", Width: 10},
		{Title: "Nodes", Width: 5},
		{Title: "Reason", Width: 30},
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(15),
	)
	jm := &jobsModel{cluster: cl, runner: r, table: t}
	jm.refresh()
	return jm
}

func (m *jobsModel) Init() tea.Cmd { return nil }

func (m *jobsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "c":
			m.actionOnSelected("cancel", slurmcli.Cancel)
		case "r":
			m.actionOnSelected("requeue", slurmcli.Requeue)
		case "h":
			m.actionOnSelected("hold", slurmcli.Hold)
		case "H":
			m.actionOnSelected("release", slurmcli.Release)
		}
	case tickMsg:
		m.refresh()
	}
	return m, nil
}

func (m *jobsModel) View() string {
	title := lipgloss.NewStyle().Bold(true).Render("Slurm Jobs (q quit, c cancel, r requeue, h hold, H release)")
	if m.err != nil {
		return title + "\n" + m.err.Error()
	}
	if m.status != "" {
		return title + "\n" + m.status + "\n" + m.table.View()
	}
	return title + "\n" + m.table.View()
}

func (m *jobsModel) refresh() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := slurmcli.ListJobs(ctx, m.cluster, m.runner, m.cluster.Defaults.JobFilterUser)
	if err != nil {
		m.err = fmt.Errorf("squeue: %w", err)
		return
	}
	rows := make([]table.Row, 0, len(res.Jobs))
	for _, j := range res.Jobs {
		rows = append(rows, table.Row{j.ID, j.Name, j.User, j.State, j.Partition, j.TimeUsed, j.TimeLeft, fmt.Sprintf("%d", j.Nodes), j.Reason})
	}
	m.table.SetRows(rows)
}

func (m *jobsModel) actionOnSelected(name string, fn func(context.Context, config.Cluster, *sshrunner.Runner, string) error) {
	row := m.table.SelectedRow()
	if len(row) == 0 {
		m.status = "no selection"
		return
	}
	jobID := row[0]
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := fn(ctx, m.cluster, m.runner, jobID); err != nil {
		m.status = fmt.Sprintf("%s %s: %v", name, jobID, err)
		return
	}
	m.status = fmt.Sprintf("%s %s: ok", name, jobID)
	m.refresh()
}
