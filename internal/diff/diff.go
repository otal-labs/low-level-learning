// Package diff says which lines of a text went and which came.
package diff

import (
	"strings"
	"unicode"
)

// Sign is what happened to a line.
type Sign string

// The signs.
const (
	Same    Sign = ""
	Added   Sign = "+"
	Removed Sign = "-"
)

// Line is a line of the old text, the new one or both.
type Line struct {
	Sign Sign
	// Old and New are its numbers from 1, and 0 in a text that does not have it.
	Old, New int
	Text     string
	// Across is the number of the line in the other text that became this one or that this one became, 0 when it is only here.
	Across int
	// Marks are the bytes that the line across does not have.
	Marks [][2]int
	// Moved is the number of the same line in the other text when it only stands elsewhere now.
	Moved int
}

// most is how large the table may become. Larger changes count as all lines gone and all others come.
const most = 4_000_000

// Lines compares two texts. Removed lines stand before the ones that came in their place.
func Lines(before, after string) []Line {
	a, b := split(before), split(after)
	head := 0
	for head < len(a) && head < len(b) && a[head] == b[head] {
		head++
	}
	tail := 0
	for tail < len(a)-head && tail < len(b)-head && a[len(a)-1-tail] == b[len(b)-1-tail] {
		tail++
	}
	out := make([]Line, 0, max(len(a), len(b)))
	i, j := 0, 0
	same := func(n int) {
		for range n {
			out = append(out, Line{Old: i + 1, New: j + 1, Text: b[j]})
			i, j = i+1, j+1
		}
	}
	same(head)
	// rest[x][y] is how many lines the ends of the two middles that begin at x and y have in common.
	x, y := a[head:len(a)-tail], b[head:len(b)-tail]
	var rest [][]int32
	if len(x)*len(y) <= most {
		rest = make([][]int32, len(x)+1)
		for n := range rest {
			rest[n] = make([]int32, len(y)+1)
		}
		for m := len(x) - 1; m >= 0; m-- {
			for n := len(y) - 1; n >= 0; n-- {
				if x[m] == y[n] {
					rest[m][n] = rest[m+1][n+1] + 1
				} else {
					rest[m][n] = max(rest[m+1][n], rest[m][n+1])
				}
			}
		}
	}
	var came []Line // after those that went
	for i < len(a)-tail || j < len(b)-tail {
		m, n := i-head, j-head
		switch {
		case m < len(x) && n < len(y) && x[m] == y[n]:
			out, came = append(out, came...), nil
			same(1)
		case m < len(x) && (n == len(y) || rest == nil || rest[m+1][n] >= rest[m][n+1]):
			out = append(out, Line{Sign: Removed, Old: i + 1, Text: a[i]})
			i++
		default:
			came = append(came, Line{Sign: Added, New: j + 1, Text: b[j]})
			j++
		}
	}
	out = append(out, came...)
	same(tail)
	pair(out)
	move(out)

	return out
}

// move finds the lines that went in one place and came in another, also with another indent. A bracket is no line that somebody moves.
func move(lines []Line) {
	gone := map[string][]int{}
	for i, l := range lines {
		if text := strings.TrimSpace(l.Text); l.Sign == Removed && l.Across == 0 && len(text) > 1 {
			gone[text] = append(gone[text], i)
		}
	}
	for i, l := range lines {
		text := strings.TrimSpace(l.Text)
		if from := gone[text]; l.Sign == Added && l.Across == 0 && len(from) > 0 {
			lines[i].Moved, lines[from[0]].Moved = lines[from[0]].Old, l.New
			gone[text] = from[1:]
		}
	}
}

// Count says how many lines came and went.
func Count(lines []Line) (added, removed int) {
	for _, l := range lines {
		switch l.Sign {
		case Added:
			added++
		case Removed:
			removed++
		case Same:
		}
	}

	return added, removed
}

func split(text string) []string {
	if text == "" {
		return nil
	}

	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}

// alike is how much of two lines has to be the same for one to have become the other.
const alike = 0.4

// pair finds what became of the lines that went: in each change, the lines across from each other that have most in common, in their order.
func pair(lines []Line) {
	for at := 0; at < len(lines); {
		went := at
		for at < len(lines) && lines[at].Sign == Removed {
			at++
		}
		came := at
		for at < len(lines) && lines[at].Sign == Added {
			at++
		}
		if at == went {
			at++

			continue
		}
		old, now := lines[went:came], lines[came:at]
		if len(old)*len(now) > 10_000 {
			continue
		}
		like := make([][]float64, len(old))
		best := make([][]float64, len(old)+1) // what the lines from here on have in common at most
		best[len(old)] = make([]float64, len(now)+1)
		for i := len(old) - 1; i >= 0; i-- {
			like[i], best[i] = make([]float64, len(now)), make([]float64, len(now)+1)
			for j := len(now) - 1; j >= 0; j-- {
				if like[i][j] = likeness(old[i].Text, now[j].Text); like[i][j] < alike {
					like[i][j] = -1
				}
				best[i][j] = max(best[i+1][j], best[i][j+1], best[i+1][j+1]+like[i][j])
			}
		}
		for i, j := 0, 0; i < len(old) && j < len(now); {
			switch {
			case like[i][j] >= 0 && best[i][j] == best[i+1][j+1]+like[i][j]:
				old[i].Across, now[j].Across = now[j].New, old[i].Old
				old[i].Marks, now[j].Marks = marks(old[i].Text, now[j].Text)
				i, j = i+1, j+1
			case best[i][j] == best[i+1][j]:
				i++
			default:
				j++
			}
		}
	}
}

// Edit is a piece of a line and what stands there now. One of them is empty when something only came or went.
type Edit struct {
	Was, Is string
	// At and From are the bytes where they begin.
	From, At int
}

// words cuts a line into names and numbers, runs of spaces, operators such as <=, and single signs.
func words(line string) []string {
	kind := func(r rune) int {
		switch {
		case r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			return 1
		case unicode.IsSpace(r):
			return 2
		case strings.ContainsRune("<>=!+-*/&|%^", r):
			return 3
		}

		return 0
	}
	var out []string
	from, last := 0, -1
	for at, r := range line {
		if k := kind(r); at > 0 && (k == 0 || k != last) {
			out = append(out, line[from:at])
			from = at
		}
		last = kind(r)
	}
	if from < len(line) {
		out = append(out, line[from:])
	}

	return out
}

// Edits says what has to change in a line to make it another one, word by word.
func Edits(was, is string) []Edit {
	a, b := words(was), words(is)
	rest := make([][]int, len(a)+1) // how much text the ends have in common
	rest[len(a)] = make([]int, len(b)+1)
	for i := len(a) - 1; i >= 0; i-- {
		rest[i] = make([]int, len(b)+1)
		for j := len(b) - 1; j >= 0; j-- {
			rest[i][j] = max(rest[i+1][j], rest[i][j+1])
			if a[i] == b[j] {
				rest[i][j] = max(rest[i][j], rest[i+1][j+1]+len(a[i]))
			}
		}
	}
	var out []Edit
	i, j, from, at := 0, 0, 0, 0
	open := false
	for i < len(a) || j < len(b) {
		if i < len(a) && j < len(b) && a[i] == b[j] && rest[i][j] == rest[i+1][j+1]+len(a[i]) {
			from, at, open = from+len(a[i]), at+len(b[j]), false
			i, j = i+1, j+1

			continue
		}
		if !open {
			out, open = append(out, Edit{From: from, At: at}), true
		}
		e := &out[len(out)-1]
		if j == len(b) || i < len(a) && rest[i+1][j] >= rest[i][j+1] {
			e.Was += a[i]
			from += len(a[i])
			i++
		} else {
			e.Is += b[j]
			at += len(b[j])
			j++
		}
	}

	return out
}

// likeness is how much of two lines is the same, from 0 to 1. The room at their ends does not count.
func likeness(was, is string) float64 {
	a, b := strings.TrimSpace(was), strings.TrimSpace(is)
	if a == b {
		return 1
	}
	if a == "" || b == "" {
		return 0
	}
	differ := 0
	for _, e := range Edits(a, b) {
		e = e.trimmed()
		differ += len(strings.TrimSpace(e.Was)) + len(strings.TrimSpace(e.Is))
	}

	return 1 - float64(differ)/float64(len(a)+len(b))
}

// trimmed is an edit without what stays when one word is the beginning or the end of the other.
func (e Edit) trimmed() Edit {
	n := min(len(e.Was), len(e.Is))
	switch {
	case n == 0:
	case strings.HasPrefix(e.Was, e.Is) || strings.HasPrefix(e.Is, e.Was):
		e.From, e.At, e.Was, e.Is = e.From+n, e.At+n, e.Was[n:], e.Is[n:]
	case strings.HasSuffix(e.Was, e.Is) || strings.HasSuffix(e.Is, e.Was):
		e.Was, e.Is = e.Was[:len(e.Was)-n], e.Is[:len(e.Is)-n]
	}

	return e
}

// marks are the edits of a line as places in both.
func marks(was, is string) (old, now [][2]int) {
	for _, e := range Edits(was, is) {
		e = e.trimmed()
		if e.Was != "" {
			old = append(old, [2]int{e.From, e.From + len(e.Was)})
		}
		if e.Is != "" {
			now = append(now, [2]int{e.At, e.At + len(e.Is)})
		}
	}

	return old, now
}
