package tui

import (
	"context"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/virtualbox"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

type Options struct {
	Refresh     time.Duration
	Timeout     time.Duration
	ASCII       bool
	NoColor     bool
	VBoxVersion string
	Warnings    []string
}

type Model struct {
	client      virtualbox.Client
	opts        Options
	width       int
	height      int
	machines    []virtualbox.Machine
	selected    int
	selectedID  string
	filter      string
	searching   bool
	help        bool
	focusDetail bool
	loading     bool
	refreshing  bool
	actioning   map[string]bool
	stale       bool
	dialog      *ConfirmDialog
	notify      Notification
	spinner     spinner.Model
	lastRefresh time.Time
}

func NewModel(client virtualbox.Client, opts Options) Model {
	if opts.Refresh <= 0 {
		opts.Refresh = 3 * time.Second
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 10 * time.Second
	}
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	return Model{client: client, opts: opts, loading: true, actioning: map[string]bool{}, spinner: sp, notify: NewNotification(strings.Join(opts.Warnings, "\n"), NotifyWarning)}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, loadMachinesCmd(m.client), tickCmd(m.opts.Refresh))
}

func ContextWithSignal() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
}

func (m Model) filteredMachines() []virtualbox.Machine {
	q := strings.ToLower(strings.TrimSpace(m.filter))
	if q == "" {
		return m.machines
	}
	out := make([]virtualbox.Machine, 0, len(m.machines))
	for _, vm := range m.machines {
		hay := strings.ToLower(vm.Name + " " + vm.UUID + " " + vm.OSType + " " + vm.State.String() + " " + strings.Join(vm.Groups, " "))
		if strings.Contains(hay, q) {
			out = append(out, vm)
		}
	}
	return out
}

func (m Model) selectedMachine() (virtualbox.Machine, bool) {
	vms := m.filteredMachines()
	if len(vms) == 0 || m.selected < 0 || m.selected >= len(vms) {
		return virtualbox.Machine{}, false
	}
	return vms[m.selected], true
}

func (m *Model) preserveSelection(oldID string) {
	vms := m.filteredMachines()
	if len(vms) == 0 {
		m.selected = 0
		m.selectedID = ""
		return
	}
	if oldID != "" {
		for i, vm := range vms {
			if vm.UUID == oldID {
				m.selected = i
				m.selectedID = vm.UUID
				return
			}
		}
	}
	if m.selected >= len(vms) {
		m.selected = len(vms) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
	m.selectedID = vms[m.selected].UUID
}

func sortedExtra(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
