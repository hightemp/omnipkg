package flatpak

import (
	"bufio"
	"bytes"
	"regexp"
	"strings"
)

// parseColumnsTSV parses flatpak outputs produced with `--columns=...`.
// In practice these are tab-separated. We keep it tolerant.
func parseColumnsTSV(out []byte) [][]string {
	rows := make([][]string, 0, 128)

	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		cols := splitColumns(line)
		if len(cols) == 0 {
			continue
		}
		rows = append(rows, cols)
	}
	return rows
}

var multiSpace = regexp.MustCompile(`\s{2,}`)

func splitColumns(line string) []string {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	if !strings.Contains(line, "\t") {
		if multiSpace.MatchString(line) {
			parts := multiSpace.Split(line, -1)
			out := make([]string, 0, len(parts))
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if p != "" {
					out = append(out, p)
				}
			}
			return out
		}
		return []string{line}
	}
	parts := strings.Split(line, "\t")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	// trim trailing empty columns
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

func parseKeyValueIndented(out []byte) map[string]string {
	res := map[string]string{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := strings.TrimSpace(strings.TrimRight(sc.Text(), "\r"))
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k != "" {
			res[k] = v
		}
	}
	return res
}
