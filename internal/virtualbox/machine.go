package virtualbox

import "time"

type Machine struct {
	Name            string
	UUID            string
	State           MachineState
	MemoryMB        int
	CPUs            int
	OSType          string
	ConfigFile      string
	Groups          []string
	Firmware        string
	StateChangeTime time.Time
	Accessible      bool
	AccessError     string
	Extra           map[string]string
}

type MachineRef struct {
	Name string
	UUID string
}

func (m Machine) ID() string { return m.UUID }
