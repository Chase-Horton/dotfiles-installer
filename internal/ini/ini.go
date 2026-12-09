// Package ini edits small ini files (/etc/wsl.conf, %USERPROFILE%\.wslconfig)
// one key at a time, leaving every other line as it was.
package ini

import "strings"

// Option is one section.key = value.
type Option struct{ Section, Key, Value string }

func (o Option) String() string { return "[" + o.Section + "] " + o.Key + "=" + o.Value }

// SetAll applies each option in turn and returns the options it changed.
func SetAll(text string, opts []Option) (string, []Option) {
	var changed []Option
	for _, o := range opts {
		var ok bool
		if text, ok = SetOption(text, o.Section, o.Key, o.Value); ok {
			changed = append(changed, o)
		}
	}
	return text, changed
}

// SetOption returns ini text with section.key = value, and whether anything
// changed. An existing key is rewritten in place; otherwise the key is added
// at the end of the section, or a new section is appended. Section and key
// names match case-insensitively; comments and other lines are kept as-is,
// and a file with CRLF line endings keeps them.
func SetOption(text, section, key, value string) (string, bool) {
	crlf := strings.Contains(text, "\r\n")
	if crlf {
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}
	out, changed := setOption(text, section, key, value)
	if crlf {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	return out, changed
}

func setOption(text, section, key, value string) (string, bool) {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if text == "" {
		lines = nil
	}
	want := key + "=" + value

	inSection, sectionEnd := false, -1 // index after the section's last non-blank line
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			inSection = strings.EqualFold(strings.TrimSpace(t[1:len(t)-1]), section)
			if inSection {
				sectionEnd = i + 1
			}
			continue
		}
		if !inSection || t == "" {
			continue
		}
		sectionEnd = i + 1 // new key goes after the section's last line, comments included
		if strings.HasPrefix(t, "#") || strings.HasPrefix(t, ";") {
			continue
		}
		k, v, ok := strings.Cut(t, "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(k), key) {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(v), value) {
			return text, false
		}
		lines[i] = want
		return strings.Join(lines, "\n") + "\n", true
	}

	if sectionEnd >= 0 { // section exists without the key
		lines = append(lines[:sectionEnd], append([]string{want}, lines[sectionEnd:]...)...)
	} else {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, "["+section+"]", want)
	}
	return strings.Join(lines, "\n") + "\n", true
}
