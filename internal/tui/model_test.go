package tui

import (
	"errors"
	"testing"
	"time"

	"github.com/Eduardo-Aguilar-21/lazyvbox/internal/virtualbox"
	tea "github.com/charmbracelet/bubbletea"
)

func testMachines() []virtualbox.Machine {
	return []virtualbox.Machine{
		{Name: "One", UUID: "11111111-2222-3333-4444-555555555555", State: virtualbox.StatePowerOff, CPUs: 1, MemoryMB: 1024, Accessible: true},
		{Name: "Two", UUID: "22222222-2222-3333-4444-555555555555", State: virtualbox.StateRunning, CPUs: 2, MemoryMB: 2048, Accessible: true},
	}
}

func TestModelLoadAndSelection(t *testing.T) {
	m := NewModel(virtualbox.NewFakeClient(testMachines()), Options{Refresh: time.Hour})
	updated, _ := m.Update(machinesLoadedMsg{machines: testMachines()})
	m = updated.(Model)
	if len(m.machines) != 2 || m.selected != 0 {
		t.Fatalf("bad load: %#v", m)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m = updated.(Model)
	if m.selected != 1 || m.selectedID != testMachines()[1].UUID {
		t.Fatalf("selection not moved: %d %s", m.selected, m.selectedID)
	}
	updated, _ = m.Update(machinesLoadedMsg{machines: []virtualbox.Machine{testMachines()[1], testMachines()[0]}})
	m = updated.(Model)
	if vm, _ := m.selectedMachine(); vm.UUID != testMachines()[1].UUID {
		t.Fatalf("selection not preserved: %#v", vm)
	}
}

func TestModelConfirmationCancelAndConfirm(t *testing.T) {
	f := virtualbox.NewFakeClient(testMachines())
	m := NewModel(f, Options{Refresh: time.Hour})
	updated, _ := m.Update(machinesLoadedMsg{machines: testMachines()})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	m = updated.(Model)
	if m.dialog == nil {
		t.Fatal("expected confirmation dialog")
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.dialog != nil {
		t.Fatal("dialog not cancelled")
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("x")})
	m = updated.(Model)
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	m = updated.(Model)
	if cmd == nil || !m.actioning[testMachines()[1].UUID] {
		t.Fatal("expected action command and in-progress state")
	}
}

func TestModelActionErrorAndRefresh(t *testing.T) {
	m := NewModel(virtualbox.NewFakeClient(testMachines()), Options{Refresh: time.Hour})
	updated, _ := m.Update(machinesLoadedMsg{machines: testMachines()})
	m = updated.(Model)
	updated, _ = m.Update(actionDoneMsg{action: virtualbox.ActionStart, machine: testMachines()[0], err: errors.New("boom")})
	m = updated.(Model)
	if m.notify.kind != NotifyError {
		t.Fatalf("expected error notification, got %#v", m.notify)
	}
	updated, cmd := m.Update(actionDoneMsg{action: virtualbox.ActionStart, machine: testMachines()[0]})
	m = updated.(Model)
	if m.notify.kind != NotifySuccess || !m.refreshing || cmd == nil {
		t.Fatalf("expected success and refresh: %#v", m)
	}
}

func TestModelSearch(t *testing.T) {
	m := NewModel(virtualbox.NewFakeClient(testMachines()), Options{Refresh: time.Hour})
	updated, _ := m.Update(machinesLoadedMsg{machines: testMachines()})
	m = updated.(Model)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	m = updated.(Model)
	for _, r := range "two" {
		updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		m = updated.(Model)
	}
	if got := len(m.filteredMachines()); got != 1 {
		t.Fatalf("filtered=%d", got)
	}
}
