package collect

import (
	"os"
	"strings"
)

// ParseOSRelease returns the operating system as "<id> <version>", for example
// "debian 13.8". The version is the point release when the distro provides one,
// then VERSION_ID, then VERSION. A file with no id falls back to PRETTY_NAME.
func ParseOSRelease(text string) string {
	vals := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		vals[key] = unquoteOSRelease(val)
	}
	version := vals["DEBIAN_VERSION_FULL"]
	if version == "" {
		version = vals["VERSION_ID"]
	}
	if version == "" {
		version = vals["VERSION"]
	}
	id := strings.ToLower(vals["ID"])
	if id != "" && version != "" {
		return id + " " + version
	}
	if id != "" {
		return id
	}
	if pretty := vals["PRETTY_NAME"]; pretty != "" {
		return pretty
	}
	if name := vals["NAME"]; name != "" && version != "" {
		return name + " " + version
	}
	if name := vals["NAME"]; name != "" {
		return name
	}
	return version
}

// ReadOSVersion reads path. The default /etc/os-release falls back to /usr/lib/os-release.
func ReadOSVersion(path string) string {
	if path == "" {
		path = "/etc/os-release"
	}
	text, err := os.ReadFile(path)
	if err != nil && path == "/etc/os-release" {
		text, err = os.ReadFile("/usr/lib/os-release")
	}
	if err != nil {
		return ""
	}
	return ParseOSRelease(string(text))
}

func unquoteOSRelease(val string) string {
	val = strings.TrimSpace(val)
	if len(val) < 2 || val[0] != '"' || val[len(val)-1] != '"' {
		return val
	}
	var b strings.Builder
	esc := false
	for _, r := range val[1 : len(val)-1] {
		if esc {
			b.WriteRune(r)
			esc = false
			continue
		}
		if r == '\\' {
			esc = true
			continue
		}
		b.WriteRune(r)
	}
	if esc {
		b.WriteByte('\\')
	}
	return b.String()
}
