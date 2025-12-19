package config

import (
	"errors"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type SSHConfig struct {
	Host         string `yaml:"host"`
	User         string `yaml:"user"`
	Port         int    `yaml:"port"`
	KeyPath      string `yaml:"keyPath"`
	CommandPaths struct {
		Squeue   string `yaml:"squeue"`
		Sinfo    string `yaml:"sinfo"`
		Scontrol string `yaml:"scontrol"`
		Scancel  string `yaml:"scancel"`
		Sbatch   string `yaml:"sbatch"`
		Sdiag    string `yaml:"sdiag"`
	} `yaml:"commandPaths"`
}

type DockerConfig struct {
	Container string `yaml:"container"`
}

type Cluster struct {
	Name              string       `yaml:"name"`
	Mode              string       `yaml:"mode"` // "ssh" or "docker"
	SSH               SSHConfig    `yaml:"ssh"`
	Docker            DockerConfig `yaml:"docker"`
	DataParserVersion string       `yaml:"dataParserVersion"`
	Defaults          struct {
		JobFilterUser string `yaml:"jobFilterUser"`
		Refresh       struct {
			Jobs  string `yaml:"jobs"`
			Nodes string `yaml:"nodes"`
			Diag  string `yaml:"diag"`
		} `yaml:"refresh"`
	} `yaml:"defaults"`
}

type Config struct {
	Clusters []Cluster `yaml:"clusters"`
	Current  string    `yaml:"current"`
}

func Default() *Config {
	c := &Config{Clusters: []Cluster{}}
	cl := Cluster{Name: "default", Mode: "ssh"}
	cl.SSH.Host = os.Getenv("SLURM_TUI_SSH_HOST")
	cl.SSH.User = os.Getenv("SLURM_TUI_SSH_USER")
	cl.SSH.KeyPath = os.Getenv("SLURM_TUI_SSH_KEY")
	cl.SSH.Port = 22
	cl.SSH.CommandPaths.Squeue = "squeue"
	cl.SSH.CommandPaths.Sinfo = "sinfo"
	cl.SSH.CommandPaths.Scontrol = "scontrol"
	cl.SSH.CommandPaths.Scancel = "scancel"
	cl.SSH.CommandPaths.Sbatch = "sbatch"
	cl.SSH.CommandPaths.Sdiag = "sdiag"
	cl.Defaults.JobFilterUser = os.Getenv("USER")
	cl.Defaults.Refresh.Jobs = "2s"
	cl.Defaults.Refresh.Nodes = "10s"
	cl.Defaults.Refresh.Diag = "30s"
	c.Clusters = append(c.Clusters, cl)
	c.Current = cl.Name
	return c
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) CurrentCluster() *Cluster {
	if c == nil {
		return nil
	}
	name := c.Current
	if name == "" {
		if len(c.Clusters) == 0 {
			return nil
		}
		return &c.Clusters[0]
	}
	for i := range c.Clusters {
		if c.Clusters[i].Name == name {
			return &c.Clusters[i]
		}
	}
	return nil
}

func (c *Cluster) RefreshDurations() (jobs, nodes, diag int) {
	jobs = parseDur(c.Defaults.Refresh.Jobs, 2)
	nodes = parseDur(c.Defaults.Refresh.Nodes, 10)
	diag = parseDur(c.Defaults.Refresh.Diag, 30)
	return
}

func parseDur(s string, def int) int {
	if s == "" {
		return def
	}
	// very small helper: accepts suffix s for seconds
	if len(s) > 1 && s[len(s)-1] == 's' {
		// strip 's'
		s = s[:len(s)-1]
	}
	var v int
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return def
		}
		v = v*10 + int(ch-'0')
	}
	if v <= 0 {
		return def
	}
	return v
}

func EnsureConfigDir(path string) error {
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return errors.New("invalid config path")
	}
	return os.MkdirAll(dir, 0o755)
}
