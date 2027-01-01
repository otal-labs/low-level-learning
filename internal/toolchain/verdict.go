package toolchain

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"syscall"
)

// Miss is what kind of mistake a failed check shows, for the page to answer to.
type Miss string

// The kinds. Far is everything that has little in common with what was asked for.
const (
	Endless  Miss = "endless"
	Waiting  Miss = "waiting"
	Crashed  Miss = "crashed"
	Exited   Miss = "exited"
	Silent   Miss = "silent"
	Lines    Miss = "lines"
	Spaces   Miss = "spaces"
	Capitals Miss = "capitals"
	Value    Miss = "value"
	Far      Miss = "far"
)

// signals are what ends a program without a sanitizer, and some that no sanitizer looks at.
var signals = map[syscall.Signal]string{
	syscall.SIGSEGV: "It used memory that is not its own, and the system stopped it.",
	syscall.SIGBUS:  "It used memory that is not there, and the system stopped it.",
	syscall.SIGFPE:  "It was stopped while it divided whole numbers. Is it a division by zero?",
	syscall.SIGABRT: "It was aborted. What it printed last may say why.",
	syscall.SIGPIPE: "It wrote into a pipe or a connection whose other end was closed already, and was stopped for it.",
	syscall.SIGALRM: "Its own `alarm` went off and stopped it.",
	syscall.SIGTERM: "The signal `SIGTERM` stopped it.",
	syscall.SIGINT:  "The signal `SIGINT` stopped it.",
	tooLarge:        fmt.Sprintf("It wrote more than %d MB into a file, and was stopped.", maxFileKB>>10),
}

// unfilled are what numbers hold that never got a value, in a variable and in memory from malloc.
var unfilled = regexp.MustCompile(`(?:^|[^\w-])(-16843010|-72340172838076674|-1431655766|-6148914691236517206|12297829382473034410|-1094795586|-4702111234474983746|18374403900871474942|13744632839234567870)\b`)

// verdict is one sentence, in Markdown, about why a check failed. What it says is certain: where the outputs have little in common
// it only names the first line that differs.
func verdict(out Outcome, want string) (Miss, string) {
	switch {
	case strings.Contains(out.Stderr, "hard rss limit exhausted"):
		return Endless, fmt.Sprintf("It used more than %d MB of memory, and was stopped.", memoryMB)
	case out.stopped != "":
		return Endless, strings.TrimSuffix(out.stopped, ".") + ", and was stopped."
	case out.waited:
		return Waiting, "It was stopped after ten seconds, and it was waiting nearly all the time. For another thread or process, or in a `sleep`?"
	case out.TimedOut:
		return Endless, "It was stopped after ten seconds. Does a loop never end?"
	case out.Cut:
		return Endless, "It printed so much that it was stopped. Does a loop never end?"
	case strings.Contains(out.Stderr, "Sanitizer") || strings.Contains(out.Stderr, "runtime error: "):
		return Crashed, "It was stopped while it ran. The report below says why and where."
	case signals[out.signal] != "":
		return Exited, signals[out.signal] // no report names a line
	case out.ExitCode != 0 && Same(out.Stdout, want):
		return Exited, fmt.Sprintf("The output is right, but the program ended with an error: exit code %d and not 0.", out.ExitCode)
	case out.ExitCode != 0:
		return Exited, fmt.Sprintf("The program ended with an error, exit code %d, and its output is not right yet.", out.ExitCode)
	case Same(out.Stdout, want):
		return "", ""
	case tidy(out.Stdout) == "":
		return Silent, "Your program printed nothing."
	case tidy(want) == "":
		return Far, "Nothing should be printed here."
	}
	if m := unfilled.FindStringSubmatch(out.Stdout); m != nil && !strings.Contains(want, m[1]) {
		return Value, "`" + m[1] + "` is what a number holds here that never got a value. Which one is printed there?"
	}
	got, expected := strings.Split(tidy(out.Stdout), "\n"), strings.Split(tidy(want), "\n")
	first := 0
	for first < len(got) && first < len(expected) && got[first] == expected[first] {
		first++
	}
	rest := 0
	for rest < min(len(got), len(expected))-first && got[len(got)-1-rest] == expected[len(expected)-1-rest] {
		rest++
	}
	missing, more := len(expected)-first-rest, len(got)-first-rest
	switch {
	case missing == 0 && rest == 0:
		return Lines, "It printed the right lines, and then " + several(more, "one more", "%s more") + "."
	case missing == 0:
		return Lines, several(more, fmt.Sprintf("Line %d of the output should not be there.", first+1), fmt.Sprintf("%%s lines should not be there, from line %d of the output on.", first+1))
	case more == 0 && rest == 0:
		return Lines, several(missing, "The last line of the output is missing.", "The last %s lines of the output are missing.")
	case more == 0:
		return Lines, several(missing, fmt.Sprintf("Line %d of the output is missing.", first+1), fmt.Sprintf("%%s lines are missing, from line %d of the output on.", first+1))
	case strings.Join(strings.Fields(strings.Join(got, " ")), "") == strings.Join(strings.Fields(strings.Join(expected, " ")), "") && len(got) != len(expected):
		return Lines, "The characters are right, but the lines do not end where they should. `\\n` ends a line."
	}

	kind, says := differs(first+1, got[first], expected[first])
	if len(got) != len(expected) {
		says += fmt.Sprintf(" It has %s and should have %s.", several(len(got), "one line", "%s lines"), several(len(expected), "one", "%s"))

		return Far, says
	}
	// The sentence is about the first line, and the kind about all of them.
	for i := first + 1; i < len(got); i++ {
		if got[i] == expected[i] {
			continue
		}
		if other, _ := differs(i+1, got[i], expected[i]); other != kind || kind == Value {
			return Far, says
		}
	}

	return kind, says
}

// differs compares one line, which is not the same in both.
func differs(line int, got, want string) (Miss, string) {
	start := fmt.Sprintf("Line %d of the output ", line)
	other := start + "is the first that is different."
	if strings.ContainsAny(got+want, "`") {
		return Far, other
	}
	if strings.EqualFold(got, want) {
		return Capitals, start + "is right except for capital and small letters."
	}
	if strings.ReplaceAll(got, " ", "") == strings.ReplaceAll(want, " ", "") {
		return Spaces, start + spaces(got, want)
	}
	g, w := []rune(got), []rune(want)
	head := 0
	for head < min(len(g), len(w)) && g[head] == w[head] {
		head++
	}
	tail := 0
	for tail < min(len(g), len(w))-head && g[len(g)-1-tail] == w[len(w)-1-tail] {
		tail++
	}
	extra, lacks := string(g[head:len(g)-tail]), string(w[head:len(w)-tail])
	place := ""
	switch {
	case tail == 0:
		place = " at its end"
	case head == 0:
		place = " at its beginning"
	}
	// A piece out of the middle of a word or a number says less than the whole of it.
	if place != "" && extra == "" && strings.TrimSpace(lacks) == lacks && len(lacks) < 20 {
		return Value, start + "is missing `" + lacks + "`" + place + "."
	}
	if place != "" && lacks == "" && strings.TrimSpace(extra) == extra && len(extra) < 20 {
		return Value, start + "has `" + extra + "` too much" + place + "."
	}
	mine, theirs := strings.Fields(got), strings.Fields(want)
	if len(mine) != len(theirs) {
		return Far, other
	}
	at := -1
	for i := range mine {
		if mine[i] != theirs[i] && at >= 0 {
			return Far, other
		} else if mine[i] != theirs[i] {
			at = i
		}
	}
	if at < 0 { // a tab in place of a space
		return Spaces, start + "is right except for its spaces and tabs."
	}

	return Value, start + "says `" + mine[at] + "`, and it should say `" + theirs[at] + "`."
}

// spaces says how many are missing or too many in a line that is the same without them, and where when that is one place.
func spaces(got, want string) string {
	type gap struct {
		after, before string
		lacks         int
	}
	var gaps []gap
	lacks, extra := 0, 0
	i, j := 0, 0
	for i < len(got) || j < len(want) {
		a, b := i, j
		for i < len(got) && got[i] == ' ' {
			i++
		}
		for j < len(want) && want[j] == ' ' {
			j++
		}
		if n := (j - b) - (i - a); n != 0 {
			after, before := strings.Fields(want[:b]), strings.Fields(want[j:])
			g := gap{lacks: n}
			if len(after) > 0 {
				g.after = after[len(after)-1]
			}
			if len(before) > 0 {
				g.before = before[0]
			}
			gaps = append(gaps, g)
			lacks, extra = lacks+max(n, 0), extra+max(-n, 0)
		}
		for i < len(got) && j < len(want) && got[i] != ' ' && want[j] != ' ' {
			i++
			j++
		}
	}
	if lacks > 0 && extra > 0 {
		return "has its spaces in the wrong places."
	}
	says := "is missing " + several(lacks, "a space", "%s spaces")
	if extra > 0 {
		says = "has " + several(extra, "a space", "%s spaces") + " too many"
	}
	if len(gaps) == 1 && gaps[0].after == "" {
		return says + " at its beginning."
	}
	if len(gaps) == 1 {
		return says + " between `" + gaps[0].after + "` and `" + gaps[0].before + "`."
	}

	return says + "."
}

// several is one or the other text, with small numbers in words. The first word of a sentence begins with a capital.
func several(n int, one, more string) string {
	if n == 1 {
		return one
	}
	word := strconv.Itoa(n)
	if words := []string{"two", "three", "four", "five", "six", "seven", "eight", "nine"}; n >= 2 && n < 10 {
		word = words[n-2]
	}
	if strings.HasPrefix(more, "%s") && strings.HasSuffix(more, ".") {
		word = strings.ToUpper(word[:1]) + word[1:]
	}

	return fmt.Sprintf(more, word)
}
