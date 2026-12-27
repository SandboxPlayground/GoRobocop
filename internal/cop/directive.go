package cop

import (
	"go/ast"
	"go/token"
	"sort"
	"strings"
)

const directivePrefix = "gorobocop:"

type directiveAction int

const (
	actionDisable directiveAction = iota
	actionEnable
)

type parsedDirective struct {
	line       int
	action     directiveAction
	targets    []string
	isTrailing bool
}

type blockEvent struct {
	line   int
	action directiveAction
	target string
}

type openDisable struct {
	line   int
	target string
}

// Directives tracks inline // gorobocop:disable and // gorobocop:enable comments for a file.
type Directives struct {
	lineRules   map[int][]string
	blockEvents []blockEvent
}

// IsDirectiveComment reports whether a comment line is a GoRobocop inline directive.
func IsDirectiveComment(text string) bool {
	trimmed := strings.TrimSpace(strings.TrimPrefix(text, "//"))
	return strings.HasPrefix(trimmed, directivePrefix+"disable") ||
		strings.HasPrefix(trimmed, directivePrefix+"enable")
}

// ParseDirectives extracts inline suppression directives from a parsed Go file's comments.
func ParseDirectives(fset *token.FileSet, file *ast.File, lines []string) *Directives {
	dirs := &Directives{
		lineRules: make(map[int][]string),
	}
	if file == nil {
		return dirs
	}

	raw := collectDirectives(fset, file, lines)
	if len(raw) == 0 {
		return dirs
	}

	sort.Slice(raw, func(i, j int) bool {
		return raw[i].line < raw[j].line
	})

	standaloneLines := make(map[int]bool, len(raw))
	for _, d := range raw {
		if !d.isTrailing {
			standaloneLines[d.line] = true
		}
	}

	classifyDirectives(dirs, raw, standaloneLines)
	sort.Slice(dirs.blockEvents, func(i, j int) bool {
		return dirs.blockEvents[i].line < dirs.blockEvents[j].line
	})
	return dirs
}

// IsDisabled reports whether copName is suppressed on the given 1-based source line.
func (d *Directives) IsDisabled(copName string, line int) bool {
	if d == nil {
		return false
	}
	for _, target := range d.lineRules[line] {
		if matchesTarget(target, copName) {
			return true
		}
	}

	disabled := false
	for _, ev := range d.blockEvents {
		if ev.line > line {
			break
		}
		if matchesTarget(ev.target, copName) {
			disabled = ev.action == actionDisable
		}
	}
	return disabled
}

func collectDirectives(fset *token.FileSet, file *ast.File, lines []string) []parsedDirective {
	var result []parsedDirective
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if !strings.HasPrefix(comment.Text, "//") {
				continue
			}
			action, targets, ok := parseDirectiveText(comment.Text)
			if !ok {
				continue
			}
			pos := fset.PositionFor(comment.Pos(), false)
			result = append(result, parsedDirective{
				line:       pos.Line,
				action:     action,
				targets:    targets,
				isTrailing: isTrailingComment(lines, pos.Line, pos.Column),
			})
		}
	}
	return result
}

func parseDirectiveText(text string) (directiveAction, []string, bool) {
	body := strings.TrimSpace(strings.TrimPrefix(text, "//"))
	var action directiveAction
	var rest string

	switch {
	case strings.HasPrefix(body, directivePrefix+"disable"):
		action = actionDisable
		rest = strings.TrimPrefix(body, directivePrefix+"disable")
	case strings.HasPrefix(body, directivePrefix+"enable"):
		action = actionEnable
		rest = strings.TrimPrefix(body, directivePrefix+"enable")
	default:
		return 0, nil, false
	}

	if rest == "" || (rest[0] != ' ' && rest[0] != '\t') {
		return 0, nil, false
	}
	if idx := strings.Index(rest, "--"); idx >= 0 {
		rest = rest[:idx]
	}

	parts := strings.Split(rest, ",")
	targets := make([]string, 0, len(parts))
	for _, part := range parts {
		if name := strings.TrimSpace(part); name != "" {
			targets = append(targets, name)
		}
	}
	if len(targets) == 0 {
		return 0, nil, false
	}
	return action, targets, true
}

func isTrailingComment(lines []string, line, col int) bool {
	if line < 1 || line > len(lines) || col <= 1 {
		return false
	}
	srcLine := lines[line-1]
	prefixEnd := min(col-1, len(srcLine))
	return strings.TrimSpace(srcLine[:prefixEnd]) != ""
}

func classifyDirectives(dirs *Directives, raw []parsedDirective, standaloneLines map[int]bool) {
	var open []openDisable

	for _, d := range raw {
		if d.isTrailing {
			if d.action == actionDisable {
				dirs.lineRules[d.line] = append(dirs.lineRules[d.line], d.targets...)
			}
			continue
		}

		if d.action == actionDisable {
			for _, target := range d.targets {
				open = append(open, openDisable{line: d.line, target: target})
			}
			continue
		}

		for _, target := range d.targets {
			open = applyStandaloneEnable(dirs, open, d.line, target)
		}
	}

	// Any standalone disable never closed by a matching enable suppresses only the next code line.
	for _, unmatched := range open {
		targetLine := nextTargetLine(unmatched.line, standaloneLines)
		dirs.lineRules[unmatched.line] = append(dirs.lineRules[unmatched.line], unmatched.target)
		dirs.lineRules[targetLine] = append(dirs.lineRules[targetLine], unmatched.target)
	}
}

func applyStandaloneEnable(
	dirs *Directives,
	open []openDisable,
	enableLine int,
	enableTarget string,
) []openDisable {
	// Look for the most recent open disable matching enableTarget or an enclosing "all".
	for i := len(open) - 1; i >= 0; i-- {
		if open[i].target == enableTarget {
			dirs.blockEvents = append(dirs.blockEvents,
				blockEvent{line: open[i].line, action: actionDisable, target: open[i].target},
				blockEvent{line: enableLine, action: actionEnable, target: enableTarget},
			)
			return append(open[:i], open[i+1:]...)
		}
		if open[i].target == "all" && enableTarget != "all" {
			// Partial re-enable inside an active `disable all` block; keep `disable all` open.
			dirs.blockEvents = append(dirs.blockEvents,
				blockEvent{line: enableLine, action: actionEnable, target: enableTarget},
			)
			return open
		}
	}

	if enableTarget == "all" && len(open) > 0 {
		for _, entry := range open {
			dirs.blockEvents = append(dirs.blockEvents,
				blockEvent{line: entry.line, action: actionDisable, target: entry.target},
			)
		}
		dirs.blockEvents = append(dirs.blockEvents,
			blockEvent{line: enableLine, action: actionEnable, target: "all"},
		)
		return nil
	}
	return open
}

func nextTargetLine(startLine int, standaloneLines map[int]bool) int {
	line := startLine + 1
	for standaloneLines[line] {
		line++
	}
	return line
}

func matchesTarget(target, copName string) bool {
	if target == "all" || target == copName {
		return true
	}
	return strings.HasPrefix(copName, target+"/")
}
