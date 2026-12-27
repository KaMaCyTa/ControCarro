//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package pluginloader

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

func ParseSimpleYAML(text string) map[string]interface{} {
	text = strings.TrimPrefix(text, "\xef\xbb\xbf")
	root := make(map[string]interface{})

	type frame struct {
		indent int
		m      map[string]interface{}
		listK  string
	}
	stack := []frame{{indent: -1, m: root}}

	lines := strings.Split(text, "\n")
	for _, rawLine := range lines {
		line := strings.TrimRight(rawLine, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		indent := countIndent(line)

		if strings.HasPrefix(trimmed, "- ") || trimmed == "-" {
			for len(stack) > 1 && indent < stack[len(stack)-1].indent {
				stack = stack[:len(stack)-1]
			}
			cur := &stack[len(stack)-1]
			if cur.listK != "" {
				valStr := strings.TrimSpace(strings.TrimPrefix(trimmed, "-"))
				arr, _ := cur.m[cur.listK].([]interface{})
				arr = append(arr, parseYAMLScalar(valStr))
				cur.m[cur.listK] = arr
			}
			continue
		}

		colon := strings.IndexByte(trimmed, ':')
		if colon <= 0 {
			continue
		}
		key := strings.TrimSpace(trimmed[:colon])
		valPart := strings.TrimSpace(trimmed[colon+1:])

		for len(stack) > 1 && indent <= stack[len(stack)-1].indent {
			stack = stack[:len(stack)-1]
		}
		parent := &stack[len(stack)-1]
		parent.listK = ""

		if valPart == "" || strings.HasPrefix(valPart, "#") {
			child := make(map[string]interface{})
			parent.m[key] = child
			parent.listK = key
			stack = append(stack, frame{indent: indent, m: child})
			continue
		}
		valPart = stripYAMLInlineComment(valPart)
		parent.m[key] = parseYAMLScalar(valPart)
	}

	return root
}

func countIndent(line string) int {
	n := 0
	for i := 0; i < len(line); i++ {
		if line[i] == ' ' {
			n++
		} else if line[i] == '\t' {
			n += 2
		} else {
			break
		}
	}
	return n
}

func stripYAMLInlineComment(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') {
		q := s[0]
		for i := 1; i < len(s); i++ {
			if s[i] == '\\' && q == '"' {
				i++
				continue
			}
			if s[i] == q {
				return s[:i+1]
			}
		}
		return s
	}
	if idx := strings.Index(s, " #"); idx >= 0 {
		return strings.TrimSpace(s[:idx])
	}
	return s
}

func parseYAMLScalar(raw string) interface{} {
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" || s == "~" {
		return nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if uq, err := strconv.Unquote(s); err == nil {
			return uq
		}
		return s[1 : len(s)-1]
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'")
	}

	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if inner == "" {
			return []interface{}{}
		}
		parts := strings.Split(inner, ",")
		out := make([]interface{}, 0, len(parts))
		for _, p := range parts {
			out = append(out, parseYAMLScalar(p))
		}
		return out
	}
	switch strings.ToLower(s) {
	case "true", "yes", "on":
		return true
	case "false", "no", "off":
		return false
	}
	if iv, err := strconv.ParseInt(s, 10, 64); err == nil {
		return iv
	}
	if fv, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(fv) && !math.IsInf(fv, 0) {
		return fv
	}
	return s
}

func MarshalSimpleYAML(m map[string]interface{}) string {
	var b strings.Builder
	writeYAMLMap(&b, m, 0)
	return b.String()
}

func writeYAMLMap(b *strings.Builder, m map[string]interface{}, indent int) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	pad := strings.Repeat("  ", indent)
	for _, k := range keys {
		v := m[k]
		switch x := v.(type) {
		case map[string]interface{}:
			b.WriteString(pad + k + ":\n")
			writeYAMLMap(b, x, indent+1)
		case []interface{}:
			if len(x) == 0 {
				b.WriteString(pad + k + ": []\n")
				continue
			}
			b.WriteString(pad + k + ":\n")
			for _, item := range x {
				b.WriteString(pad + "  - " + formatYAMLScalar(item) + "\n")
			}
		default:
			b.WriteString(pad + k + ": " + formatYAMLScalar(v) + "\n")
		}
	}
}

func formatYAMLScalar(v interface{}) string {
	if v == nil {
		return "null"
	}
	switch x := v.(type) {
	case bool:
		if x {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'g', 12, 64)
	case string:
		return strconv.Quote(x)
	default:
		return strconv.Quote(fmt.Sprint(v))
	}
}
