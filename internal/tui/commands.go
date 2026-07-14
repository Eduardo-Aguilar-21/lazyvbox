package tui

import (
	"context"
	"time"

	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/virtualbox"
	tea "github.com/charmbracelet/bubbletea"
)

type machinesLoadedMsg struct {
	machines []virtualbox.Machine
	err      error
}
type actionDoneMsg struct {
	action  virtualbox.Action
	machine virtualbox.Machine
	err     error
}
type refreshTickMsg struct{}
type notificationExpiredMsg struct{ id int }

func loadMachinesCmd(client virtualbox.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		machines, err := client.ListMachines(ctx)
		return machinesLoadedMsg{machines: machines, err: err}
	}
}

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return refreshTickMsg{} })
}

func expireNotificationCmd(id int, d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return notificationExpiredMsg{id: id} })
}

func actionCmd(client virtualbox.Client, action virtualbox.Action, vm virtualbox.Machine) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		var err error
		switch action {
		case virtualbox.ActionStart:
			err = client.Start(ctx, vm.UUID, virtualbox.StartHeadless)
		case virtualbox.ActionShutdownACPI:
			err = client.ShutdownACPI(ctx, vm.UUID)
		case virtualbox.ActionPowerOff:
			err = client.PowerOff(ctx, vm.UUID)
		case virtualbox.ActionReset:
			err = client.Reset(ctx, vm.UUID)
		case virtualbox.ActionPause:
			err = client.Pause(ctx, vm.UUID)
		case virtualbox.ActionResume:
			err = client.Resume(ctx, vm.UUID)
		case virtualbox.ActionSaveState:
			err = client.SaveState(ctx, vm.UUID)
		}
		return actionDoneMsg{action: action, machine: vm, err: err}
	}
}
