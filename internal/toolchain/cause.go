package toolchain

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// What a crash is about, from the words of report.go.
var (
	crashNull   = regexp.MustCompile(`\bis null\b`)
	crashWild   = regexp.MustCompile(`never got a value|leads nowhere|must not be written|address is not the program's|as if it were an address|address is wrong`)
	crashIndex  = regexp.MustCompile(`\bindex\b`)
	crashZero   = regexp.MustCompile(`divided by zero`)
	crashFull   = regexp.MustCompile(`stack is full`)
	crashAssert = regexp.MustCompile(`^the assertion `)
)

// What a warning is about.
var (
	warnsNumber  = regexp.MustCompile(`^(?:passing argument \d+ of ‘(\w+)’|initialization of|assignment to|returning).* makes pointer from integer`)
	warnsFormat  = regexp.MustCompile(`^format ‘%[^’]*’ expects (?:argument of type ‘[^’]*\*’, but argument \d+ has type ‘(?:[^’*]+)’|a matching ‘[^’]*\*’)`)
	warnsUnset   = regexp.MustCompile(`^‘([\w.]+)’ (?:is|may be) used uninitialized`)
	warnsGone    = regexp.MustCompile(`^function returns address of local variable|^(?:address of|reference to) local variable`)
	warnsReturn  = regexp.MustCompile(`^control reaches end of non-void function|^no return statement in function returning non-void`)
	warnsForever = regexp.MustCompile(`^infinite recursion detected`)
	warnsStores  = regexp.MustCompile(`^suggest parentheses around assignment used as truth value`)
	warnsEmpty   = regexp.MustCompile(`^suggest braces around empty body|^this ‘\w+’ clause does not guard`)
	warnsAlways  = regexp.MustCompile(`^comparison of unsigned expression in ‘>= 0’ is always true`)
	warnsSense   = regexp.MustCompile(`^suggest parentheses around comparison in operand|^comparison of integer expressions of different signedness|^comparisons like ‘X`)
	warnsSize    = regexp.MustCompile(`^‘sizeof’ on array function parameter`)
)

var (
	stored = regexp.MustCompile(`([A-Za-z_]\w*)\s*=[^=]`)
	names  = regexp.MustCompile(`[A-Za-z_]\w*`)
	heads  = regexp.MustCompile(`^[\w:<>,*& ]*[\s*&](\w+)\s*\([^;{}]*(?:\{|$)`)
)

// cause is the warning that had told of this crash before the program ran, and what it means. A crash names the line where it became too
// late, and the warning the mistake. There is none unless the two surely belong together. What was freed before is left to the crash, which
// says the same and knows the lines.
func (b *Built) cause(crash Diagnostic) (Diagnostic, string) {
	for i, d := range b.Diagnostics {
		if d.Severity == "warning" && b.has(d.File) && crash.Line > 0 && b.ledTo(d, crash) {
			if says := b.sentence(i); says != "" {
				return d, says
			}
		}
	}

	return Diagnostic{}, ""
}

func (b *Built) ledTo(d, crash Diagnostic) bool {
	line, crashed := b.code(d.File, d.Line), b.code(crash.File, crash.Line)
	same := d.File == crash.File && d.Line == crash.Line
	below := d.File == crash.File && d.Line < crash.Line
	null, wild, index := crashNull.MatchString(crash.Message), crashWild.MatchString(crash.Message), crashIndex.MatchString(crash.Message)
	mentions := func(name string) bool {
		return name != "" && regexp.MustCompile(`\b`+regexp.QuoteMeta(name)+`\b`).MatchString(crashed)
	}
	// handed says whether the crash is about what the function with the warning returned.
	handed := func() bool {
		f := b.around(d)

		return f != "" && (mentions(f) || slices.ContainsFunc(names.FindAllString(crashed, -1), func(name string) bool {
			return regexp.MustCompile(`\b` + name + `\s*=\s*` + f + `\s*\(`).MatchString(b.bare(crash.File))
		}))
	}
	// kept is the variable that the line with the warning gave its value, when nothing else did before the crash.
	kept := func() bool {
		m := stored.FindStringSubmatch(text(line))
		if m == nil || !below || !mentions(m[1]) {
			return false
		}
		for number := d.Line + 1; number < crash.Line; number++ {
			if again := stored.FindStringSubmatch(text(b.code(d.File, number))); again != nil && again[1] == m[1] {
				return false
			}
		}

		return true
	}
	message := d.Message
	if m := warnsNumber.FindStringSubmatch(message); m != nil {
		return (null || wild) && (same || m[1] != "" && b.around(crash) == m[1] || m[1] == "" && kept())
	}
	if m := warnsUnset.FindStringSubmatch(message); m != nil {
		inBrackets := regexp.MustCompile(`\[[^\]]*\b` + regexp.QuoteMeta(m[1]) + `\b`).MatchString(crashed)

		return same && (wild || strings.Contains(crash.Message, "no element with this index") && inBrackets)
	}
	switch {
	case warnsFormat.MatchString(message):
		return same && (null || wild)
	case warnsGone.MatchString(message):
		return null && (same || handed())
	case warnsReturn.MatchString(message):
		return (null || wild) && !same && handed()
	case warnsForever.MatchString(message):
		return crashFull.MatchString(crash.Message)
	case warnsStores.MatchString(message):
		return (null || index || crashZero.MatchString(crash.Message)) && kept()
	case warnsEmpty.MatchString(message), warnsAlways.MatchString(message):
		// The condition did not hold what it was written to hold, for the statement right below it.
		return (null || index || wild || crashZero.MatchString(crash.Message)) && (same || below && crash.Line <= d.Line+3) &&
			slices.ContainsFunc(names.FindAllString(text(line), -1), func(name string) bool {
				return !isWord.MatchString(name) && mentions(name)
			})
	case warnsSense.MatchString(message):
		return same && crashAssert.MatchString(crash.Message)
	case warnsSize.MatchString(message):
		return crashAssert.MatchString(crash.Message) && handed()
	}

	return false
}

// isWord is for the words of a condition that say nothing about what it is about.
var isWord = regexp.MustCompile(`^(?:if|for|while|int|unsigned|long|char|double|float|size_t|NULL|nullptr|auto|const|std|size)$`)

// around is the function that a line stands in, empty when that is not sure.
func (b *Built) around(d Diagnostic) string {
	lines := strings.Split(b.bare(d.File), "\n")
	for at := min(d.Line, len(lines)) - 1; at >= 0; at-- {
		if at < d.Line-1 && strings.HasPrefix(lines[at], "}") {
			return ""
		}
		if m := heads.FindStringSubmatch(text(lines[at])); m != nil && lines[at][0] != ' ' && lines[at][0] != '\t' {
			return m[1]
		}
	}

	return ""
}

// account is a report in a sentence or two, in Markdown, and the place that they begin with: the warning that had told of it, or else the
// crash itself.
func (b *Built) account(report []Diagnostic) (string, Diagnostic) {
	if len(report) == 0 {
		return "", Diagnostic{}
	}
	d, says := b.cause(report[0])
	if says == "" {
		return b.early(b.story(report)), report[0]
	}
	at := func(d Diagnostic) string {
		if len(b.files) > 1 {
			return strconv.Itoa(d.Line) + " of `" + d.File + "`"
		}

		return strconv.Itoa(d.Line)
	}
	says = "In line " + at(d) + ": " + says + " That stopped the program"
	if d.File != report[0].File || d.Line != report[0].Line {
		says += " in line " + at(report[0])
	}

	return says + ".", d
}

// beginners are words of report.go in those that the first stage has taught, where pointers and the stack come later.
var beginners = strings.NewReplacer(
	"this pointer is null, so there is nothing at its end", "this needs a place in memory, and it got none",
	"this pointer never got a value", "what is used here never got a value",
	"this pointer leads nowhere. Did it ever get an address?", "this leads to no place in memory. Did everything here get a value?",
	"of this call is a pointer that is null", "of this call is empty, and it needs a place in memory",
	"Is a pointer or an index wrong?", "Is an index wrong?",
	"the stack is full. Does a recursion never end?", "too many calls wait for each other. Does a function call itself without an end?",
	"the stack is full. Is a local array too large for it?", "there is no room for the variables of this function. Is an array too large?",
	"outside of the local array or variable", "outside of the array or variable",
	"in front of the local array or variable", "in front of the array or variable",
	"outside of the global array or variable", "outside of the array or variable",
)

// taught is a report in the words that the lesson may use.
func (b *Built) taught(report []Diagnostic) []Diagnostic {
	for i := range report {
		report[i].Message = b.early(report[i].Message)
	}

	return report
}

func (b *Built) early(says string) string {
	if !b.first {
		return says
	}

	return beginners.Replace(says)
}
