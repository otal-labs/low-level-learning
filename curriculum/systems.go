package curriculum

import (
	"regexp"
	"runtime"
)

// System is the one on which the lessons are read and run, where that makes a difference: "mac", whose compiler is Apple's, "windows", or empty.
var System = map[string]string{"darwin": "mac", "windows": "windows"}[runtime.GOOS]

// OnMac says whether that is a Mac.
func OnMac() bool { return System == "mac" }

var names = map[string]string{"mac": "On a Mac", "windows": "On Windows"}

var (
	note    = regexp.MustCompile(`(?m)^<!-- (mac|windows): (.+) -->$`)
	outputs = regexp.MustCompile("(?m)^```output((?: (?:mac|windows)=other)+)$")
	expects = regexp.MustCompile("(?m)^(```(?:c|cpp)) (\\w+)((?: (?:mac|windows)=\\w+)+)$")
	instead = regexp.MustCompile(`(mac|windows)=(\w+)`)
)

// forSystem makes a lesson's text that for one system. A line `<!-- mac: … -->` or `<!-- windows: … -->` is a note for that system only, and a program
// that ends differently there has `mac=` or `windows=` behind what it does elsewhere, as in "```c crash mac=run". "```output mac=other" is an output that
// is another one there, so it is shown as an example and not compared. The number of lines stays.
func forSystem(text, system string) string {
	text = note.ReplaceAllStringFunc(text, func(line string) string {
		if m := note.FindStringSubmatch(line); m[1] == system {
			return "**" + names[system] + ":** " + m[2]
		}

		return ""
	})
	text = outputs.ReplaceAllStringFunc(text, func(line string) string {
		if _, ok := insteadOn(line, system); ok {
			return "```"
		}

		return "```output"
	})

	return expects.ReplaceAllStringFunc(text, func(line string) string {
		m := expects.FindStringSubmatch(line)
		if other, ok := insteadOn(m[3], system); ok {
			return m[1] + " " + other
		}

		return m[1] + " " + m[2]
	})
}

func insteadOn(line, system string) (string, bool) {
	for _, m := range instead.FindAllStringSubmatch(line, -1) {
		if m[1] == system {
			return m[2], true
		}
	}

	return "", false
}
