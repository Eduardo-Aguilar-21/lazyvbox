package tui

import (
	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/virtualbox"
)

type ConfirmDialog struct {
	Title       string
	Machine     virtualbox.Machine
	Action      virtualbox.Action
	Description string
	Warning     string
}

func NewConfirmDialog(vm virtualbox.Machine, action virtualbox.Action) ConfirmDialog {
	d := ConfirmDialog{Machine: vm, Action: action}
	switch action {
	case virtualbox.ActionShutdownACPI:
		d.Title = "Request ACPI shutdown \"" + vm.Name + "\"?"
		d.Description = "This sends an ACPI power button event to the guest."
		d.Warning = "The guest OS must support ACPI and shutdown may take time."
	case virtualbox.ActionPowerOff:
		d.Title = "Force power off \"" + vm.Name + "\"?"
		d.Description = "This action immediately stops the virtual machine."
		d.Warning = "It may cause filesystem corruption or data loss."
	case virtualbox.ActionReset:
		d.Title = "Reset \"" + vm.Name + "\"?"
		d.Description = "This is roughly equivalent to pressing the physical reset button."
		d.Warning = "Unsaved guest data may be lost."
	default:
		d.Title = "Confirm action for \"" + vm.Name + "\"?"
		d.Description = string(action)
	}
	return d
}
