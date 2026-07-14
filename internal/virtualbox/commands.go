package virtualbox

type Action string

const (
	ActionStart        Action = "start"
	ActionShutdownACPI Action = "acpi"
	ActionPowerOff     Action = "poweroff"
	ActionReset        Action = "reset"
	ActionPause        Action = "pause"
	ActionResume       Action = "resume"
	ActionSaveState    Action = "savestate"
)

func ValidateAction(state MachineState, action Action) error {
	switch action {
	case ActionStart:
		if state.CanStart() {
			return nil
		}
	case ActionShutdownACPI, ActionPowerOff:
		if state.CanShutdown() {
			return nil
		}
	case ActionReset:
		if state.CanReset() {
			return nil
		}
	case ActionPause:
		if state.CanPause() {
			return nil
		}
	case ActionResume:
		if state.CanResume() {
			return nil
		}
	case ActionSaveState:
		if state.CanSaveState() {
			return nil
		}
	}
	return ErrInvalidState
}
