package tui

import (
	"errors"
	"fmt"

	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/virtualbox"
)

func friendlyError(err error) string {
	switch {
	case errors.Is(err, virtualbox.ErrTimeout):
		return "VBoxManage command timed out."
	case errors.Is(err, virtualbox.ErrServiceUnavailable):
		return "Could not connect to the VirtualBox service."
	case errors.Is(err, virtualbox.ErrMachineNotFound):
		return "The machine no longer exists."
	case errors.Is(err, virtualbox.ErrPermission):
		return "Insufficient permissions to access VirtualBox."
	default:
		return err.Error()
	}
}

func invalidActionMessage(vm virtualbox.Machine, action virtualbox.Action) string {
	return fmt.Sprintf("Cannot %s %q while machine state is %s.", actionVerb(action), vm.Name, vm.State.Display())
}

func friendlyActionError(vm virtualbox.Machine, action virtualbox.Action, err error) string {
	return fmt.Sprintf("Could not %s %q: %s", actionVerb(action), vm.Name, friendlyError(err))
}

func progressActionMessage(vm virtualbox.Machine, action virtualbox.Action) string {
	switch action {
	case virtualbox.ActionStart:
		return fmt.Sprintf("Starting %q...", vm.Name)
	case virtualbox.ActionSaveState:
		return fmt.Sprintf("Saving state of %q...", vm.Name)
	default:
		return fmt.Sprintf("%s %q...", actionVerb(action), vm.Name)
	}
}

func successActionMessage(vm virtualbox.Machine, action virtualbox.Action) string {
	switch action {
	case virtualbox.ActionStart:
		return fmt.Sprintf("VM %q started successfully.", vm.Name)
	case virtualbox.ActionShutdownACPI:
		return fmt.Sprintf("Shutdown request sent to %q.", vm.Name)
	case virtualbox.ActionPowerOff:
		return fmt.Sprintf("VM %q powered off.", vm.Name)
	case virtualbox.ActionReset:
		return fmt.Sprintf("VM %q reset.", vm.Name)
	case virtualbox.ActionPause:
		return fmt.Sprintf("VM %q paused.", vm.Name)
	case virtualbox.ActionResume:
		return fmt.Sprintf("VM %q resumed.", vm.Name)
	case virtualbox.ActionSaveState:
		return fmt.Sprintf("State of %q saved.", vm.Name)
	default:
		return fmt.Sprintf("Action completed for %q.", vm.Name)
	}
}

func actionVerb(action virtualbox.Action) string {
	switch action {
	case virtualbox.ActionStart:
		return "start"
	case virtualbox.ActionShutdownACPI:
		return "request ACPI shutdown for"
	case virtualbox.ActionPowerOff:
		return "power off"
	case virtualbox.ActionReset:
		return "reset"
	case virtualbox.ActionPause:
		return "pause"
	case virtualbox.ActionResume:
		return "resume"
	case virtualbox.ActionSaveState:
		return "save state for"
	default:
		return string(action)
	}
}
