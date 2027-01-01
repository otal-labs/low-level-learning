package voice

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// least is the shortest piece worth a breath of its own: "Yes." goes with the sentence after it.
const least = 12

// clause is the shortest first piece that may end at a comma.
const clause = 20

// A sentence that goes on for ever is cut at a comma after breathe bytes, and at any space after gasp: the voice needs a second for
// each 40, and nothing is heard until then.
const (
	breathe = 160
	gasp    = 240
)

// sentences cuts text that arrives in pieces into sentences that can be spoken. The first piece of all
// ends at a comma, so that something is heard while the rest is still being made.
type sentences struct {
	open  string
	begun bool
}

// add takes the next piece and returns the sentences it finished.
func (s *sentences) add(piece string) []string {
	s.open += piece
	var out []string
	from := 0
	for i, r := range s.open {
		next, _ := utf8.DecodeRuneInString(s.open[i+utf8.RuneLen(r):])
		stops := ".?!"
		if !s.begun && i-from >= clause || i-from >= breathe {
			stops += ",:–—"
		}
		ends := r == '\n' || strings.ContainsRune(stops, r) && (unicode.IsSpace(next) || r == '—') || i-from >= gasp && unicode.IsSpace(r)
		if !ends || i-from < least {
			continue
		}
		end := i + utf8.RuneLen(r)
		if text := speakable(s.open[from:end]); text != "" {
			out = append(out, text)
			s.begun = true
		}
		from = end
	}
	s.open = s.open[from:]

	return out
}

// rest is what is left at the end.
func (s *sentences) rest() []string {
	text := speakable(s.open)
	s.open = ""
	if text == "" {
		return nil
	}

	return []string{text}
}

// A note in square brackets the model sometimes opens with, such as "[Viewing image]" or "[01:24]". Code
// such as names[i] has no space before its bracket.
var note = regexp.MustCompile(`(^|\s)\[[^\]]*\]\s*`)

// bullet opens an entry of a list.
var bullet = regexp.MustCompile(`(?m)^\s*[-*•]\s+`)

// speakable drops what a voice would stumble over: notes in brackets and formatting.
func speakable(text string) string {
	text = bullet.ReplaceAllString(text, "")
	text = note.ReplaceAllString(text, "$1")
	text = strings.NewReplacer("`", "", "**", "", "---", "", "“", "", "”", "", `"`, "").Replace(text)
	text = strings.TrimSpace(text)
	if !strings.ContainsFunc(text, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		return ""
	}

	return text
}
