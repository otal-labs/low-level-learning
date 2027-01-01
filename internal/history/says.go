package history

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/otal-labs/low-level-learning/internal/diff"
)

// Says is one sentence, in Markdown, about what a version of code changed. It says what is certain and counts the rest.
func Says(changes []Change, how How) string {
	switch how {
	case Reset:
		return "You started over with the code the exercise began with."
	case Back:
		return "You brought an older version back."
	default:
	}
	var changed []Change
	for _, c := range changes {
		if slices.ContainsFunc(c.Lines, func(l diff.Line) bool { return l.Sign != diff.Same }) {
			changed = append(changed, c)
		}
	}
	where := ""
	switch {
	case len(changed) == 0:
		return "Nothing changed since the version before."
	case len(changed) > 1:
		where = fmt.Sprintf(", in %s files", number(len(changed)))
	case len(changes) > 1:
		where = ", in `" + changed[0].Name + "`"
	}
	var came, went, moved, indented, trailed int
	var emptyCame, emptyWent int
	var pairs []pair
	for _, c := range changed {
		f := count(c.Lines)
		came, went, moved, indented, trailed = came+f.came, went+f.went, moved+f.moved, indented+f.indented, trailed+f.trailed
		emptyCame, emptyWent = emptyCame+f.emptyCame, emptyWent+f.emptyWent
		pairs = append(pairs, f.pairs...)
	}
	var did []string
	add := func(n int, verb, one, more string) {
		if n > 0 {
			did = append(did, verb+" "+several(n, one, more))
		}
	}
	lines := func(n, empty int, verb string) {
		if n == empty {
			add(n, verb, "an empty line", "%s empty lines")
		} else {
			add(n, verb, "one line", "%s lines")
		}
	}
	add(moved, "moved", "one line", "%s lines")
	lines(came, emptyCame, "added")
	lines(went, emptyWent, "took out")
	if was, is := renamed(changed, pairs); was != "" {
		did = append(did, fmt.Sprintf("renamed `%s` to `%s`", was, is))
		pairs = without(pairs, was, is)
	}
	if len(pairs) < 3 && len(changed) == 1 {
		for _, p := range pairs {
			did = append(did, p.says())
		}
	} else {
		add(len(pairs), "changed", "one line", "%s lines")
	}
	add(indented, "changed the indent of", "one line", "%s lines")
	add(trailed, "changed the spaces at the end of", "one line", "%s lines")
	if len(did) > 1 {
		did = []string{strings.Join(did[:len(did)-1], ", "), did[len(did)-1]}
	}

	return "You " + strings.Join(did, " and ") + where + "."
}

// pair is a line that became another one, which has this number now.
type pair struct {
	line  int
	is    string
	edits []diff.Edit
}

type counted struct {
	came, went, moved, indented int
	trailed                     int // lines with other spaces at their end, where nobody sees them
	// Of those that came and went, the empty ones.
	emptyCame, emptyWent int
	pairs                []pair
}

func count(lines []diff.Line) counted {
	var c counted
	old := map[int]string{}
	for _, l := range lines {
		if l.Sign != diff.Removed {
			continue
		}
		old[l.Old] = l.Text
		if l.Across == 0 && l.Moved == 0 {
			c.went++
			if strings.TrimSpace(l.Text) == "" {
				c.emptyWent++
			}
		}
	}
	for _, l := range lines {
		text := strings.TrimSpace(l.Text)
		switch {
		case l.Sign != diff.Added:
		case l.Across > 0 && strings.TrimRight(old[l.Across], " \t\r") == strings.TrimRight(l.Text, " \t\r"):
			c.trailed++
		case l.Across > 0 && strings.TrimSpace(old[l.Across]) == text:
			c.indented++
		case l.Across > 0:
			c.pairs = append(c.pairs, pair{l.New, l.Text, diff.Edits(old[l.Across], l.Text)})
		case l.Moved > 0:
			c.moved++
		default:
			c.came++
			if text == "" {
				c.emptyCame++
			}
		}
	}

	return c
}

// says names what changed in a line when that is one short thing.
func (p pair) says() string {
	where := fmt.Sprintf(" in line %d", p.line)
	if len(p.edits) != 1 {
		return fmt.Sprintf("changed line %d", p.line)
	}
	e := p.edits[0]
	was, is := strings.TrimSpace(e.Was), strings.TrimSpace(e.Is)
	if onlySpaces(e.Was) && onlySpaces(e.Is) {
		if more := len(e.Is) - len(e.Was); more > 0 {
			return "added " + several(more, "a space", "%s spaces") + where
		} else if more < 0 {
			return "took " + several(-more, "a space", "%s spaces") + fmt.Sprintf(" out of line %d", p.line)
		}
	}
	if len(was)+len(is) == 0 || was == "" && e.Was != "" || is == "" && e.Is != "" || len(was) > 30 || len(is) > 30 || strings.Contains(was+is, "`") {
		return "changed" + where[len(" in"):]
	}
	switch {
	case was == "" && strings.HasSuffix(strings.TrimRight(p.is, " \t"), is) && e.At+len(e.Is) >= len(strings.TrimRight(p.is, " \t")):
		return fmt.Sprintf("added `%s` at the end of line %d", is, p.line)
	case was == "":
		return "added `" + is + "`" + where
	case is == "":
		return fmt.Sprintf("took `%s` out of line %d", was, p.line)
	}

	return "changed `" + was + "` to `" + is + "`" + where
}

func onlySpaces(s string) bool { return strings.Trim(s, " ") == "" }

var (
	name = regexp.MustCompile(`^[A-Za-z_]\w*$`)
	// A name is the learner's own where a type stands in front of it.
	declared = `\b([A-Za-z_]\w*)[\s*&]+%s\b`
	noType   = map[string]bool{"return": true, "else": true, "case": true, "goto": true, "delete": true, "new": true, "throw": true, "sizeof": true, "using": true, "namespace": true}
	reserved = regexp.MustCompile(`^(?:int|long|short|char|float|double|bool|void|unsigned|signed|auto|const|static|struct|class|if|else|for|while|do|switch|case|break|continue|return|true|false|sizeof|new|delete|nullptr)$`)
)

// renamed returns the old and the new name of the first one that got another everywhere.
func renamed(changes []Change, pairs []pair) (was, is string) {
	for _, p := range pairs {
		for _, e := range p.edits {
			if was, is := whole(changes, e.Was, e.Is); was != "" {
				return was, is
			}
		}
	}

	return "", ""
}

// without returns the lines that something else happened to as well, and only that.
func without(pairs []pair, was, is string) []pair {
	var rest []pair
	for _, p := range pairs {
		p.edits = slices.DeleteFunc(slices.Clone(p.edits), func(e diff.Edit) bool { return e.Was == was && e.Is == is })
		if len(p.edits) > 0 {
			rest = append(rest, p)
		}
	}

	return rest
}

// whole returns the names again when nothing of the old one is left, and there was nothing of the new one.
func whole(changes []Change, was, is string) (string, string) {
	if !name.MatchString(was) || !name.MatchString(is) || reserved.MatchString(was) || reserved.MatchString(is) {
		return "", ""
	}
	own := false
	word := func(name string) *regexp.Regexp { return regexp.MustCompile(`\b` + name + `\b`) }
	made := regexp.MustCompile(fmt.Sprintf(declared, was))
	for _, c := range changes {
		for _, l := range c.Lines {
			if l.Sign != diff.Removed && word(was).MatchString(l.Text) || l.Sign != diff.Added && word(is).MatchString(l.Text) {
				return "", ""
			}
			for _, m := range made.FindAllStringSubmatch(l.Text, -1) {
				own = own || l.Sign == diff.Removed && !noType[m[1]]
			}
		}
	}
	if !own {
		return "", ""
	}

	return was, is
}

func several(n int, one, more string) string {
	if n == 1 {
		return one
	}

	return fmt.Sprintf(more, number(n))
}

func number(n int) string {
	words := []string{"no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"}
	if n < len(words) {
		return words[n]
	}

	return fmt.Sprint(n)
}

// SaysOfMemory is the sentence about a version of a memory. Its parts are its fields.
func SaysOfMemory(before, after []Part, how How) string {
	switch how {
	case Made:
		return "You made it."
	case Was:
		return "This is how it was at first."
	case Deleted:
		return "You deleted it."
	case Back:
		return "You brought an older version back."
	default:
	}
	old := map[string]string{}
	for _, p := range before {
		old[p.Name] = p.Text
	}
	var said []string
	for _, p := range after {
		was, known := old[p.Name]
		switch {
		case !known || was == p.Text:
		case p.Name == "Title":
			said = append(said, fmt.Sprintf("You renamed it. It was called “%s” before.", was))
		case p.Name == "Text":
			said = append(said, "You changed its text.")
		case p.Name == "Category":
			said = append(said, fmt.Sprintf("You moved it from “%s” to “%s”.", was, p.Text))
		case p.Text == "yes":
			said = append(said, "Switched on. It was off before.")
		default:
			said = append(said, "Switched off. It was on before.")
		}
	}
	if len(said) == 0 {
		return "Nothing changed since the version before."
	}

	return strings.Join(said, " ")
}

// NameOfMemory is what a version of a memory is called in the list.
func NameOfMemory(before, after []Part, how How) string {
	switch how {
	case Made:
		return "Written"
	case Was:
		return "At first"
	case Deleted:
		return "Deleted"
	case Back:
		return "Brought back"
	default:
	}
	var said []string
	for i, p := range after {
		if i >= len(before) || before[i].Text == p.Text {
			continue
		}
		switch {
		case p.Name == "Title":
			said = append(said, "Renamed")
		case p.Name == "Text":
			said = append(said, "Text changed")
		case p.Name == "Category":
			said = append(said, "Moved")
		case p.Text == "yes":
			said = append(said, "Switched on")
		default:
			said = append(said, "Switched off")
		}
	}
	if len(said) != 1 {
		return "Changed"
	}

	return said[0]
}
