package virtualbox

import "strings"

type MachineState string

const (
	StateRunning        MachineState = "running"
	StatePowerOff       MachineState = "poweroff"
	StatePaused         MachineState = "paused"
	StateSaved          MachineState = "saved"
	StateAborted        MachineState = "aborted"
	StateStuck          MachineState = "stuck"
	StateStarting       MachineState = "starting"
	StateStopping       MachineState = "stopping"
	StateSaving         MachineState = "saving"
	StateRestoring      MachineState = "restoring"
	StateSnapshotting   MachineState = "snapshotting"
	StateDeletingSnap   MachineState = "deletingSnapshot"
	StateSettingUp      MachineState = "settingUp"
	StateTeleporting    MachineState = "teleporting"
	StateLiveSnapshot   MachineState = "liveSnapshotting"
	StateGuruMeditation MachineState = "gurumeditation"
	StateInaccessible   MachineState = "inaccessible"
	StateUnknown        MachineState = "unknown"
)

func NormalizeState(s string) MachineState {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "running":
		return StateRunning
	case "poweroff", "poweredoff", "powered off":
		return StatePowerOff
	case "paused":
		return StatePaused
	case "saved":
		return StateSaved
	case "aborted":
		return StateAborted
	case "stuck":
		return StateStuck
	case "starting":
		return StateStarting
	case "stopping":
		return StateStopping
	case "saving":
		return StateSaving
	case "restoring":
		return StateRestoring
	case "snapshotting":
		return StateSnapshotting
	case "deletingsnapshot":
		return StateDeletingSnap
	case "settingup":
		return StateSettingUp
	case "teleporting":
		return StateTeleporting
	case "livesnapshotting":
		return StateLiveSnapshot
	case "gurumeditation":
		return StateGuruMeditation
	case "inaccessible":
		return StateInaccessible
	default:
		return StateUnknown
	}
}

func (s MachineState) String() string     { return string(s) }
func (s MachineState) IsRunning() bool    { return s == StateRunning }
func (s MachineState) IsPoweredOff() bool { return s == StatePowerOff }
func (s MachineState) IsPaused() bool     { return s == StatePaused }
func (s MachineState) IsTransition() bool {
	switch s {
	case StateStarting, StateStopping, StateSaving, StateRestoring, StateSnapshotting, StateDeletingSnap, StateSettingUp, StateTeleporting, StateLiveSnapshot:
		return true
	default:
		return false
	}
}
func (s MachineState) CanStart() bool {
	return s == StatePowerOff || s == StateSaved || s == StateAborted
}
func (s MachineState) CanShutdown() bool  { return s == StateRunning || s == StatePaused }
func (s MachineState) CanPause() bool     { return s == StateRunning }
func (s MachineState) CanResume() bool    { return s == StatePaused }
func (s MachineState) CanSaveState() bool { return s == StateRunning || s == StatePaused }
func (s MachineState) CanReset() bool {
	return s == StateRunning || s == StatePaused || s == StateStuck || s == StateGuruMeditation
}

func (s MachineState) Display() string {
	switch s {
	case StateRunning:
		return "Running"
	case StatePowerOff:
		return "Powered Off"
	case StatePaused:
		return "Paused"
	case StateSaved:
		return "Saved"
	case StateAborted:
		return "Aborted"
	case StateInaccessible:
		return "Inaccessible"
	case StateGuruMeditation:
		return "Guru Meditation"
	default:
		if s.IsTransition() {
			return "Transition"
		}
		return "Unknown"
	}
}
