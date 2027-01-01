// Package render turns Markdown into blocks the page can show as they are, with every piece of code coloured.
package render

import (
	"fmt"
	"html"
	"io"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// names are what a code fence may call a language, with Chroma's name for it.
var names = map[string]string{
	"c": "c", "h": "c", "cpp": "c++", "c++": "c++", "hpp": "c++", "cmake": "cmake", "make": "makefile", "makefile": "makefile",
	"sh": "bash", "bash": "bash", "shell": "bash", "console": "bash-session", "asm": "gas", "gas": "gas", "nasm": "nasm",
	"diff": "diff", "json": "json",
}

// Colours of code by kind, such as "keyword", as "#rrggbb". The page has its own in the variables --code-keyword and so on.
type Colours map[string]string

// others is what the rest of the languages have besides, by the kind that it looks like.
var others = map[chroma.TokenType]string{
	chroma.CommentPreprocFile: "string", chroma.NameBuiltin: "function", chroma.NameVariable: "type", chroma.NameAttribute: "type",
	chroma.NameLabel: "function", chroma.GenericPrompt: "comment", chroma.GenericInserted: "string", chroma.GenericDeleted: "number",
}

// style is for a terminal, which knows no variables.
func style(c Colours) (*chroma.Style, error) {
	entries := chroma.StyleEntries{}
	for kind, token := range kinds {
		entries[token] = c[kind]
	}
	for token, kind := range others {
		entries[token] = c[kind]
	}

	return chroma.NewStyle("page", entries) //nolint:wrapcheck // says which colour it cannot read
}

var (
	cLexer   = lexer("C", false)
	cppLexer = lexer("C++", true)
)

// lexerOf is ours for C and C++, and Chroma's for the rest.
func lexerOf(name string) chroma.Lexer {
	switch name {
	case "c":
		return cLexer
	case "c++":
		return cppLexer
	}

	return lexers.Get(name)
}

var formatter = chromahtml.New(chromahtml.WithClasses(true), chromahtml.PreventSurroundingPre(true), chromahtml.TabWidth(4))

// CSS gives every kind its variable, so that a theme changes the code with everything else.
func CSS() string {
	var b strings.Builder
	add := func(token chroma.TokenType, kind string) {
		if class := chroma.StandardTypes[token]; class != "" {
			fmt.Fprintf(&b, ".chroma .%s { color: var(--code-%s) }\n", class, kind)
		}
	}
	b.WriteString(".chroma { color: var(--code-text) }\n")
	for _, token := range slices.Sorted(maps.Keys(chroma.StandardTypes)) {
		// A kind of Chroma's that is not named here looks like the larger one it belongs to.
		for _, t := range []chroma.TokenType{token, token.SubCategory(), token.Category()} {
			if kind, ok := others[t]; ok {
				add(token, kind)

				break
			}
			if kind, ok := kindOf(t); ok {
				add(token, kind)

				break
			}
		}
	}

	return b.String()
}

func kindOf(t chroma.TokenType) (string, bool) {
	for kind, token := range kinds {
		if token == t {
			return kind, true
		}
	}

	return "", false
}

// gap is a run of empty lines that no program has, but a model that got stuck writes one.
var gap = regexp.MustCompile(`\n{40,}`)

// tokens splits code into coloured pieces, nil for a language there are no colours for.
func tokens(language, code string) chroma.Iterator {
	name, ok := names[strings.ToLower(language)]
	if !ok {
		return nil
	}
	lexer := chroma.Coalesce(lexerOf(name))
	var all []chroma.Iterator
	// Chroma's C needs a time that grows with the square of such a gap, minutes for a long one, so it never sees it.
	for from, to := 0, 0; to < len(code); from = to {
		to = len(code)
		at := gap.FindStringIndex(code[from:])
		if at != nil {
			to = from + at[1]
			at[0] += from + 1 // the line's own end stays with it
		} else {
			at = []int{to}
		}
		it, err := lexer.Tokenise(nil, code[from:at[0]])
		if err != nil {
			return nil
		}
		all = append(all, it, chroma.Literator(chroma.Token{Type: chroma.Text, Value: code[at[0]:to]}))
	}

	return chroma.Concaterator(all...)
}

// Highlight colours a program for the page. It is always safe HTML.
func Highlight(language, code string) string {
	var b strings.Builder
	if it := tokens(language, code); it != nil && formatter.Format(&b, styles.Fallback, it) == nil {
		return b.String()
	}

	return html.EscapeString(code)
}

// Lines colours a program line by line. marks has the bytes of a line that stand out, in their order, by its number from 1.
func Lines(language, code string, marks map[int][][2]int) []string {
	all := [][]chroma.Token{}
	if it := tokens(language, code); it != nil {
		all = chroma.SplitTokensIntoLines(it.Tokens())
	} else {
		for line := range strings.Lines(code) {
			all = append(all, []chroma.Token{{Type: chroma.Text, Value: line}})
		}
	}
	out := make([]string, 0, len(all))
	for i, line := range all {
		var b strings.Builder
		at := 0
		for _, t := range line {
			t.Value = strings.TrimRight(t.Value, "\r\n")
			end := at + len(t.Value)
			for from := at; from < end; {
				// The next piece goes on to where a mark begins or ends.
				to, marked := end, false
				for _, m := range marks[i+1] {
					if m[0] <= from && from < m[1] {
						to, marked = min(to, m[1]), true
					} else if from < m[0] {
						to = min(to, m[0])
					}
				}
				piece := t.Value[from-at : to-at]
				from = to
				text := html.EscapeString(piece)
				if class := chroma.StandardTypes[t.Type]; class != "" {
					text = `<span class="` + class + `">` + text + "</span>"
				}
				if marked {
					text = "<mark>" + text + "</mark>"
				}
				b.WriteString(text)
			}
			at = end
		}
		out = append(out, b.String())
	}

	return out
}

// LanguageOf is the language of a file in a lesson.
func LanguageOf(name, lesson string) string {
	switch ext := filepath.Ext(name); {
	case name == "CMakeLists.txt" || ext == ".cmake":
		return "cmake"
	case strings.HasPrefix(name, "Makefile"):
		return "make"
	case ext == ".sh":
		return "sh"
	case ext == ".txt" || ext == ".md" || ext == ".csv":
		return ""
	}

	return lesson
}

// Terminal writes code with the colours a terminal can show, which it says in TERM and COLORTERM.
func Terminal(w io.Writer, language, code, term, colorterm string, c Colours) error {
	var f chroma.Formatter
	switch {
	case term == "" || term == "dumb":
	case colorterm == "truecolor" || colorterm == "24bit":
		f = formatters.TTY16m
	case strings.Contains(term, "256color"):
		f = formatters.TTY256
	default:
		f = formatters.TTY16
	}
	colours, err := style(c)
	if it := tokens(language, code); f != nil && it != nil && err == nil {
		return f.Format(w, colours, it) //nolint:wrapcheck // the writer's own error
	}
	_, err = io.WriteString(w, code)

	return err //nolint:wrapcheck // the writer's own error
}
