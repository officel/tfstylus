package app

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiCyan   = "\x1b[36m"
	ansiGray   = "\x1b[90m"
)

var logLevelColors = map[string]string{
	"INFO":  ansiCyan,
	"DEBUG": ansiYellow,
	"TRACE": ansiGray,
}

type colorizer struct {
	enabled bool
}

func newColorizer(writer io.Writer, noColor bool) colorizer {
	return colorizer{
		enabled: shouldColorize(isTerminalWriter(writer), noColor, os.Getenv),
	}
}

func isTerminalWriter(writer io.Writer) bool {
	file, ok := writer.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func shouldColorize(isTTY, noColor bool, getenv func(string) string) bool {
	if !isTTY || noColor {
		return false
	}
	if getenv == nil {
		return true
	}
	if getenv("NO_COLOR") != "" {
		return false
	}
	if getenv("TERM") == "dumb" {
		return false
	}
	return true
}

func (c colorizer) paint(code, text string) string {
	if !c.enabled || code == "" || text == "" {
		return text
	}
	return code + text + ansiReset
}

func (c colorizer) diffHeader(line string) string {
	return c.paint(ansiBold, line)
}

func (c colorizer) diff(unified string) string {
	if !c.enabled || unified == "" {
		return unified
	}
	lines := strings.Split(unified, "\n")
	for index, line := range lines {
		switch {
		case strings.HasPrefix(line, "--- "), strings.HasPrefix(line, "+++ "):
			lines[index] = c.paint(ansiBold, line)
		case strings.HasPrefix(line, "@@ "):
			lines[index] = c.paint(ansiCyan, line)
		case strings.HasPrefix(line, "+"):
			lines[index] = c.paint(ansiGreen, line)
		case strings.HasPrefix(line, "-"):
			lines[index] = c.paint(ansiRed, line)
		}
	}
	return strings.Join(lines, "\n")
}

func (c colorizer) planRename(name, toName, rule, reason string) string {
	return fmt.Sprintf("%s: rename to %s %s %s", c.paint(ansiBold, name), c.paint(ansiCyan, toName), c.paint(ansiCyan, "["+rule+"]"), reason)
}

func (c colorizer) planChange(name string, line, column int, rule, reason string) string {
	location := fmt.Sprintf("%s:%d:%d", name, line, column)
	return fmt.Sprintf("%s: %s: %s", c.paint(ansiBold, location), c.paint(ansiCyan, rule), reason)
}

func (c colorizer) planWarning(location, reason string) string {
	return fmt.Sprintf("%s: %s", c.paint(ansiBold, location), c.paint(ansiYellow, "warning: skipped: "+reason))
}

func (c colorizer) logLine(level, message string) string {
	tag := "[" + level + "]"
	if code, ok := logLevelColors[level]; ok {
		tag = c.paint(code, tag)
	}
	return tag + " " + message
}
