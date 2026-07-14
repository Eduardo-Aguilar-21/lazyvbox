package virtualbox

import (
	"os"
	"strings"
	"testing"
)

func TestParseListVMs(t *testing.T) {
	input := strings.Join([]string{
		`"Normal" {aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee}`,
		`"Name With Spaces" {11111111-2222-3333-4444-555555555555}`,
		`"Symbols !@#$" {22222222-2222-3333-4444-555555555555}`,
		``,
		`invalid`,
		`"Bad" {not-a-uuid}`,
		`"Name with \"quotes\"" {33333333-2222-3333-4444-555555555555}`,
	}, "\n")
	refs, errs := ParseListVMs(input)
	if len(refs) != 4 {
		t.Fatalf("refs=%d errs=%v", len(refs), errs)
	}
	if refs[3].Name != `Name with "quotes"` {
		t.Fatalf("escaped name parsed as %q", refs[3].Name)
	}
	if len(errs) != 2 {
		t.Fatalf("expected 2 invalid line errors, got %d: %v", len(errs), errs)
	}
}

func TestParseListVMsFixture(t *testing.T) {
	b, err := os.ReadFile("../../testdata/list_vms.txt")
	if err != nil {
		t.Fatal(err)
	}
	refs, errs := ParseListVMs(string(b))
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(refs) != 3 || refs[1].Name != "Kali Linux" {
		t.Fatalf("unexpected refs: %#v", refs)
	}
}

func TestParseMachineInfoFixtures(t *testing.T) {
	tests := []struct {
		file  string
		state MachineState
	}{
		{"../../testdata/showvminfo_running.txt", StateRunning},
		{"../../testdata/showvminfo_poweroff.txt", StatePowerOff},
		{"../../testdata/showvminfo_paused.txt", StatePaused},
		{"../../testdata/showvminfo_saved.txt", StateSaved},
		{"../../testdata/showvminfo_inaccessible.txt", StateInaccessible},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			b, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}
			m, errs := ParseMachineInfo(string(b))
			if m.State != tt.state {
				t.Fatalf("state=%s errors=%v machine=%#v", m.State, errs, m)
			}
			if tt.state == StateInaccessible && m.Accessible {
				t.Fatal("inaccessible VM marked accessible")
			}
		})
	}
}

func TestParseMachineInfoEdgeCases(t *testing.T) {
	input := `name=""
memory=bad
cpus=nope
VMState="does-not-exist"
VMStateChangeTime="not-a-date"
unknown="value=with=equals"
empty=
`
	m, errs := ParseMachineInfo(input)
	if m.State != StateUnknown {
		t.Fatalf("state=%s", m.State)
	}
	if m.Extra["unknown"] != "value=with=equals" || m.Extra["empty"] != "" {
		t.Fatalf("extra not preserved: %#v", m.Extra)
	}
	if len(errs) != 3 {
		t.Fatalf("expected integer/date errors, got %d: %v", len(errs), errs)
	}
}
