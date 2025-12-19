package sshrunner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"golang.org/x/crypto/ssh"
	"slurm-tui/pkg/config"
)

type Runner struct {
	cfg             config.Cluster
	sshc            *ssh.Client
	local           bool
	docker          bool
	dockerContainer string
}

func New(cl config.Cluster) (*Runner, error) {
	r := &Runner{cfg: cl}
	if cl.Mode == "docker" {
		r.docker = true
		if cl.Docker.Container == "" {
			r.dockerContainer = "slurmctld"
		} else {
			r.dockerContainer = cl.Docker.Container
		}
		return r, nil
	}
	if cl.Mode != "ssh" || cl.SSH.Host == "" {
		// local mode: run commands on this host
		r.local = true
		return r, nil
	}
	user := cl.SSH.User
	if user == "" {
		user = os.Getenv("USER")
	}
	port := cl.SSH.Port
	if port == 0 {
		port = 22
	}
	var auth []ssh.AuthMethod
	if kp := cl.SSH.KeyPath; kp != "" {
		pem, err := os.ReadFile(filepath.Clean(kp))
		if err != nil {
			return nil, err
		}
		signer, err := ssh.ParsePrivateKey(pem)
		if err != nil {
			return nil, err
		}
		auth = append(auth, ssh.PublicKeys(signer))
	}
	// NOTE: SSH agent support can be added here if needed.
	if len(auth) == 0 {
		// last resort: try none; expect host to allow agent/SSO
		auth = append(auth, ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) (answers []string, err error) {
			return nil, nil
		}))
	}
	conf := &ssh.ClientConfig{
		User:            user,
		Auth:            auth,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         5 * time.Second,
	}
	addr := net.JoinHostPort(cl.SSH.Host, fmt.Sprintf("%d", port))
	c, err := ssh.Dial("tcp", addr, conf)
	if err != nil {
		return nil, err
	}
	r.sshc = c
	return r, nil
}

func (r *Runner) Close() {
	if r.sshc != nil {
		_ = r.sshc.Close()
	}
}

func (r *Runner) Run(ctx context.Context, cmd string, args ...string) (string, string, error) {
	if r.docker {
		all := append([]string{"exec", r.dockerContainer, cmd}, args...)
		c := exec.CommandContext(ctx, "docker", all...)
		var out, errb bytes.Buffer
		c.Stdout = &out
		c.Stderr = &errb
		err := c.Run()
		return out.String(), errb.String(), err
	}
	if r.local {
		c := exec.CommandContext(ctx, cmd, args...)
		var out, errb bytes.Buffer
		c.Stdout = &out
		c.Stderr = &errb
		err := c.Run()
		return out.String(), errb.String(), err
	}
	// remote
	sess, err := r.sshc.NewSession()
	if err != nil {
		return "", "", err
	}
	defer func() { _ = sess.Close() }()
	var out, errb bytes.Buffer
	sess.Stdout = &out
	sess.Stderr = &errb
	command := cmd
	if len(args) > 0 {
		command = command + " " + shellJoin(args)
	}
	// context cancel via closing session after deadline
	done := make(chan error, 1)
	go func() { done <- sess.Run(command) }()
	select {
	case <-ctx.Done():
		_ = sess.Signal(ssh.SIGKILL)
		return out.String(), errb.String(), context.Canceled
	case err := <-done:
		return out.String(), errb.String(), err
	}
}

func (r *Runner) Stream(ctx context.Context, cmd string, args ...string) (io.ReadCloser, io.ReadCloser, func() error, error) {
	if r.docker {
		all := append([]string{"exec", r.dockerContainer, cmd}, args...)
		c := exec.CommandContext(ctx, "docker", all...)
		stdout, err := c.StdoutPipe()
		if err != nil {
			return nil, nil, nil, err
		}
		stderr, err := c.StderrPipe()
		if err != nil {
			return nil, nil, nil, err
		}
		if err := c.Start(); err != nil {
			return nil, nil, nil, err
		}
		stop := func() error { return c.Process.Kill() }
		return stdout, stderr, stop, nil
	}
	if r.local {
		c := exec.CommandContext(ctx, cmd, args...)
		stdout, err := c.StdoutPipe()
		if err != nil {
			return nil, nil, nil, err
		}
		stderr, err := c.StderrPipe()
		if err != nil {
			return nil, nil, nil, err
		}
		if err := c.Start(); err != nil {
			return nil, nil, nil, err
		}
		stop := func() error { return c.Process.Kill() }
		return stdout, stderr, stop, nil
	}
	sess, err := r.sshc.NewSession()
	if err != nil {
		return nil, nil, nil, err
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		_ = sess.Close()
		return nil, nil, nil, err
	}
	stderr, err := sess.StderrPipe()
	if err != nil {
		_ = sess.Close()
		return nil, nil, nil, err
	}
	command := cmd
	if len(args) > 0 {
		command = command + " " + shellJoin(args)
	}
	if err := sess.Start(command); err != nil {
		_ = sess.Close()
		return nil, nil, nil, err
	}
	stop := func() error {
		_ = sess.Signal(ssh.SIGKILL)
		return sess.Close()
	}
	return io.NopCloser(stdout), io.NopCloser(stderr), stop, nil
}

func shellJoin(args []string) string {
	var b bytes.Buffer
	for i, a := range args {
		if i > 0 {
			b.WriteByte(' ')
		}
		if needsQuote(a) {
			b.WriteByte('\'')
			for j := 0; j < len(a); j++ {
				if a[j] == '\'' {
					b.WriteString("'\\''")
				} else {
					b.WriteByte(a[j])
				}
			}
			b.WriteByte('\'')
		} else {
			b.WriteString(a)
		}
	}
	return b.String()
}

func needsQuote(s string) bool {
	if s == "" {
		return true
	}
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ', '\t', '\n', '\'', '"', ';', '|', '&', '>', '<', '(', ')':
			return true
		}
	}
	return false
}

var ErrUnsupported = errors.New("unsupported mode")
