package apt

import "strings"

type fieldValue struct {
	single string
	full   string
}

// parseDebControlStanzas parses output like `apt-cache show`, which is a series of stanzas
// separated by blank lines. Each stanza is Key: Value with possible multiline continuation.
func parseDebControlStanzas(s string) []map[string]fieldValue {
	lines := strings.Split(s, "\n")
	stanzas := make([]map[string]fieldValue, 0, 2)

	cur := map[string]fieldValue{}
	var curKey string
	var curBuf strings.Builder

	flushField := func() {
		if curKey == "" {
			return
		}
		full := strings.TrimRight(curBuf.String(), "\n")
		single := full
		if i := strings.IndexByte(single, '\n'); i >= 0 {
			single = single[:i]
		}
		cur[curKey] = fieldValue{single: strings.TrimSpace(single), full: strings.TrimSpace(full)}
		curKey = ""
		curBuf.Reset()
	}

	flushStanza := func() {
		flushField()
		if len(cur) > 0 {
			stanzas = append(stanzas, cur)
		}
		cur = map[string]fieldValue{}
	}

	for _, raw := range lines {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" {
			flushStanza()
			continue
		}

		if len(line) > 0 && (line[0] == ' ' || line[0] == '\t') {
			if curKey != "" {
				curBuf.WriteByte('\n')
				curBuf.WriteString(strings.TrimLeft(line, " \t"))
			}
			continue
		}

		flushField()
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		curKey = strings.TrimSpace(k)
		curBuf.WriteString(strings.TrimSpace(v))
	}

	flushStanza()
	return stanzas
}

func firstNonEmpty(v fieldValue, def string) string {
	if v.single != "" {
		return v.single
	}
	if v.full != "" {
		return v.full
	}
	return def
}
