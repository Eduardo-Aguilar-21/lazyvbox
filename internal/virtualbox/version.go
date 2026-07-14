package virtualbox

import "strings"

func MajorVersion(version string) string {
	if version == "" {
		return "VirtualBox"
	}
	if i := strings.IndexAny(version, "r_"); i > 0 {
		return "VirtualBox " + version[:i]
	}
	return "VirtualBox " + version
}
