package virtualbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type StartType string

const StartHeadless StartType = "headless"

type Client interface {
	Version(ctx context.Context) (string, error)
	ListMachines(ctx context.Context) ([]Machine, error)
	Start(ctx context.Context, id string, startType StartType) error
	ShutdownACPI(ctx context.Context, id string) error
	PowerOff(ctx context.Context, id string) error
	Reset(ctx context.Context, id string) error
	Pause(ctx context.Context, id string) error
	Resume(ctx context.Context, id string) error
	SaveState(ctx context.Context, id string) error
}

type VBoxManageClient struct {
	Path        string
	Timeout     time.Duration
	Concurrency int
	Logger      *log.Logger
}

func NewVBoxManageClient(path string, timeout time.Duration, logger *log.Logger) (*VBoxManageClient, error) {
	if path == "" {
		found, err := exec.LookPath("VBoxManage")
		if err != nil {
			return nil, ErrVBoxManageNotFound
		}
		path = found
	} else {
		if !filepath.IsAbs(path) {
			if found, err := exec.LookPath(path); err == nil {
				path = found
			}
		}
		if _, err := exec.LookPath(path); err != nil {
			return nil, fmt.Errorf("%w: %s", ErrVBoxManageNotFound, path)
		}
	}
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &VBoxManageClient{Path: path, Timeout: timeout, Concurrency: 4, Logger: logger}, nil
}

func (c *VBoxManageClient) Version(ctx context.Context) (string, error) {
	out, err := c.run(ctx, "--version")
	if err != nil {
		return "", err
	}
	return string(bytes.TrimSpace(out)), nil
}

func (c *VBoxManageClient) ListMachines(ctx context.Context) ([]Machine, error) {
	out, err := c.run(ctx, "list", "vms")
	if err != nil {
		return nil, err
	}
	refs, parseErrs := ParseListVMs(string(out))
	machines := make([]Machine, len(refs))
	limit := c.Concurrency
	if limit <= 0 {
		limit = 4
	}
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, ref := range refs {
		i, ref := i, ref
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			m := Machine{Name: ref.Name, UUID: ref.UUID, State: StateUnknown, Accessible: true, Extra: map[string]string{}}
			info, err := c.run(ctx, "showvminfo", ref.UUID, "--machinereadable")
			if err != nil {
				m.State = StateInaccessible
				m.Accessible = false
				m.AccessError = err.Error()
				machines[i] = m
				return
			}
			parsed, errs := ParseMachineInfo(string(info))
			if parsed.Name == "" {
				parsed.Name = ref.Name
			}
			if parsed.UUID == "" {
				parsed.UUID = ref.UUID
			}
			if len(errs) > 0 && parsed.AccessError == "" {
				parsed.AccessError = joinErrors(errs)
			}
			machines[i] = parsed
		}()
	}
	wg.Wait()
	if len(parseErrs) > 0 {
		if c.Logger != nil {
			c.Logger.Printf("ignored invalid list vms lines: %s", joinErrors(parseErrs))
		}
	}
	return machines, nil
}

func (c *VBoxManageClient) Start(ctx context.Context, id string, startType StartType) error {
	if startType == "" {
		startType = StartHeadless
	}
	_, err := c.run(ctx, "startvm", id, "--type", string(startType))
	return err
}
func (c *VBoxManageClient) ShutdownACPI(ctx context.Context, id string) error {
	_, err := c.run(ctx, "controlvm", id, "acpipowerbutton")
	return err
}
func (c *VBoxManageClient) PowerOff(ctx context.Context, id string) error {
	_, err := c.run(ctx, "controlvm", id, "poweroff")
	return err
}
func (c *VBoxManageClient) Reset(ctx context.Context, id string) error {
	_, err := c.run(ctx, "controlvm", id, "reset")
	return err
}
func (c *VBoxManageClient) Pause(ctx context.Context, id string) error {
	_, err := c.run(ctx, "controlvm", id, "pause")
	return err
}
func (c *VBoxManageClient) Resume(ctx context.Context, id string) error {
	_, err := c.run(ctx, "controlvm", id, "resume")
	return err
}
func (c *VBoxManageClient) SaveState(ctx context.Context, id string) error {
	_, err := c.run(ctx, "controlvm", id, "savestate")
	return err
}

func (c *VBoxManageClient) run(ctx context.Context, args ...string) ([]byte, error) {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	cmdCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	start := time.Now()
	cmd := exec.CommandContext(cmdCtx, c.Path, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if c.Logger != nil {
		c.Logger.Printf("run: %q", append([]string{c.Path}, args...))
	}
	err := cmd.Run()
	dur := time.Since(start)
	if errors.Is(cmdCtx.Err(), context.DeadlineExceeded) {
		if c.Logger != nil {
			c.Logger.Printf("timeout after %s: %q", dur, append([]string{c.Path}, args...))
		}
		return stdout.Bytes(), fmt.Errorf("%w", ErrTimeout)
	}
	if err != nil {
		exit := -1
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		}
		ce := &CommandError{Command: append([]string{c.Path}, args...), Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: exit, Err: err}
		if c.Logger != nil {
			c.Logger.Printf("error after %s: %v", dur, ce)
		}
		return stdout.Bytes(), ClassifyCommandError(ce)
	}
	if c.Logger != nil {
		c.Logger.Printf("ok after %s: %q", dur, append([]string{c.Path}, args...))
	}
	return stdout.Bytes(), nil
}

func joinErrors(errs []error) string {
	parts := make([]string, 0, len(errs))
	for _, err := range errs {
		parts = append(parts, err.Error())
	}
	return strings.Join(parts, "; ")
}
