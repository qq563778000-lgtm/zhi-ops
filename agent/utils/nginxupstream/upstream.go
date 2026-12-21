package nginxupstream

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	serverDirectiveRe = regexp.MustCompile(`^(\s*server\s+)([^;\s]+)(.*?)(;\s*(?:#.*)?)$`)
	downTokenRe       = regexp.MustCompile(`(^|\s)down(\s|$)`)
)

// ToggleServerDown marks or clears the "down" flag on a matching Nginx upstream
// "server <targetBackend> ...;" directive while preserving indentation, weights,
// parameters, and trailing comments.
func ToggleServerDown(confContent, targetBackend string, markDown bool) (string, bool, error) {
	target := strings.TrimSpace(targetBackend)
	if target == "" {
		return confContent, false, fmt.Errorf("target backend is empty")
	}

	lineEnding := "\n"
	if strings.Contains(confContent, "\r\n") {
		lineEnding = "\r\n"
	}
	normalized := strings.ReplaceAll(confContent, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	matched := false
	changed := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		m := serverDirectiveRe.FindStringSubmatch(line)
		if len(m) != 5 {
			continue
		}
		prefix, addr, params, suffix := m[1], m[2], m[3], m[4]
		if !strings.EqualFold(addr, target) {
			continue
		}
		matched = true
		hasDown := downTokenRe.MatchString(params)
		if markDown && !hasDown {
			newParams := strings.TrimRight(params, " \t") + " down"
			lines[i] = prefix + addr + newParams + suffix
			changed = true
		} else if !markDown && hasDown {
			tokens := strings.Fields(params)
			kept := make([]string, 0, len(tokens))
			for _, tok := range tokens {
				if tok == "down" {
					continue
				}
				kept = append(kept, tok)
			}
			newParams := ""
			if len(kept) > 0 {
				newParams = " " + strings.Join(kept, " ")
			}
			lines[i] = prefix + addr + newParams + suffix
			changed = true
		}
	}

	if !matched {
		return confContent, false, fmt.Errorf("upstream server %q not found in nginx config", target)
	}
	return strings.Join(lines, lineEnding), changed, nil
}
