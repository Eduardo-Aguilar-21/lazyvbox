package virtualbox

import "testing"

func TestNormalizeState(t *testing.T) {
	for in, want := range map[string]MachineState{
		"running": StateRunning, "poweroff": StatePowerOff, "Powered Off": StatePowerOff,
		"paused": StatePaused, "saved": StateSaved, "aborted": StateAborted,
		"starting": StateStarting, "deletingSnapshot": StateDeletingSnap,
		"gurumeditation": StateGuruMeditation, "wat": StateUnknown,
	} {
		if got := NormalizeState(in); got != want {
			t.Fatalf("NormalizeState(%q)=%s want %s", in, got, want)
		}
	}
}

func TestActionPermissions(t *testing.T) {
	cases := []struct {
		state                                       MachineState
		start, shutdown, pause, resume, save, reset bool
	}{
		{StateRunning, false, true, true, false, true, true},
		{StatePowerOff, true, false, false, false, false, false},
		{StatePaused, false, true, false, true, true, true},
		{StateSaved, true, false, false, false, false, false},
		{StateAborted, true, false, false, false, false, false},
		{StateStarting, false, false, false, false, false, false},
		{StateUnknown, false, false, false, false, false, false},
	}
	for _, c := range cases {
		if c.state.CanStart() != c.start || c.state.CanShutdown() != c.shutdown || c.state.CanPause() != c.pause ||
			c.state.CanResume() != c.resume || c.state.CanSaveState() != c.save || c.state.CanReset() != c.reset {
			t.Fatalf("bad permissions for %s", c.state)
		}
	}
}
