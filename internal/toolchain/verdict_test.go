package toolchain

import (
	"fmt"
	"strings"
	"testing"
)

func TestVerdict(t *testing.T) {
	sign := "+--------+\n| Closed |\n+--------+\n"
	for _, test := range []struct {
		name, want string
		out        Outcome
		says       string
	}{
		{"nothing", sign, Outcome{Stdout: "\n"}, "Your program printed nothing."},
		{"timeout", sign, Outcome{TimedOut: true, Stdout: sign}, "It was stopped after ten seconds. Does a loop never end?"},
		{"right with an error", sign, Outcome{Stdout: sign, ExitCode: 3}, "The output is right, but the program ended with an error: exit code 3 and not 0."},
		{"sanitizer", sign, Outcome{Stdout: "+", ExitCode: 1, Stderr: "==1==ERROR: AddressSanitizer: heap-buffer-overflow"}, "It was stopped while it ran. The report below says why and where."},
		{"one more line", sign, Outcome{Stdout: sign + "done\n"}, "It printed the right lines, and then one more."},
		{"last lines missing", sign, Outcome{Stdout: "+--------+\n"}, "The last two lines of the output are missing."},
		{"line in the middle missing", sign, Outcome{Stdout: "+--------+\n+--------+\n"}, "Line 2 of the output is missing."},
		{"lines in the middle too many", "a\nb\n", Outcome{Stdout: "a\nx\ny\nb\n"}, "Two lines should not be there, from line 2 of the output on."},
		{"no line ends", "a\nb\n", Outcome{Stdout: "ab"}, "The characters are right, but the lines do not end where they should. `\\n` ends a line."},
		{"spaces in two places", sign, Outcome{Stdout: "+--------+\n|Closed|\n+--------+\n"}, "Line 2 of the output is missing two spaces."},
		{"spaces in one place", "Total:   9 |\n", Outcome{Stdout: "Total: 9 |\n"}, "Line 1 of the output is missing two spaces between `Total:` and `9`."},
		{"spaces in front", "x\n y\n", Outcome{Stdout: "x\n   y\n"}, "Line 2 of the output has two spaces too many at its beginning."},
		{"capitals", "Hello\n", Outcome{Stdout: "hello\n"}, "Line 1 of the output is right except for capital and small letters."},
		{"end of a line", "Hello, world!\n", Outcome{Stdout: "Hello, world\n"}, "Line 1 of the output is missing `!` at its end."},
		{"a tab for a space", "Total: 9\n", Outcome{Stdout: "Total:\t9\n"}, "Line 1 of the output is right except for its spaces and tabs."},
		{"another number", "Total: 9\nHighest: 5\n", Outcome{Stdout: "Total: 9\nHighest: 15\n"}, "Line 2 of the output says `15`, and it should say `5`."},
		{"another line of several", sign, Outcome{Stdout: "Closed\n"}, "Line 1 of the output says `Closed`, and it should say `+--------+`. It has one line and should have three."},
		{"another line", "Total: 9\n", Outcome{Stdout: "I do not know\n"}, "Line 1 of the output is the first that is different."},
	} {
		if _, got := verdict(test.out, test.want); got != test.says {
			t.Errorf("%s:\n got %s\nwant %s", test.name, got, test.says)
		}
	}
}

// The page shows the two outputs below the sentence, so one about spaces must never stand above lines that differ in more.
func TestSpacesAreNeverBlamedForMore(t *testing.T) {
	bare := strings.NewReplacer(" ", "", "\t", "")
	outputs := []string{"+--------+\n| Closed |\n+--------+\n", "first half: 31 at 31\n", "|Closed|\n", "+--------+\n|Closed|\n+--------+\n", "first half: 310 at 1\nsecond half: 305 at 4\n", "first half:310 at 1\nsecond half: 305 at 4\n", "a b\nc\n", "ab\nc\n", "a b\nd\n"}
	for _, want := range outputs {
		for _, got := range outputs {
			miss, says := verdict(Outcome{Stdout: got}, want)
			same := bare.Replace(got) == bare.Replace(want)
			var line int // the one that the sentence is about
			_, _ = fmt.Sscanf(says, "Line %d", &line)
			a, b := strings.Split(got, "\n"), strings.Split(want, "\n")
			alike := line > 0 && line <= min(len(a), len(b)) && bare.Replace(a[line-1]) == bare.Replace(b[line-1])
			if (miss == Spaces) != (same && got != want) || strings.Contains(says, "space") && !alike {
				t.Errorf("%q for %q is %q: %s", got, want, miss, says)
			}
		}
	}
}

func TestVerdictKinds(t *testing.T) {
	for _, test := range []struct {
		kind      Miss
		got, want string
	}{
		{Silent, "", "a\n"},
		{Lines, "a\n", "a\nb\n"},
		{Spaces, "a  b\n", "a b\n"},
		{Spaces, "a\tb\n", "a b\n"},
		{Spaces, "a  b\nc\nd  e\n", "a b\nc\nd e\n"},
		{Capitals, "A\n", "a\n"},
		{Value, "sum 3\n", "sum 4\n"},
		{Far, "hello you\n", "sum 4\n"},
		// One thing is different only when it is one.
		{Far, "sum 3\nmean 1\n", "sum 4\nmean 2\n"},
		{Far, "sum 3\n", "sum 4\nmean 2\nmost 3\n"},
		{Far, "a  b\nsum 3\n", "a b\nsum 4\n"},
		{"", "a\n", "a\n"},
	} {
		if kind, _ := verdict(Outcome{Stdout: test.got}, test.want); kind != test.kind {
			t.Errorf("%q for %q is %q and not %q", test.got, test.want, kind, test.kind)
		}
	}
}
