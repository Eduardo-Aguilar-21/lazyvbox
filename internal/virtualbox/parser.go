package virtualbox

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func ParseListVMs(input string) ([]MachineRef, []error) {
	var refs []MachineRef
	var errs []error
	sc := bufio.NewScanner(strings.NewReader(input))
	for lineNo := 1; sc.Scan(); lineNo++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		ref, err := parseVMLine(line)
		if err != nil {
			errs = append(errs, fmt.Errorf("line %d: %w", lineNo, err))
			continue
		}
		refs = append(refs, ref)
	}
	if err := sc.Err(); err != nil {
		errs = append(errs, err)
	}
	return refs, errs
}

func parseVMLine(line string) (MachineRef, error) {
	if !strings.HasPrefix(line, "\"") {
		return MachineRef{}, fmt.Errorf("%w: missing quoted VM name", ErrParse)
	}
	i := 1
	escaped := false
	for i < len(line) {
		r, size := utf8.DecodeRuneInString(line[i:])
		if r == utf8.RuneError && size == 1 {
			return MachineRef{}, fmt.Errorf("%w: invalid utf8", ErrParse)
		}
		if escaped {
			escaped = false
			i += size
			continue
		}
		if r == '\\' {
			escaped = true
			i += size
			continue
		}
		if r == '"' {
			break
		}
		i += size
	}
	if i >= len(line) || line[i] != '"' {
		return MachineRef{}, fmt.Errorf("%w: unterminated VM name", ErrParse)
	}
	nameRaw := line[:i+1]
	name, err := strconv.Unquote(nameRaw)
	if err != nil {
		return MachineRef{}, fmt.Errorf("%w: %v", ErrParse, err)
	}
	rest := strings.TrimSpace(line[i+1:])
	if !strings.HasPrefix(rest, "{") || !strings.HasSuffix(rest, "}") {
		return MachineRef{}, fmt.Errorf("%w: UUID must be enclosed in braces", ErrParse)
	}
	uuid := strings.TrimSuffix(strings.TrimPrefix(rest, "{"), "}")
	if !validUUID(uuid) {
		return MachineRef{}, fmt.Errorf("%w: invalid UUID %q", ErrParse, uuid)
	}
	return MachineRef{Name: name, UUID: uuid}, nil
}

func ParseMachineInfo(input string) (Machine, []error) {
	kv, errs := ParseMachineReadable(input)
	m := Machine{State: StateUnknown, Accessible: true, Extra: map[string]string{}}
	known := map[string]bool{}
	get := func(k string) string {
		known[k] = true
		return kv[k]
	}
	m.Name = get("name")
	m.UUID = get("UUID")
	m.ConfigFile = get("CfgFile")
	m.OSType = get("ostype")
	m.Firmware = get("firmware")
	m.State = NormalizeState(get("VMState"))
	if m.State == StateInaccessible {
		m.Accessible = false
	}
	m.AccessError = firstNonEmpty(get("accessError"), get("VMStateError"), get("error"))
	if m.AccessError != "" {
		m.Accessible = false
	}
	if groups := get("groups"); groups != "" {
		m.Groups = splitGroups(groups)
	}
	if mem := get("memory"); mem != "" {
		if n, err := strconv.Atoi(mem); err == nil {
			m.MemoryMB = n
		} else {
			errs = append(errs, fmt.Errorf("%w: invalid memory %q", ErrParse, mem))
		}
	}
	if cpus := get("cpus"); cpus != "" {
		if n, err := strconv.Atoi(cpus); err == nil {
			m.CPUs = n
		} else {
			errs = append(errs, fmt.Errorf("%w: invalid cpus %q", ErrParse, cpus))
		}
	}
	if ts := get("VMStateChangeTime"); ts != "" {
		if t, err := parseVBoxTime(ts); err == nil {
			m.StateChangeTime = t
		} else {
			errs = append(errs, fmt.Errorf("%w: invalid VMStateChangeTime %q", ErrParse, ts))
		}
	}
	for k, v := range kv {
		if !known[k] {
			m.Extra[k] = v
		}
	}
	return m, errs
}

func ParseMachineReadable(input string) (map[string]string, []error) {
	out := map[string]string{}
	var errs []error
	sc := bufio.NewScanner(strings.NewReader(input))
	for lineNo := 1; sc.Scan(); lineNo++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			errs = append(errs, fmt.Errorf("line %d: %w: missing '='", lineNo, ErrParse))
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if strings.HasPrefix(v, "\"") && strings.HasSuffix(v, "\"") && len(v) >= 2 {
			if unq, err := strconv.Unquote(v); err == nil {
				v = unq
			} else {
				errs = append(errs, fmt.Errorf("line %d: %w: %v", lineNo, ErrParse, err))
				v = strings.Trim(v, "\"")
			}
		}
		out[k] = v
	}
	if err := sc.Err(); err != nil {
		errs = append(errs, err)
	}
	return out, errs
}

func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

func splitGroups(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseVBoxTime(s string) (time.Time, error) {
	layouts := []string{
		"2006-01-02T15:04:05.000000000",
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
	}
	var last error
	for _, layout := range layouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t, nil
		}
		last = err
	}
	return time.Time{}, last
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
