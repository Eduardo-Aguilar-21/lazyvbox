package tui

import (
	"fmt"

	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/virtualbox"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		return m.handleKey(msg)
	case machinesLoadedMsg:
		old := m.selectedID
		if old == "" {
			if vm, ok := m.selectedMachine(); ok {
				old = vm.UUID
			}
		}
		m.loading = false
		m.refreshing = false
		if msg.err != nil {
			m.stale = len(m.machines) > 0
			m.setNotification("Refresh failed: "+friendlyError(msg.err), NotifyError)
			cmds = append(cmds, expireNotificationCmd(m.notify.id, m.notify.duration))
		} else {
			removed := len(m.machines) > 0 && len(msg.machines) < len(m.machines)
			m.machines = msg.machines
			m.stale = false
			m.lastRefresh = now()
			m.preserveSelection(old)
			if removed {
				m.setNotification("A VM disappeared from VirtualBox and the list was updated.", NotifyInfo)
				cmds = append(cmds, expireNotificationCmd(m.notify.id, m.notify.duration))
			}
		}
	case refreshTickMsg:
		cmds = append(cmds, tickCmd(m.opts.Refresh))
		if !m.refreshing {
			m.refreshing = true
			cmds = append(cmds, loadMachinesCmd(m.client))
		}
	case actionDoneMsg:
		delete(m.actioning, msg.machine.UUID)
		if msg.err != nil {
			m.setNotification(friendlyActionError(msg.machine, msg.action, msg.err), NotifyError)
			cmds = append(cmds, expireNotificationCmd(m.notify.id, m.notify.duration))
		} else {
			m.setNotification(successActionMessage(msg.machine, msg.action), NotifySuccess)
			m.refreshing = true
			cmds = append(cmds, loadMachinesCmd(m.client), expireNotificationCmd(m.notify.id, m.notify.duration))
		}
	case notificationExpiredMsg:
		if m.notify.id == msg.id && !m.notify.sticky {
			m.notify = Notification{}
		}
	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}
	if m.loading || m.refreshing || len(m.actioning) > 0 {
		cmds = append(cmds, m.spinner.Tick)
	}
	return m, tea.Batch(cmds...)
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, Keys.QuitNow) {
		return m, tea.Quit
	}
	if m.help {
		switch msg.String() {
		case "?", "esc", "q":
			m.help = false
			return m, nil
		}
		return m, nil
	}
	if m.dialog != nil {
		switch msg.String() {
		case "y":
			d := *m.dialog
			m.dialog = nil
			m.actioning[d.Machine.UUID] = true
			m.setNotification(progressActionMessage(d.Machine, d.Action), NotifyInfo)
			return m, tea.Batch(actionCmd(m.client, d.Action, d.Machine), expireNotificationCmd(m.notify.id, m.notify.duration))
		case "n", "esc":
			m.dialog = nil
			m.setNotification("Action cancelled.", NotifyInfo)
			return m, expireNotificationCmd(m.notify.id, m.notify.duration)
		}
		return m, nil
	}
	if m.searching {
		switch msg.Type {
		case tea.KeyEsc:
			if m.filter == "" {
				m.searching = false
			} else {
				m.filter = ""
				m.preserveSelection(m.selectedID)
			}
			return m, nil
		case tea.KeyEnter:
			m.searching = false
			return m, nil
		case tea.KeyBackspace:
			if len(m.filter) > 0 {
				m.filter = m.filter[:len(m.filter)-1]
				m.preserveSelection(m.selectedID)
			}
			return m, nil
		default:
			if len(msg.Runes) > 0 {
				m.filter += string(msg.Runes)
				m.preserveSelection(m.selectedID)
			}
			return m, nil
		}
	}
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "?":
		m.help = true
	case "/":
		m.searching = true
	case "esc":
		if m.filter != "" {
			m.filter = ""
			m.preserveSelection(m.selectedID)
		}
	case "up", "k":
		if m.selected > 0 {
			m.selected--
		}
		m.syncSelectedID()
	case "down", "j":
		if m.selected < len(m.filteredMachines())-1 {
			m.selected++
		}
		m.syncSelectedID()
	case "g":
		m.selected = 0
		m.syncSelectedID()
	case "G":
		if n := len(m.filteredMachines()); n > 0 {
			m.selected = n - 1
			m.syncSelectedID()
		}
	case "enter":
		m.focusDetail = !m.focusDetail
	case "R":
		if !m.refreshing {
			m.refreshing = true
			return m, loadMachinesCmd(m.client)
		}
	case "s":
		return m.startAction(virtualbox.ActionStart, false)
	case "a":
		return m.startAction(virtualbox.ActionShutdownACPI, true)
	case "x":
		return m.startAction(virtualbox.ActionPowerOff, true)
	case "r":
		return m.startAction(virtualbox.ActionReset, true)
	case "p":
		return m.startAction(virtualbox.ActionPause, false)
	case "u":
		return m.startAction(virtualbox.ActionResume, false)
	case "v":
		return m.startAction(virtualbox.ActionSaveState, false)
	}
	return m, nil
}

func (m *Model) syncSelectedID() {
	if vm, ok := m.selectedMachine(); ok {
		m.selectedID = vm.UUID
	}
}

func (m Model) startAction(action virtualbox.Action, confirm bool) (tea.Model, tea.Cmd) {
	vm, ok := m.selectedMachine()
	if !ok {
		m.setNotification("No VM selected.", NotifyWarning)
		return m, expireNotificationCmd(m.notify.id, m.notify.duration)
	}
	if m.actioning[vm.UUID] {
		m.setNotification(fmt.Sprintf("An action is already running for %q.", vm.Name), NotifyWarning)
		return m, expireNotificationCmd(m.notify.id, m.notify.duration)
	}
	if err := virtualbox.ValidateAction(vm.State, action); err != nil {
		m.setNotification(invalidActionMessage(vm, action), NotifyWarning)
		return m, expireNotificationCmd(m.notify.id, m.notify.duration)
	}
	if confirm {
		d := NewConfirmDialog(vm, action)
		m.dialog = &d
		return m, nil
	}
	m.actioning[vm.UUID] = true
	m.setNotification(progressActionMessage(vm, action), NotifyInfo)
	return m, tea.Batch(actionCmd(m.client, action, vm), expireNotificationCmd(m.notify.id, m.notify.duration))
}
