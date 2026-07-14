package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/virtualbox"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.width > 0 && (m.width < 80 || m.height < 24) {
		return "LazyVBox needs at least about 80 columns x 24 rows.\nResize the terminal or press q to quit."
	}
	st := newStyles(m.opts.NoColor)
	if m.help {
		return m.frame(st, renderHelp(m, st))
	}
	if m.dialog != nil {
		return m.frame(st, renderDialog(*m.dialog, st))
	}
	return m.frame(st, m.renderMain(st))
}

func (m Model) frame(st styles, body string) string {
	header := st.title.Render("LazyVBox")
	version := virtualbox.MajorVersion(m.opts.VBoxVersion)
	count := fmt.Sprintf("%d VMs", len(m.machines))
	if m.refreshing || m.loading {
		count += " " + m.spinner.View()
	}
	if m.stale {
		count += " stale"
	}
	line := header + strings.Repeat(" ", max(1, m.width-lipgloss.Width(header)-lipgloss.Width(version)-lipgloss.Width(count)-2)) + version + "  " + count
	footer := m.footer(st)
	return strings.Join([]string{line, body, footer}, "\n")
}

func (m Model) footer(st styles) string {
	base := "s Start  a ACPI  x PowerOff  r Reset  p Pause  u Resume  v Save  R Refresh  / Search  ? Help  q Quit"
	if m.searching {
		base = "Search: " + m.filter
	}
	if m.notify.message != "" {
		msg := m.notify.message
		switch m.notify.kind {
		case NotifyError:
			msg = st.danger.Render(msg)
		case NotifyWarning:
			msg = st.warn.Render(msg)
		case NotifySuccess:
			msg = st.success.Render(msg)
		}
		base = msg
	}
	return truncate(base, max(20, m.width))
}

func (m Model) renderMain(st styles) string {
	if m.loading && len(m.machines) == 0 {
		return "\n" + m.spinner.View() + " Loading VirtualBox machines...\n"
	}
	if len(m.machines) == 0 {
		return "\nNo VirtualBox machines were found for the current user.\n\nCreate or register a VM in VirtualBox, then press R to refresh.\n"
	}
	leftW := max(34, m.width/2-2)
	rightW := max(40, m.width-leftW-3)
	left := m.renderList(st, leftW, max(8, m.height-5))
	right := m.renderDetails(st, rightW, max(8, m.height-5))
	return lipgloss.JoinHorizontal(lipgloss.Top, left, st.border.Render(" │ "), right)
}

func (m Model) renderList(st styles, width, height int) string {
	var lines []string
	title := "Virtual Machines"
	if m.filter != "" {
		title += " /" + m.filter
	}
	lines = append(lines, st.title.Render(truncate(title, width)))
	vms := m.filteredMachines()
	if len(vms) == 0 {
		lines = append(lines, "", "No machines match the filter.")
		return strings.Join(padLines(lines, height, width), "\n")
	}
	start := 0
	if m.selected >= height-2 {
		start = m.selected - (height - 3)
	}
	end := min(len(vms), start+height-1)
	for i := start; i < end; i++ {
		vm := vms[i]
		line := fmt.Sprintf("%s %-20s %-12s %2d CPU %6d MB", stateSymbol(vm.State, m.opts.ASCII), truncate(vm.Name, 20), vm.State.Display(), vm.CPUs, vm.MemoryMB)
		line = truncate(line, width)
		line = colorState(line, vm.State, st)
		if i == m.selected {
			line = st.selected.Render(line)
		}
		lines = append(lines, line)
	}
	return strings.Join(padLines(lines, height, width), "\n")
}

func (m Model) renderDetails(st styles, width, height int) string {
	lines := []string{st.title.Render("Details")}
	vm, ok := m.selectedMachine()
	if !ok {
		lines = append(lines, "", "No VM selected.")
		return strings.Join(padLines(lines, height, width), "\n")
	}
	add := func(k, v string) { lines = append(lines, truncate(fmt.Sprintf("%-16s %s", k+":", v), width)) }
	add("Name", vm.Name)
	add("State", vm.State.Display())
	add("CPUs", fmt.Sprintf("%d", vm.CPUs))
	add("RAM", fmt.Sprintf("%d MB", vm.MemoryMB))
	add("OS", vm.OSType)
	add("UUID", vm.UUID)
	add("Config", vm.ConfigFile)
	add("Groups", strings.Join(vm.Groups, ", "))
	add("Firmware", vm.Firmware)
	if !vm.StateChangeTime.IsZero() {
		add("Changed", time.Since(vm.StateChangeTime).Round(time.Second).String()+" ago")
	}
	add("Accessible", fmt.Sprintf("%t", vm.Accessible))
	if vm.AccessError != "" {
		add("Error", vm.AccessError)
	}
	for _, k := range sortedExtra(vm.Extra) {
		if len(lines) >= height {
			break
		}
		add(k, vm.Extra[k])
	}
	return strings.Join(padLines(lines, height, width), "\n")
}

func renderDialog(d ConfirmDialog, st styles) string {
	parts := []string{
		st.title.Render(d.Title),
		"",
		d.Description,
	}
	if d.Warning != "" {
		parts = append(parts, st.warn.Render(d.Warning))
	}
	parts = append(parts, "", "[y] Confirm", "[n] Cancel")
	return "\n" + strings.Join(parts, "\n") + "\n"
}

func renderHelp(m Model, st styles) string {
	return "\n" + st.title.Render("Help") + "\n\n" + helpText + "\n"
}

func stateSymbol(s virtualbox.MachineState, ascii bool) string {
	if ascii {
		switch {
		case s == virtualbox.StateRunning:
			return "[R]"
		case s == virtualbox.StatePowerOff:
			return "[ ]"
		case s == virtualbox.StatePaused:
			return "[P]"
		case s == virtualbox.StateSaved:
			return "[S]"
		case s == virtualbox.StateAborted:
			return "[!]"
		default:
			return "[?]"
		}
	}
	switch {
	case s == virtualbox.StateRunning:
		return "●"
	case s == virtualbox.StatePowerOff:
		return "○"
	case s == virtualbox.StatePaused:
		return "Ⅱ"
	case s == virtualbox.StateSaved:
		return "◆"
	case s == virtualbox.StateAborted || s == virtualbox.StateGuruMeditation || s == virtualbox.StateInaccessible:
		return "!"
	case s.IsTransition():
		return "…"
	default:
		return "?"
	}
}

func colorState(line string, s virtualbox.MachineState, st styles) string {
	switch s {
	case virtualbox.StateRunning:
		return st.running.Render(line)
	case virtualbox.StatePowerOff:
		return st.off.Render(line)
	case virtualbox.StatePaused:
		return st.paused.Render(line)
	case virtualbox.StateSaved:
		return st.saved.Render(line)
	case virtualbox.StateAborted, virtualbox.StateGuruMeditation, virtualbox.StateInaccessible:
		return st.danger.Render(line)
	default:
		if s.IsTransition() {
			return st.warn.Render(line)
		}
		return line
	}
}

func padLines(lines []string, height, width int) []string {
	out := make([]string, 0, height)
	for i := 0; i < height; i++ {
		if i < len(lines) {
			out = append(out, truncate(lines[i], width))
		} else {
			out = append(out, "")
		}
	}
	return out
}

func truncate(s string, width int) string {
	if width <= 0 || lipgloss.Width(s) <= width {
		return s
	}
	r := []rune(s)
	for lipgloss.Width(string(r)) > width-1 && len(r) > 0 {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
