package curriculum

import (
	"regexp"
	"runtime"
)

// OnMac says whether the lessons are read and run on a Mac, where the compiler is Apple's.
var OnMac = runtime.GOOS == "darwin"

var (
	macNote   = regexp.MustCompile(`(?m)^<!-- mac: (.+) -->$`)
	macOutput = regexp.MustCompile("(?m)^```output mac=other$")
	macExpect = regexp.MustCompile("(?m)^(```(?:c|cpp)) (\\w+) mac=(\\w+)$")
)

// forMac makes a lesson's text that for a Mac or for the others. A line `<!-- mac: … -->` is a note for a Mac only, and a program that ends
// differently there has `mac=` behind what it does elsewhere, as in "```c crash mac=run". "```output mac=other" is an output that is another one there, so it is
// shown as an example and not compared. The number of lines stays.
func forMac(text string, mac bool) string {
	if mac {
		text = macOutput.ReplaceAllString(text, "```")

		return macExpect.ReplaceAllString(macNote.ReplaceAllString(text, "**On a Mac:** $1"), "$1 $3")
	}
	text = macOutput.ReplaceAllString(text, "```output")

	return macExpect.ReplaceAllString(macNote.ReplaceAllString(text, ""), "$1 $2")
}
