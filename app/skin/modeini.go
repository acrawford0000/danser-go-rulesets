package skin

import (
	"bufio"
	"os"
	"strings"
)

// ModeINI reads one ruleset (and, for Mania, one key count) from the selected
// skin. Repeated Mania sections must be kept separate.
func ModeINI(section, keyCount string) map[string]string {
	checkInit()
	for _, media := range []Source{SKIN, FALLBACK} {
		files := skinPathCache
		if media == FALLBACK {
			files = fallbackPathCache
		}
		if files == nil {
			continue
		}
		path, err := files.GetFile("skin.ini")
		if err != nil {
			continue
		}
		file, err := os.Open(path)
		if err != nil {
			continue
		}
		values := readModeINI(bufio.NewScanner(file), section, keyCount)
		file.Close()
		if len(values) > 0 {
			return values
		}
	}
	return nil
}

func readModeINI(scanner *bufio.Scanner, section, keyCount string) map[string]string {
	var current map[string]string
	matches := func() bool { return len(current) > 0 && (keyCount == "" || current["keys"] == keyCount) }
	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\ufeff"))
		if header, ok := strings.CutPrefix(line, "["); ok {
			if matches() {
				return current
			}
			current = nil
			if strings.EqualFold(header, section+"]") {
				current = make(map[string]string)
			}
			continue
		}
		if current == nil || strings.HasPrefix(line, "//") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if ok {
			value, _, _ = strings.Cut(value, "//")
			current[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
		}
	}
	if matches() {
		return current
	}
	return nil
}
