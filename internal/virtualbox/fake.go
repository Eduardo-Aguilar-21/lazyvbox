package virtualbox

import (
	"context"
	"fmt"
	"sync"
)

type FakeClient struct {
	mu        sync.Mutex
	VersionS  string
	Machines  []Machine
	Err       error
	Actions   []Action
	ActionErr map[Action]error
}

func NewFakeClient(machines []Machine) *FakeClient {
	cp := append([]Machine(nil), machines...)
	return &FakeClient{VersionS: "7.0.0", Machines: cp, ActionErr: map[Action]error{}}
}

func (f *FakeClient) Version(ctx context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.VersionS, f.Err
}
func (f *FakeClient) ListMachines(ctx context.Context) ([]Machine, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := append([]Machine(nil), f.Machines...)
	return cp, f.Err
}
func (f *FakeClient) Start(ctx context.Context, id string, st StartType) error {
	return f.act(ActionStart, id)
}
func (f *FakeClient) ShutdownACPI(ctx context.Context, id string) error {
	return f.act(ActionShutdownACPI, id)
}
func (f *FakeClient) PowerOff(ctx context.Context, id string) error { return f.act(ActionPowerOff, id) }
func (f *FakeClient) Reset(ctx context.Context, id string) error    { return f.act(ActionReset, id) }
func (f *FakeClient) Pause(ctx context.Context, id string) error    { return f.act(ActionPause, id) }
func (f *FakeClient) Resume(ctx context.Context, id string) error   { return f.act(ActionResume, id) }
func (f *FakeClient) SaveState(ctx context.Context, id string) error {
	return f.act(ActionSaveState, id)
}

func (f *FakeClient) act(a Action, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.ActionErr[a]; err != nil {
		return err
	}
	for i := range f.Machines {
		if f.Machines[i].UUID == id {
			f.Actions = append(f.Actions, a)
			switch a {
			case ActionStart:
				f.Machines[i].State = StateRunning
			case ActionPowerOff:
				f.Machines[i].State = StatePowerOff
			case ActionPause:
				f.Machines[i].State = StatePaused
			case ActionResume:
				f.Machines[i].State = StateRunning
			case ActionSaveState:
				f.Machines[i].State = StateSaved
			case ActionReset, ActionShutdownACPI:
			}
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrMachineNotFound, id)
}
