package virtualbox

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrVBoxManageNotFound = errors.New("VBoxManage was not found")
	ErrTimeout            = errors.New("VBoxManage command timed out")
	ErrMachineNotFound    = errors.New("machine not found")
	ErrInaccessible       = errors.New("machine is inaccessible")
	ErrInvalidState       = errors.New("invalid state for action")
	ErrParse              = errors.New("parse error")
	ErrPermission         = errors.New("insufficient permissions")
	ErrServiceUnavailable = errors.New("VirtualBox service unavailable")
)

type CommandError struct {
	Command  []string
	Stdout   string
	Stderr   string
	ExitCode int
	Err      error
}

func (e *CommandError) Error() string {
	msg := strings.TrimSpace(e.Stderr)
	if msg == "" {
		msg = strings.TrimSpace(e.Stdout)
	}
	if msg == "" && e.Err != nil {
		msg = e.Err.Error()
	}
	if e.ExitCode != 0 {
		return fmt.Sprintf("VBoxManage exited with code %d: %s", e.ExitCode, msg)
	}
	return fmt.Sprintf("VBoxManage failed: %s", msg)
}

func (e *CommandError) Unwrap() error { return e.Err }

func ClassifyCommandError(err error) error {
	if err == nil {
		return nil
	}
	var ce *CommandError
	if !errors.As(err, &ce) {
		return err
	}
	text := strings.ToLower(ce.Stderr + "\n" + ce.Stdout + "\n" + ce.Error())
	switch {
	case strings.Contains(text, "could not find a registered machine"), strings.Contains(text, "not find a registered machine"):
		return fmt.Errorf("%w: %w", ErrMachineNotFound, err)
	case strings.Contains(text, "inaccessible"):
		return fmt.Errorf("%w: %w", ErrInaccessible, err)
	case strings.Contains(text, "permission denied"), strings.Contains(text, "access denied"):
		return fmt.Errorf("%w: %w", ErrPermission, err)
	case strings.Contains(text, "ns_error_factory_not_registered"), strings.Contains(text, "virtualbox kernel service"), strings.Contains(text, "failed to create the virtualbox object"):
		return fmt.Errorf("%w: %w", ErrServiceUnavailable, err)
	default:
		return err
	}
}
